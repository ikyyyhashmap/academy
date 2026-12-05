package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"academy/internal/auth"
	"academy/internal/catalog"
	"academy/internal/db"
	"academy/internal/grading"
	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Config struct {
	FlagHMACSecret       string
	ForgejoWebhookSecret string
	WebDistDir           string
	ContentDir           string
	ContentGitURL        string
	RunnerAuthToken      string
	RunnerURL            string
	CookieSecure         bool
}

type Server struct {
	q      *db.Queries
	cfg    Config
	mux    *http.ServeMux
	rl     *RateLimiter
	syncMu sync.Mutex
}

func New(q *db.Queries, cfg Config) *Server {
	s := &Server{
		q:   q,
		cfg: cfg,
		mux: http.NewServeMux(),
		rl:  NewRateLimiter(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.withSession(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.Handle("POST /api/auth/register", s.rl.Middleware(5, time.Minute)(http.HandlerFunc(s.handleRegister)))
	s.mux.Handle("POST /api/auth/login", s.rl.Middleware(10, time.Minute)(http.HandlerFunc(s.handleLogin)))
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
	s.mux.HandleFunc("GET /api/exams/{id}", s.handleGetExam)
	s.mux.HandleFunc("GET /api/leaderboard", s.handleLeaderboard)

	s.mux.Handle("POST /api/labs/{slug}/start", auth.RequireAuth(http.HandlerFunc(s.handleStartLab)))
	s.mux.Handle("POST /api/labs/{slug}/stop", auth.RequireAuth(http.HandlerFunc(s.handleStopLab)))
	s.mux.Handle("POST /api/labs/{slug}/extend", auth.RequireAuth(http.HandlerFunc(s.handleExtendLab)))
	s.mux.Handle("GET /api/labs/{slug}/ws", auth.RequireAuth(http.HandlerFunc(s.handleLabWS)))
	s.mux.Handle("GET /api/labs/{slug}/nodes/{node}/ws", auth.RequireAuth(http.HandlerFunc(s.handleLabNodeWS)))
	s.mux.Handle("POST /api/labs/{slug}/grade", s.rl.Middleware(20, time.Minute)(auth.RequireAuth(http.HandlerFunc(s.handleGradeLab))))

	s.mux.Handle("POST /api/exams/{id}/start", auth.RequireAuth(http.HandlerFunc(s.handleStartExam)))
	s.mux.Handle("POST /api/exams/{id}/submit", auth.RequireAuth(http.HandlerFunc(s.handleSubmitExam)))
	s.mux.Handle("PUT /api/exams/{id}/report", auth.RequireAuth(http.HandlerFunc(s.handleUpdateExamReport)))

	s.mux.Handle("POST /api/units/{slug}/flag", s.rl.Middleware(15, time.Minute)(auth.RequireAuth(http.HandlerFunc(s.handleSubmitFlag))))
	s.mux.Handle("GET /api/units/{slug}/submissions", auth.RequireAuth(http.HandlerFunc(s.handleListSubmissions)))
	s.mux.Handle("POST /api/units/{slug}/submissions", auth.RequireAuth(http.HandlerFunc(s.handleCreateSubmission)))

	s.mux.Handle("GET /api/classrooms", auth.RequireAuth(http.HandlerFunc(s.handleListClassrooms)))
	s.mux.Handle("POST /api/classrooms", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleCreateClassroom)))
	s.mux.Handle("POST /api/classrooms/join", auth.RequireAuth(http.HandlerFunc(s.handleJoinClassroom)))
	s.mux.Handle("GET /api/classrooms/{id}/details", auth.RequireAuth(http.HandlerFunc(s.handleClassroomDetails)))
	s.mux.Handle("POST /api/classrooms/{id}/assignments", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleCreateAssignment)))
	s.mux.Handle("GET /api/classrooms/{id}/gradebook", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleClassroomGradebook)))

	s.mux.HandleFunc("GET /api/admin/sync-runs", s.handleListSyncRuns)
	s.mux.Handle("POST /api/admin/sync", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleTriggerSync)))
	s.mux.Handle("GET /api/admin/labs", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleListRunningLabs)))
	s.mux.Handle("POST /api/admin/users/role", auth.RequireRole("instructor", "admin")(http.HandlerFunc(s.handleUpdateUserRole)))

	s.mux.Handle("POST /api/internal/runner/claim", s.requireRunnerToken(http.HandlerFunc(s.handleRunnerClaim)))
	s.mux.Handle("POST /api/internal/runner/complete", s.requireRunnerToken(http.HandlerFunc(s.handleRunnerComplete)))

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
	spec := sanitizeUnitSpecJSON(u.SpecJson)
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

