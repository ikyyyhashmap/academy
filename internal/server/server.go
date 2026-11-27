package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"academy/internal/auth"
	"academy/internal/catalog"
	"academy/internal/db"
	"academy/internal/grading"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Config struct {
	FlagHMACSecret       string
	ForgejoWebhookSecret string
	WebDistDir           string
	ContentDir           string
	CookieSecure         bool
}

type Server struct {
	q   *db.Queries
	cfg Config
	mux *http.ServeMux
}

func New(q *db.Queries, cfg Config) *Server {
	s := &Server{
		q:   q,
		cfg: cfg,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.withSession(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	s.mux.Handle("GET /api/auth/me", auth.RequireAuth(http.HandlerFunc(s.handleMe)))
	s.mux.Handle("GET /api/me/solves", auth.RequireAuth(http.HandlerFunc(s.handleMySolves)))

	s.mux.HandleFunc("GET /api/roadmaps", s.handleListRoadmaps)
	s.mux.HandleFunc("GET /api/roadmaps/{slug}", s.handleGetRoadmap)
	s.mux.HandleFunc("GET /api/units", s.handleListUnits)
	s.mux.HandleFunc("GET /api/units/{slug}", s.handleGetUnit)
	s.mux.HandleFunc("GET /api/blog", s.handleListBlog)
	s.mux.HandleFunc("GET /api/blog/{slug}", s.handleGetBlog)
	s.mux.HandleFunc("GET /api/exams", s.handleListExams)

	s.mux.Handle("POST /api/exams/{id}/start", auth.RequireAuth(http.HandlerFunc(s.handleStartExam)))
	s.mux.Handle("POST /api/exams/{id}/submit", auth.RequireAuth(http.HandlerFunc(s.handleSubmitExam)))
	s.mux.Handle("PUT /api/exams/{id}/report", auth.RequireAuth(http.HandlerFunc(s.handleUpdateExamReport)))

	s.mux.Handle("POST /api/units/{slug}/flag", auth.RequireAuth(http.HandlerFunc(s.handleSubmitFlag)))
	s.mux.Handle("POST /api/units/{slug}/submissions", auth.RequireAuth(http.HandlerFunc(s.handleCreateSubmission)))

	s.mux.Handle("GET /api/classrooms", auth.RequireAuth(http.HandlerFunc(s.handleListClassrooms)))
	s.mux.Handle("POST /api/classrooms", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleCreateClassroom)))
	s.mux.Handle("POST /api/classrooms/join", auth.RequireAuth(http.HandlerFunc(s.handleJoinClassroom)))
	s.mux.Handle("GET /api/classrooms/{id}/details", auth.RequireAuth(http.HandlerFunc(s.handleClassroomDetails)))
	s.mux.Handle("POST /api/classrooms/{id}/assignments", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleCreateAssignment)))
	s.mux.Handle("GET /api/classrooms/{id}/gradebook", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleClassroomGradebook)))

	s.mux.HandleFunc("GET /api/admin/sync-runs", s.handleListSyncRuns)
	s.mux.Handle("POST /api/admin/sync", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleTriggerSync)))

	s.mux.HandleFunc("POST /api/webhooks/forgejo", s.handleForgejoWebhook)
	s.mux.HandleFunc("GET /", s.handleSPA)
}