// sanitizeUnitSpecJSON strips hidden evaluation tests before a unit spec is
// exposed over the public catalog API. Sample tests stay visible so the
// workspace "Run" panel can execute them, but hidden inputs and expected
// outputs must never leave the control plane (they are only served to
// runnerd via the authenticated claim endpoint).
func sanitizeUnitSpecJSON(raw []byte) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage("{}")
	}
	var spec map[string]json.RawMessage
	if err := json.Unmarshal(raw, &spec); err != nil {
		return json.RawMessage(raw)
	}
	// The host-side grader body is only ever sent to runnerd; it must not be
	// served by the public catalog API.
	delete(spec, "graderScript")
	testsRaw, ok := spec["tests"]
	if !ok {
		encoded, err := json.Marshal(spec)
		if err != nil {
			return json.RawMessage(raw)
		}
		return encoded
	}
	var tests []map[string]json.RawMessage
	if err := json.Unmarshal(testsRaw, &tests); err != nil {
		return json.RawMessage(raw)
	}
	visible := make([]json.RawMessage, 0, len(tests))
	for _, tc := range tests {
		var hidden bool
		if h, ok := tc["isHidden"]; ok {
			_ = json.Unmarshal(h, &hidden)
		}
		if hidden {
			continue
		}
		encoded, err := json.Marshal(tc)
		if err != nil {
			return json.RawMessage(raw)
		}
		visible = append(visible, encoded)
	}
	if len(visible) == 0 {
		delete(spec, "tests")
	} else {
		encoded, err := json.Marshal(visible)
		if err != nil {
			return json.RawMessage(raw)
		}
		spec["tests"] = encoded
	}
	out, err := json.Marshal(spec)
	if err != nil {
		return json.RawMessage(raw)
	}
	return out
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

func (s *Server) handleGetExam(w http.ResponseWriter, r *http.Request) {
	row, err := s.q.GetExam(r.Context(), r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "exam not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toExamDTO(row))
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

func computeExamScore(tasksJSON []byte, solvedSlugs map[string]bool) int32 {
	var tasks []catalog.ExamTask
	if err := json.Unmarshal(tasksJSON, &tasks); err != nil {
		return 0
	}
	var total int32
	for _, t := range tasks {
		if solvedSlugs[t.UnitSlug] {
			total += int32(t.Points)
		}
	}
	return total
}

func canManageClassroom(u auth.User, instructorID string) bool {
	return u.Role == "admin" || instructorID == u.ID
}

func canAccessClassroom(u auth.User, instructorID string, memberIDs []string) bool {
	if canManageClassroom(u, instructorID) {
		return true
	}
	for _, id := range memberIDs {
		if id == u.ID {
			return true
		}
	}
	return false
}

func validateExamWindow(startedAt time.Time, submitted bool, durationMin int32, now time.Time) (time.Time, int, string) {
	if submitted {
		return time.Time{}, http.StatusConflict, "exam already submitted"
	}
	deadline := startedAt.Add(time.Duration(durationMin)*time.Minute + 30*time.Second)
	if now.After(deadline) {
		return deadline, http.StatusForbidden, "exam duration expired"
	}
	return deadline, 0, ""
}

func (s *Server) handleSubmitExam(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	ex, err := s.q.GetExam(r.Context(), r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "exam not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	attempt, err := s.q.GetActiveExamAttempt(r.Context(), db.GetActiveExamAttemptParams{
		ExamID: ex.ID,
		UserID: u.ID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusBadRequest, "exam attempt not started")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	deadline, errCode, errMsg := validateExamWindow(attempt.StartedAt.Time, attempt.SubmittedAt.Valid, ex.DurationMinutes, time.Now())
	if errCode != 0 {
		writeErr(w, errCode, errMsg)
		return
	}
	solves, err := s.q.ListUserSolves(r.Context(), u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	solvedMap := make(map[string]bool, len(solves))
	for _, sv := range solves {
		if sv.SolvedAt.Valid && !sv.SolvedAt.Time.Before(attempt.StartedAt.Time) && !sv.SolvedAt.Time.After(deadline) {
			solvedMap[sv.UnitSlug] = true
		}
	}
	totalScore := computeExamScore(ex.TasksJson, solvedMap)
	if err := s.q.SubmitExamAttempt(r.Context(), db.SubmitExamAttemptParams{
		ExamID: ex.ID,
		UserID: u.ID,
		Score:  pgtype.Int4{Int32: totalScore, Valid: true},
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"submitted": true, "score": totalScore})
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
	type clsDTO struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Term         string `json:"term"`
		InviteCode   string `json:"inviteCode"`
		InstructorID string `json:"instructorId"`
	}
	var rows []db.Classroom
	var err error
	switch u.Role {
	case "admin":
		rows, err = s.q.ListAllClassrooms(r.Context())
	case "instructor":
		rows, err = s.q.ListClassroomsForInstructor(r.Context(), u.ID)
	default:
		rows, err = s.q.ListClassroomsForStudent(r.Context(), u.ID)
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]clsDTO, 0, len(rows))
	for _, row := range rows {
		code := ""
		if canManageClassroom(u, row.InstructorID) {
			code = row.InviteCode
		}
		out = append(out, clsDTO{
			ID:           row.ID,
			Name:         row.Name,
			Term:         row.Term,
			InviteCode:   code,
			InstructorID: row.InstructorID,
		})
	}
	writeJSON(w, http.StatusOK, out)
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
	u, _ := auth.UserFromContext(r.Context())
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
	if !canManageClassroom(u, cls.InstructorID) {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	rows, err := s.q.ListClassroomGradebook(r.Context(), id)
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
	u, _ := auth.UserFromContext(r.Context())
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
	memberIDs := make([]string, 0, len(members))
	for _, m := range members {
		memberIDs = append(memberIDs, m.ID)
	}
	if !canAccessClassroom(u, cls.InstructorID, memberIDs) {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	isManager := canManageClassroom(u, cls.InstructorID)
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
		if !isManager && m.ID != u.ID {
			continue
		}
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
		if !isManager && g.StudentID != u.ID {
			continue
		}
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

	inviteCode := ""
	if isManager {
		inviteCode = cls.InviteCode
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":           cls.ID,
		"name":         cls.Name,
		"term":         cls.Term,
		"inviteCode":   inviteCode,
		"instructorId": cls.InstructorID,
		"students":     studentsOut,
		"assignments":  assignOut,
		"grades":       gradesOut,
	})
}

func (s *Server) handleCreateAssignment(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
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
	if !canManageClassroom(u, cls.InstructorID) {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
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

func (s *Server) handleListSubmissions(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	rows, err := s.q.ListSubmissionsByUserAndUnit(r.Context(), db.ListSubmissionsByUserAndUnitParams{
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type subDTO struct {
		ID          string  `json:"id"`
		UnitSlug    string  `json:"unitSlug"`
		Language    string  `json:"language"`
		Status      string  `json:"status"`
		Verdict     string  `json:"verdict"`
		RuntimeMs   int32   `json:"runtimeMs"`
		MemoryMb    float64 `json:"memoryMb"`
		PassedTests int32   `json:"passedTests"`
		TotalTests  int32   `json:"totalTests"`
		Stdout      string  `json:"stdout"`
		Timestamp   string  `json:"timestamp"`
	}
	out := make([]subDTO, 0, len(rows))
	for _, row := range rows {
		ts := ""
		if row.CreatedAt.Valid {
			ts = row.CreatedAt.Time.Format("15:04:05")
		}
		out = append(out, subDTO{
			ID:          row.ID,
			UnitSlug:    row.UnitSlug,
			Language:    row.Language,
			Status:      row.Status,
			Verdict:     row.Verdict,
			RuntimeMs:   row.RuntimeMs,
			MemoryMb:    row.MemoryMb,
			PassedTests: row.PassedTests,
			TotalTests:  row.TotalTests,
			Stdout:      row.Stdout,
			Timestamp:   ts,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListRunningLabs(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListRunningLabSessions(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type labDTO struct {
		ID            string `json:"id"`
		StudentName   string `json:"studentName"`
		StudentHandle string `json:"studentHandle"`
		UnitSlug      string `json:"unitSlug"`
		WorkerNode    string `json:"workerNode"`
		Status        string `json:"status"`
		TargetIP      string `json:"targetIp"`
		TtlSeconds    int    `json:"ttlSeconds"`
	}
	out := make([]labDTO, 0, len(rows))
	for _, row := range rows {
		ttl := 0
		if row.TtlExpiresAt.Valid {
			ttl = int(time.Until(row.TtlExpiresAt.Time).Seconds())
			if ttl < 0 {
				ttl = 0
			}
		}
		out = append(out, labDTO{
			ID:            row.ID,
			StudentName:   row.DisplayName,
			StudentHandle: row.Handle,
			UnitSlug:      row.UnitSlug,
			WorkerNode:    row.WorkerNode,
			Status:        row.Status,
			TargetIP:      row.TargetIp,
			TtlSeconds:    ttl,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) requireRunnerToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.RunnerAuthToken == "" {
			writeErr(w, http.StatusServiceUnavailable, "runner auth token not configured")
			return
		}
		const prefix = "Bearer "
		authHdr := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHdr, prefix) {
			writeErr(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		tok := strings.TrimPrefix(authHdr, prefix)
		if subtle.ConstantTimeCompare([]byte(tok), []byte(s.cfg.RunnerAuthToken)) != 1 {
			writeErr(w, http.StatusUnauthorized, "invalid runner token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleRunnerClaim(w http.ResponseWriter, r *http.Request) {
	job, err := s.q.ClaimNextGradingJob(r.Context())
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	var spec catalog.UnitSpec
	if u, err := s.q.GetUnit(r.Context(), job.UnitSlug); err == nil && len(u.SpecJson) > 0 {
		_ = json.Unmarshal(u.SpecJson, &spec)
	}
	tl := spec.TimeLimitMs
	if tl <= 0 {
		tl = 2000
	}
	mem := spec.MemoryLimitMb
	if mem <= 0 {
		mem = 128
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":            job.ID,
		"userId":        job.UserID,
		"unitSlug":      job.UnitSlug,
		"language":      job.Language,
		"code":          job.Code,
		"timeLimitMs":   tl,
		"memoryLimitMb": mem,
		"tests":         spec.Tests,
	})
}

// checkRoleChange enforces least privilege for role assignment: only an admin
// may grant the admin role or modify an existing admin account. Instructors may
// still promote students to instructor.
func checkRoleChange(actorRole, targetRole, newRole string) error {
	if actorRole != "admin" && actorRole != "instructor" {
		return errors.New("insufficient role to modify user roles")
	}
	if actorRole == "admin" {
		return nil
	}
	if targetRole == "admin" {
		return errors.New("only admins can modify admin accounts")
	}
	if newRole == "admin" {
		return errors.New("only admins can grant the admin role")
	}
	return nil
}

func (s *Server) handleUpdateUserRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var body struct {
		Identifier string `json:"identifier"`
		Role       string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	identifier := strings.TrimSpace(body.Identifier)
	if identifier == "" {
		writeErr(w, http.StatusBadRequest, "identifier is required")
		return
	}
	switch body.Role {
	case "student", "instructor", "admin":
	default:
		writeErr(w, http.StatusBadRequest, "invalid role")
		return
	}
	target, err := s.q.GetUserByHandleOrEmail(r.Context(), identifier)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := checkRoleChange(actor.Role, target.Role, body.Role); err != nil {
		writeErr(w, http.StatusForbidden, err.Error())
		return
	}
	if err := s.q.UpdateUserRole(r.Context(), db.UpdateUserRoleParams{
		Handle: identifier,
		Role:   body.Role,
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "identifier": target.Handle, "role": body.Role})
}

func (s *Server) handleRunnerComplete(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID          string  `json:"id"`
		UserID      string  `json:"userId"`
		UnitSlug    string  `json:"unitSlug"`
		Verdict     string  `json:"verdict"`
		RuntimeMs   int32   `json:"runtimeMs"`
		MemoryMb    float64 `json:"memoryMb"`
		PassedTests int32   `json:"passedTests"`
		TotalTests  int32   `json:"totalTests"`
		Stdout      string  `json:"stdout"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.q.CompleteSubmission(r.Context(), db.CompleteSubmissionParams{
		ID:          body.ID,
		Verdict:     body.Verdict,
		RuntimeMs:   body.RuntimeMs,
		MemoryMb:    body.MemoryMb,
		PassedTests: body.PassedTests,
		TotalTests:  body.TotalTests,
		Stdout:      body.Stdout,
	}); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if body.Verdict == "AC" && body.UserID != "" && body.UnitSlug != "" {
		pts := int32(100)
		if unit, err := s.q.GetUnit(r.Context(), body.UnitSlug); err == nil {
			pts = unit.Points
		}
		_ = s.q.UpsertUserUnitSolve(r.Context(), db.UpsertUserUnitSolveParams{
			UserID:       body.UserID,
			UnitSlug:     body.UnitSlug,
			PointsEarned: pts,
			Detail:       "nsjail verified",
		})
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListLeaderboard(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	type lbDTO struct {
		Rank        int    `json:"rank"`
		ID          string `json:"id"`
		Name        string `json:"name"`
		Handle      string `json:"handle"`
		Cohort      string `json:"cohort"`
		SolvedCount int32  `json:"solvedCount"`
		FirstBloods int    `json:"firstBloods"`
		Points      int32  `json:"points"`
		LastSolve   string `json:"lastSolve"`
	}
	out := make([]lbDTO, 0, len(rows))
	for i, row := range rows {
		last := "—"
		if ts, ok := row.LastSolve.(time.Time); ok && !ts.IsZero() {
			last = ts.Format("2006-01-02 15:04")
		}
		out = append(out, lbDTO{
			Rank:        i + 1,
			ID:          row.ID,
			Name:        row.DisplayName,
			Handle:      row.Handle,
			Cohort:      "CS-410",
			SolvedCount: row.SolvedCount,
			FirstBloods: 0,
			Points:      row.Points,
			LastSolve:   last,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleStartLab(w http.ResponseWriter, r *http.Request) {
	if s.cfg.RunnerURL == "" || s.cfg.RunnerAuthToken == "" {
		writeErr(w, http.StatusServiceUnavailable, "runnerd not configured")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	row, spec, ok := s.resolveLabUnit(w, r)
	if !ok {
		return
	}
	slug := row.Slug
	labID := newID("lab")
	ttlMin := 45
	runnerURL := strings.TrimRight(s.cfg.RunnerURL, "/")

	if spec.Mode == "network" {
		s.startNetworkLab(w, r, u.ID, row, spec, labID, ttlMin)
		return
	}

	// CTF (and any non-network lab): per-unit image when declared, else the
	// pinned default. The ref is validated against a strict allowlist before it
	// is ever handed to runnerd.
	image := defaultLabImage
	if spec.Image != "" {
		if !isValidLabImage(spec.Image) {
			writeErr(w, http.StatusBadRequest, "invalid lab image")
			return
		}
		image = spec.Image
	}
	flag := grading.GenerateDynamicFlag(s.cfg.FlagHMACSecret, "FLAG{", u.ID, slug, labID)

	payload, _ := json.Marshal(map[string]any{
		"id":         labID,
		"userId":     u.ID,
		"unitSlug":   slug,
		"image":      image,
		"flag":       flag,
		"ttlMinutes": ttlMin,
	})
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, runnerURL+"/labs/start", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+s.cfg.RunnerAuthToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "runnerd unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		writeErr(w, http.StatusBadGateway, "runnerd error: "+strings.TrimSpace(string(msg)))
		return
	}

	expires := time.Now().Add(time.Duration(ttlMin) * time.Minute)
	_ = s.q.UpsertLabSession(r.Context(), db.UpsertLabSessionParams{
		ID:           labID,
		UserID:       u.ID,
		UnitSlug:     slug,
		WorkerNode:   "thinkstation1",
		Status:       "running",
		TargetIp:     "127.0.0.1",
		TtlExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		StateJson:    ctfSessionState(image),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         labID,
		"status":     "running",
		"targetIp":   "127.0.0.1",
		"ttlSeconds": ttlMin * 60,
		"mode":       spec.Mode,
		"image":      image,
		"nodes":      []any{},
	})
}

// resolveLabUnit loads the unit row and its stored spec for a lab request.
func (s *Server) resolveLabUnit(w http.ResponseWriter, r *http.Request) (db.Unit, catalog.UnitSpec, bool) {
	row, err := s.q.GetUnit(r.Context(), r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "unit not found")
		return db.Unit{}, catalog.UnitSpec{}, false
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return db.Unit{}, catalog.UnitSpec{}, false
	}
	var spec catalog.UnitSpec
	if len(row.SpecJson) > 0 {
		if err := json.Unmarshal(row.SpecJson, &spec); err != nil {
			writeErr(w, http.StatusInternalServerError, "invalid unit spec")
			return db.Unit{}, catalog.UnitSpec{}, false
		}
	}
	spec.Slug, spec.Mode = row.Slug, row.Mode
	return row, spec, true
}

// startNetworkLab launches a mode:network unit's topology.yaml on runnerd
// (Tier 3) and records the session with its node ids in state_json.
func (s *Server) startNetworkLab(w http.ResponseWriter, r *http.Request, userID string, row db.Unit, spec catalog.UnitSpec, labID string, ttlMin int) {
	if spec.TopologyYAML == "" {
		writeErr(w, http.StatusBadRequest, "unit declares no topology")
		return
	}
	topo, err := parseTopologyYAML(spec.TopologyYAML)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid topology: "+err.Error())
		return
	}
	for _, n := range topo.Nodes {
		if !isValidTopologyImage(n.Image) {
			writeErr(w, http.StatusBadRequest, "invalid topology image")
			return
		}
	}
	state := networkSessionState(topo)
	payload, _ := json.Marshal(networkStartRequest{ID: labID, Spec: topo, TTLMinutes: ttlMin})
	if resp, err := s.postRunner(r, "/network/start", payload, 120*time.Second); err != nil {
		writeErr(w, http.StatusBadGateway, "runnerd error: "+err.Error())
		return
	} else {
		resp.Body.Close()
	}

	expires := time.Now().Add(time.Duration(ttlMin) * time.Minute)
	_ = s.q.UpsertLabSession(r.Context(), db.UpsertLabSessionParams{
		ID:           labID,
		UserID:       userID,
		UnitSlug:     row.Slug,
		WorkerNode:   "thinkstation1",
		Status:       "running",
		TargetIp:     "127.0.0.1",
		TtlExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		StateJson:    state,
	})
	writeJSON(w, http.StatusOK, labStartResponse{
		ID:         labID,
		Status:     "running",
		TargetIp:   "127.0.0.1",
		TTLSeconds: ttlMin * 60,
		Mode:       "network",
		Nodes:      topo.Nodes,
	})
}

func (s *Server) handleStopLab(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	sess, err := s.q.GetLabSession(r.Context(), db.GetLabSessionParams{
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
	})
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	stopPath := "/labs/stop"
	if isNetworkSession(sess.StateJson) {
		stopPath = "/network/stop"
	}
	if s.cfg.RunnerURL != "" && s.cfg.RunnerAuthToken != "" {
		payload, _ := json.Marshal(map[string]string{"id": sess.ID})
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, strings.TrimRight(s.cfg.RunnerURL, "/")+stopPath, bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+s.cfg.RunnerAuthToken)
		req.Header.Set("Content-Type", "application/json")
		if resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req); err == nil {
			resp.Body.Close()
		}
	}
	_ = s.q.UpdateLabSessionStatus(r.Context(), db.UpdateLabSessionStatusParams{
		ID:     sess.ID,
		Status: "stopped",
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleExtendLab(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	sess, err := s.q.GetLabSession(r.Context(), db.GetLabSessionParams{
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, "no active lab session")
		return
	}
	_ = s.q.ExtendLabSessionTTL(r.Context(), db.ExtendLabSessionTTLParams{
		ID:   sess.ID,
		Secs: 1800,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) proxyLabWebSocket(w http.ResponseWriter, r *http.Request, upstreamPath string) {
	wsBase := strings.Replace(strings.TrimRight(s.cfg.RunnerURL, "/"), "http://", "ws://", 1)
	wsBase = strings.Replace(wsBase, "https://", "wss://", 1)
	upstream, _, err := websocket.Dial(r.Context(), wsBase+upstreamPath, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"Bearer " + s.cfg.RunnerAuthToken}},
	})
	if err != nil {
		writeErr(w, http.StatusBadGateway, "runnerd ws dial failed")
		return
	}
	defer upstream.CloseNow()

	client, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer client.Close(websocket.StatusNormalClosure, "closed")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		defer cancel()
		for {
			typ, data, err := upstream.Read(ctx)
			if err != nil {
				return
			}
			if err := client.Write(ctx, typ, data); err != nil {
				return
			}
		}
	}()

	for {
		typ, data, err := client.Read(ctx)
		if err != nil {
			break
		}
		if err := upstream.Write(ctx, typ, data); err != nil {
			break
		}
	}
}

func (s *Server) handleLabWS(w http.ResponseWriter, r *http.Request) {
	if s.cfg.RunnerURL == "" || s.cfg.RunnerAuthToken == "" {
		writeErr(w, http.StatusServiceUnavailable, "runnerd not configured")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	sess, err := s.q.GetLabSession(r.Context(), db.GetLabSessionParams{
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
	})
	if err != nil || sess.Status != "running" {
		writeErr(w, http.StatusNotFound, "no running lab session")
		return
	}

	s.proxyLabWebSocket(w, r, "/labs/"+sess.ID+"/ws")
}

// handleLabNodeWS proxies a browser WebSocket to one node's PTY of a running
// network lab. The node id is checked against the session's persisted node list
// so a student can only reach containers of their own topology.
func (s *Server) handleLabNodeWS(w http.ResponseWriter, r *http.Request) {
	if s.cfg.RunnerURL == "" || s.cfg.RunnerAuthToken == "" {
		writeErr(w, http.StatusServiceUnavailable, "runnerd not configured")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	sess, err := s.q.GetLabSession(r.Context(), db.GetLabSessionParams{
		UserID:   u.ID,
		UnitSlug: r.PathValue("slug"),
	})
	if err != nil || sess.Status != "running" {
		writeErr(w, http.StatusNotFound, "no running lab session")
		return
	}
	node := r.PathValue("node")
	if !sessionHasNode(sess.StateJson, node) {
		writeErr(w, http.StatusNotFound, "unknown topology node")
		return
	}

	s.proxyLabWebSocket(w, r, nodeWSPath(sess.ID, node))
}

// handleGradeLab runs the unit's host-side grade.sh against the caller's
// running network lab ("Check Results"). The script body originates from the
// synced content repo (instructor-authored) and never from the request, so
// the grader trust boundary is unchanged from a CTF flag check.
func (s *Server) handleGradeLab(w http.ResponseWriter, r *http.Request) {
	if s.cfg.RunnerURL == "" || s.cfg.RunnerAuthToken == "" {
		writeErr(w, http.StatusServiceUnavailable, "runnerd not configured")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	row, spec, ok := s.resolveLabUnit(w, r)
	if !ok {
		return
	}
	if spec.Mode != "network" {
		writeErr(w, http.StatusBadRequest, "unit is not a network lab")
		return
	}
	sess, err := s.q.GetLabSession(r.Context(), db.GetLabSessionParams{
		UserID:   u.ID,
		UnitSlug: row.Slug,
	})
	if err != nil || sess.Status != "running" {
		writeErr(w, http.StatusNotFound, "no running lab session")
		return
	}
	if spec.GraderScript == "" {
		writeErr(w, http.StatusBadRequest, "unit declares no grader script")
		return
	}
	// labPrefix matches runner.TopologyManager's container naming:
	// acad-net-<topologyID>-<nodeID>.
	payload, _ := json.Marshal(networkGradeRequest{
		Script:    spec.GraderScript,
		LabPrefix: "acad-net-" + sess.ID,
	})
	resp, err := s.postRunner(r, "/network/grade", payload, 120*time.Second)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "runnerd error: "+err.Error())
		return
	}
	defer resp.Body.Close()
	var res struct {
		Passed bool   `json:"passed"`
		Output string `json:"output"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&res); err != nil {
		writeErr(w, http.StatusBadGateway, "invalid runnerd grade response")
		return
	}
	if res.Passed {
		// Same ledger as a verified CTF flag: UpsertUserUnitSolve.
		if err := s.q.UpsertUserUnitSolve(r.Context(), db.UpsertUserUnitSolveParams{
			UserID:       u.ID,
			UnitSlug:     row.Slug,
			PointsEarned: row.Points,
			Detail:       "Network objectives graded host-side (grade.sh)",
		}); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	objectives := topologyObjectives(spec.TopologyYAML)
	writeJSON(w, http.StatusOK, labGradeResponse{
		Passed:     res.Passed,
		Output:     res.Output,
		Objectives: objectives,
		Points:     row.Points,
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

	var payload struct {
		After string `json:"after"`
	}
	_ = json.Unmarshal(body, &payload)
	commitSHA := strings.TrimSpace(payload.After)
	if len(commitSHA) > 12 {
		commitSHA = commitSHA[:12]
	}

	if s.cfg.ContentDir != "" && s.q != nil {
		go func(sha string) {
			s.syncMu.Lock()
			defer s.syncMu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			contentDir := s.cfg.ContentDir
			if s.cfg.ContentGitURL != "" {
				repoDir := "/tmp/academy-content-repo"
				pulledSHA, err := catalog.PullGitRepo(ctx, s.cfg.ContentGitURL, repoDir)
				if err != nil {
					log.Printf("webhook git pull failed: %v", err)
					_ = s.q.InsertSyncRun(ctx, db.InsertSyncRunParams{
						CommitSha:     sha,
						TriggerSource: "webhook",
						Status:        "warning",
						Summary:       "git pull failed: " + err.Error(),
					})
					return
				}
				contentDir = catalog.ResolveContentRoot(repoDir)
				if sha == "" {
					sha = pulledSHA
				}
			}

			bundle, err := catalog.LoadDirectory(contentDir)
			if err != nil {
				log.Printf("webhook catalog load failed: %v", err)
				_ = s.q.InsertSyncRun(ctx, db.InsertSyncRunParams{
					CommitSha:     sha,
					TriggerSource: "webhook",
					Status:        "warning",
					Summary:       "catalog validation failed: " + err.Error(),
				})
				return
			}
			if err := catalog.SyncBundle(ctx, s.q, bundle, sha, "webhook"); err != nil {
				log.Printf("webhook catalog sync failed: %v", err)
			}
		}(commitSHA)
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