func (s *Server) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.q != nil {
			if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" {
				if u, err := s.q.GetSessionUser(r.Context(), auth.HashToken(c.Value)); err == nil {
					r = r.WithContext(auth.WithUser(r.Context(), auth.User{
						ID:          u.ID,
						Handle:      u.Handle,
						Email:       u.Email,
						DisplayName: u.DisplayName,
						Role:        u.Role,
					}))
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Handle      string `json:"handle"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	u, err := s.q.CreateUser(r.Context(), db.CreateUserParams{
		ID:           newID("usr"),
		Handle:       strings.TrimSpace(body.Handle),
		Email:        strings.TrimSpace(body.Email),
		DisplayName:  strings.TrimSpace(body.DisplayName),
		Role:         "student",
		PasswordHash: hash,
	})
	if err != nil {
		writeErr(w, http.StatusConflict, "handle or email already exists")
		return
	}
	s.issueSessionCookie(w, r, u.ID)
	writeJSON(w, http.StatusCreated, auth.User{
		ID:          u.ID,
		Handle:      u.Handle,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	u, err := s.q.GetUserByHandleOrEmail(r.Context(), strings.TrimSpace(body.Identifier))
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	ok, err := auth.VerifyPassword(body.Password, u.PasswordHash)
	if err != nil || !ok {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	s.issueSessionCookie(w, r, u.ID)
	writeJSON(w, http.StatusOK, auth.User{
		ID:          u.ID,
		Handle:      u.Handle,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" && s.q != nil {
		_ = s.q.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	auth.ClearSessionCookie(w, s.cfg.CookieSecure)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, u)
}

type roadmapDTO struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Track       string          `json:"track"`
	Description string          `json:"description"`
	Spec        json.RawMessage `json:"spec"`
	CommitSha   string          `json:"commitSha"`
}

func toRoadmapDTO(r db.Roadmap) roadmapDTO {
	spec := json.RawMessage(r.SpecJson)
	if len(spec) == 0 {
		spec = json.RawMessage("{}")
	}
	return roadmapDTO{
		Slug:        r.Slug,
		Title:       r.Title,
		Track:       r.Track,
		Description: r.Description,
		Spec:        spec,
		CommitSha:   r.CommitSha,
	}
}

type unitDTO struct {
	Slug       string          `json:"slug"`
	Title      string          `json:"title"`
	Source     string          `json:"source"`
	CourseName string          `json:"courseName"`
	Mode       string          `json:"mode"`
	Category   string          `json:"category"`
	Difficulty string          `json:"difficulty"`
	Points     int32           `json:"points"`
	Tags       []string        `json:"tags"`
	Markdown   string          `json:"markdown"`
	Spec       json.RawMessage `json:"spec"`
	CommitSha  string          `json:"commitSha"`
}

func toUnitDTO(u db.Unit) unitDTO {
	spec := json.RawMessage(u.SpecJson)
	if len(spec) == 0 {
		spec = json.RawMessage("{}")
	}
	tags := u.Tags
	if tags == nil {
		tags = []string{}
	}
	return unitDTO{
		Slug:       u.Slug,
		Title:      u.Title,
		Source:     u.Source,
		CourseName: u.CourseName,
		Mode:       u.Mode,
		Category:   u.Category,
		Difficulty: u.Difficulty,
		Points:     u.Points,
		Tags:       tags,
		Markdown:   u.Markdown,
		Spec:       spec,
		CommitSha:  u.CommitSha,
	}
}

type blogDTO struct {
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	Kind           string   `json:"kind"`
	Author         string   `json:"author"`
	PublishedAt    string   `json:"publishedAt"`
	ReadMinutes    int32    `json:"readMinutes"`
	Tags           []string `json:"tags"`
	LinkedUnitSlug string   `json:"linkedUnitSlug,omitempty"`
	Summary        string   `json:"summary"`
	Markdown       string   `json:"markdown"`
}

func toBlogDTO(b db.BlogPost) blogDTO {
	tags := b.Tags
	if tags == nil {
		tags = []string{}
	}
	return blogDTO{
		Slug:           b.Slug,
		Title:          b.Title,
		Kind:           b.Kind,
		Author:         b.Author,
		PublishedAt:    b.PublishedAt,
		ReadMinutes:    b.ReadMinutes,
		Tags:           tags,
		LinkedUnitSlug: b.LinkedUnitSlug,
		Summary:        b.Summary,
		Markdown:       b.Markdown,
	}
}

type examDTO struct {
	ID                   string          `json:"id"`
	Title                string          `json:"title"`
	Description          string          `json:"description"`
	DurationMinutes      int32           `json:"durationMinutes"`
	PinCommitSha         bool            `json:"pinCommitSha"`
	InstructionsMarkdown string          `json:"instructionsMarkdown"`
	Tasks                json.RawMessage `json:"tasks"`
	CommitSha            string          `json:"commitSha"`
}

func toExamDTO(e db.Exam) examDTO {
	tasks := json.RawMessage(e.TasksJson)
	if len(tasks) == 0 {
		tasks = json.RawMessage("[]")
	}
	return examDTO{
		ID:                   e.ID,
		Title:                e.Title,
		Description:          e.Description,
		DurationMinutes:      e.DurationMinutes,
		PinCommitSha:         e.PinCommitSha,
		InstructionsMarkdown: e.InstructionsMarkdown,
		Tasks:                tasks,
		CommitSha:            e.CommitSha,
	}
}

func (s *Server) handleListRoadmaps(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListRoadmaps(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]roadmapDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toRoadmapDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetRoadmap(w http.ResponseWriter, r *http.Request) {
	row, err := s.q.GetRoadmap(r.Context(), r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "roadmap not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toRoadmapDTO(row))
}

func (s *Server) handleListUnits(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListUnits(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]unitDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toUnitDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetUnit(w http.ResponseWriter, r *http.Request) {
	row, err := s.q.GetUnit(r.Context(), r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "unit not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toUnitDTO(row))
}

func (s *Server) handleListBlog(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListBlogPosts(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]blogDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toBlogDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetBlog(w http.ResponseWriter, r *http.Request) {
	row, err := s.q.GetBlogPost(r.Context(), r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toBlogDTO(row))
}

func (s *Server) handleListExams(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListExams(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]examDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toExamDTO(row))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleStartExam(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	ex, err := s.q.GetExam(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "exam not found")
		return
	}
	attempt, err := s.q.StartExamAttempt(r.Context(), db.StartExamAttemptParams{
		ID:              newID("att"),
		ExamID:          ex.ID,
		UserID:          u.ID,
		PinnedCommitSha: ex.CommitSha,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, attempt)
}

func (s *Server) handleSubmitExam(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		Score int32 `json:"score"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if err := s.q.SubmitExamAttempt(r.Context(), db.SubmitExamAttemptParams{
		ExamID: r.PathValue("id"),
		UserID: u.ID,
		Score:  pgtype.Int4{Int32: body.Score, Valid: true},
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"submitted": true})
}

func (s *Server) handleUpdateExamReport(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		ReportDraft string `json:"reportDraft"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.q.UpdateExamAttemptReport(r.Context(), db.UpdateExamAttemptReportParams{
		ExamID:      r.PathValue("id"),
		UserID:      u.ID,
		ReportDraft: body.ReportDraft,
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"saved": true})
}

func (s *Server) handleSubmitFlag(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	unit, err := s.q.GetUnit(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "unit not found")
		return
	}
	var body struct {
		Flag       string `json:"flag"`
		InstanceID string `json:"instanceId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !grading.VerifyDynamicFlag(s.cfg.FlagHMACSecret, "FLAG{", u.ID, unit.Slug, body.InstanceID, body.Flag) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "Incorrect flag signature."})
		return
	}
	if err := s.q.UpsertUserUnitSolve(r.Context(), db.UpsertUserUnitSolveParams{
		UserID:       u.ID,
		UnitSlug:     unit.Slug,
		PointsEarned: unit.Points,
		Detail:       "Dynamic HMAC flag verified",
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "points": unit.Points})
}

func (s *Server) handleCreateSubmission(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		Language string `json:"language"`
		Code     string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	sub, err := s.q.CreateSubmission(r.Context(), db.CreateSubmissionParams{
		ID:       newID("sub"),
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
		Language: body.Language,
		Code:     body.Code,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, sub)
}

func (s *Server) handleListClassrooms(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	if u.Role == "instructor" || u.Role == "admin" {
		rows, err := s.q.ListClassroomsForInstructor(r.Context(), u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rows)
		return
	}
	rows, err := s.q.ListClassroomsForStudent(r.Context(), u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleCreateClassroom(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		Name string `json:"name"`
		Term string `json:"term"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	cls, err := s.q.CreateClassroom(r.Context(), db.CreateClassroomParams{
		ID:           newID("cls"),
		Name:         strings.TrimSpace(body.Name),
		Term:         strings.TrimSpace(body.Term),
		InviteCode:   strings.ToUpper(newID("INV")),
		InstructorID: u.ID,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, cls)
}

func (s *Server) handleJoinClassroom(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		InviteCode string `json:"inviteCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	cls, err := s.q.GetClassroomByInviteCode(r.Context(), strings.TrimSpace(body.InviteCode))
	if err != nil {
		writeErr(w, http.StatusNotFound, "invalid invite code")
		return
	}
	if err := s.q.AddClassroomMember(r.Context(), db.AddClassroomMemberParams{
		ClassroomID: cls.ID,
		UserID:      u.ID,
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cls)
}

func (s *Server) handleClassroomGradebook(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListClassroomGradebook(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleMySolves(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	rows, err := s.q.ListUserSolves(r.Context(), u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type solveDTO struct {
		UnitSlug     string `json:"unitSlug"`
		PointsEarned int32  `json:"pointsEarned"`
		Detail       string `json:"detail"`
		SolvedAt     string `json:"solvedAt"`
	}
	out := make([]solveDTO, 0, len(rows))
	for _, row := range rows {
		ts := ""
		if row.SolvedAt.Valid {
			ts = row.SolvedAt.Time.Format(time.RFC3339)
		}
		out = append(out, solveDTO{
			UnitSlug:     row.UnitSlug,
			PointsEarned: row.PointsEarned,
			Detail:       row.Detail,
			SolvedAt:     ts,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleClassroomDetails(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cls, err := s.q.GetClassroomByID(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "classroom not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	members, err := s.q.ListClassroomMembers(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	assignments, err := s.q.ListClassroomAssignments(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	gradebook, err := s.q.ListClassroomGradebook(r.Context(), id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	type studentDTO struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Handle string `json:"handle"`
	}
	type assignDTO struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		TargetType string `json:"targetType"`
		TargetSlug string `json:"targetSlug"`
		DueDate    string `json:"dueDate"`
		MaxPoints  int32  `json:"maxPoints"`
	}
	type gradeDTO struct {
		StudentID    string  `json:"studentId"`
		AssignmentID string  `json:"assignmentId"`
		Status       string  `json:"status"`
		Score        int32   `json:"score"`
		SubmittedAt  *string `json:"submittedAt"`
		Detail       string  `json:"detail"`
	}

	studentsOut := make([]studentDTO, 0, len(members))
	for _, m := range members {
		studentsOut = append(studentsOut, studentDTO{
			ID:     m.ID,
			Name:   m.DisplayName,
			Handle: m.Handle,
		})
	}
	assignOut := make([]assignDTO, 0, len(assignments))
	for _, a := range assignments {
		assignOut = append(assignOut, assignDTO{
			ID:         a.ID,
			Title:      a.Title,
			TargetType: a.TargetType,
			TargetSlug: a.TargetSlug,
			DueDate:    a.DueDate,
			MaxPoints:  a.MaxPoints,
		})
	}
	gradesOut := make([]gradeDTO, 0, len(gradebook))
	for _, g := range gradebook {
		status := "missing"
		var submittedAt *string
		if g.SolvedAt.Valid {
			status = "graded"
			s := g.SolvedAt.Time.Format("2006-01-02 15:04")
			submittedAt = &s
		}
		detail := "Assigned"
		if g.Detail.Valid && g.Detail.String != "" {
			detail = g.Detail.String
		}
		gradesOut = append(gradesOut, gradeDTO{
			StudentID:    g.StudentID,
			AssignmentID: g.AssignmentID,
			Status:       status,
			Score:        g.Score,
			SubmittedAt:  submittedAt,
			Detail:       detail,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":           cls.ID,
		"name":         cls.Name,
		"term":         cls.Term,
		"inviteCode":   cls.InviteCode,
		"instructorId": cls.InstructorID,
		"students":     studentsOut,
		"assignments":  assignOut,
		"grades":       gradesOut,
	})
}

func (s *Server) handleCreateAssignment(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title      string `json:"title"`
		TargetType string `json:"targetType"`
		TargetSlug string `json:"targetSlug"`
		DueDate    string `json:"dueDate"`
		MaxPoints  int32  `json:"maxPoints"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.TargetType == "" {
		body.TargetType = "unit"
	}
	if body.DueDate == "" {
		body.DueDate = "2026-12-20"
	}
	if body.MaxPoints <= 0 {
		body.MaxPoints = 100
	}
	a, err := s.q.CreateAssignment(r.Context(), db.CreateAssignmentParams{
		ID:          newID("asn"),
		ClassroomID: r.PathValue("id"),
		Title:       strings.TrimSpace(body.Title),
		TargetType:  body.TargetType,
		TargetSlug:  strings.TrimSpace(body.TargetSlug),
		DueDate:     body.DueDate,
		MaxPoints:   body.MaxPoints,
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         a.ID,
		"title":      a.Title,
		"targetType": a.TargetType,
		"targetSlug": a.TargetSlug,
		"dueDate":    a.DueDate,
		"maxPoints":  a.MaxPoints,
	})
}

func (s *Server) handleListSyncRuns(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListSyncRuns(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type syncDTO struct {
		ID        int64  `json:"id"`
		CommitSha string `json:"commitSha"`
		Trigger   string `json:"trigger"`
		Status    string `json:"status"`
		Summary   string `json:"summary"`
		Timestamp string `json:"timestamp"`
	}
	out := make([]syncDTO, 0, len(rows))
	for _, row := range rows {
		ts := ""
		if row.CreatedAt.Valid {
			ts = row.CreatedAt.Time.Format("2006-01-02 15:04")
		}
		out = append(out, syncDTO{
			ID:        row.ID,
			CommitSha: row.CommitSha,
			Trigger:   row.TriggerSource,
			Status:    row.Status,
			Summary:   row.Summary,
			Timestamp: ts,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTriggerSync(w http.ResponseWriter, r *http.Request) {
	if s.cfg.ContentDir == "" {
		writeErr(w, http.StatusBadRequest, "CONTENT_DIR is not configured on server")
		return
	}
	bundle, err := catalog.LoadDirectory(s.cfg.ContentDir)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	commit := newID("sync")
	if err := catalog.SyncBundle(r.Context(), s.q, bundle, commit, "cli"); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"commitSha": commit,
		"roadmaps":  len(bundle.Roadmaps),
		"units":     len(bundle.Units),
		"exams":     len(bundle.Exams),
		"blogPosts": len(bundle.BlogPosts),
	})
}

func (s *Server) handleForgejoWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read body failed")
		return
	}
	sig := r.Header.Get("X-Hub-Signature-256")
	if !catalog.VerifyForgejoSignature(s.cfg.ForgejoWebhookSecret, body, sig) {
		writeErr(w, http.StatusUnauthorized, "invalid webhook signature")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if s.cfg.WebDistDir == "" {
		http.NotFound(w, r)
		return
	}
	clean := filepath.Clean(r.URL.Path)
	candidate := filepath.Join(s.cfg.WebDistDir, clean)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
		http.ServeFile(w, r, candidate)
		return
	}
	http.ServeFile(w, r, filepath.Join(s.cfg.WebDistDir, "index.html"))
}

func (s *Server) issueSessionCookie(w http.ResponseWriter, r *http.Request, userID string) {
	raw, hash, err := auth.GenerateSessionToken()
	if err != nil {
		return
	}
	ttl := 7 * 24 * time.Hour
	_ = s.q.CreateSession(r.Context(), db.CreateSessionParams{
		TokenHash: hash,
		UserID:    userID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(ttl), Valid: true},
	})
	auth.SetSessionCookie(w, raw, ttl, s.cfg.CookieSecure)
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
