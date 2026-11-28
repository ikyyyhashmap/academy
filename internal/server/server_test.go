package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"academy/internal/auth"
	"academy/internal/db"
)

func TestHealthAndAuthGuards(t *testing.T) {
	srv := New(nil, Config{
		FlagHMACSecret:       "flag-secret",
		ForgejoWebhookSecret: "webhook-secret",
	})
	h := srv.Handler()

	// Health -> 200
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/health, got %d", rec.Code)
	}

	// Protected endpoint without session -> 401
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/classrooms", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/classrooms, got %d", rec.Code)
	}

	// Webhook with bad signature -> 401
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/forgejo", bytes.NewBufferString(`{"after":"abc"}`))
	req.Header.Set("X-Hub-Signature-256", "sha256=bad")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid webhook signature, got %d", rec.Code)
	}
}

func TestRoadmapDTORawJSON(t *testing.T) {
	dto := toRoadmapDTO(db.Roadmap{
		Slug:        "net",
		Title:       "Net",
		Track:       "Sec",
		Description: "Desc",
		SpecJson:    []byte(`{"nodes":[{"id":"a"}]}`),
		CommitSha:   "abc",
	})
	raw, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal dto: %v", err)
	}
	if !strings.Contains(string(raw), `"spec":{"nodes":[{"id":"a"}]}`) {
		t.Fatalf("expected raw JSON object for spec, got %s", string(raw))
	}
}

func TestUnitDTOStripsHiddenTests(t *testing.T) {
	spec := `{"slug":"dijkstra","templates":{"python":"def solve(): pass"},"tests":[` +
		`{"name":"sample1","input":"1 2","expectedOutput":"3"},` +
		`{"name":"hidden1","input":"4 5","expectedOutput":"9","isHidden":true}]}`
	raw, err := json.Marshal(toUnitDTO(db.Unit{Slug: "dijkstra", Mode: "code", SpecJson: []byte(spec)}))
	if err != nil {
		t.Fatalf("marshal dto: %v", err)
	}
	got := string(raw)
	if strings.Contains(got, "hidden1") || strings.Contains(got, `"4 5"`) || strings.Contains(got, `"expectedOutput":"9"`) {
		t.Fatalf("hidden test case leaked to public DTO: %s", got)
	}
	if !strings.Contains(got, `"sample1"`) || !strings.Contains(got, `"templates"`) {
		t.Fatalf("visible sample test or template dropped: %s", got)
	}
}

func TestUnitDTOWithoutTestsIsUnchanged(t *testing.T) {
	spec := `{"slug":"ospf","mode":"network","topologyYaml":"nodes: []"}`
	raw, err := json.Marshal(toUnitDTO(db.Unit{Slug: "ospf", Mode: "network", SpecJson: []byte(spec)}))
	if err != nil {
		t.Fatalf("marshal dto: %v", err)
	}
	if !strings.Contains(string(raw), `"topologyYaml":"nodes: []"`) {
		t.Fatalf("unrelated spec fields were lost: %s", string(raw))
	}
}

func TestCheckRoleChange(t *testing.T) {
	cases := []struct {
		actor, target, newRole string
		allowed                bool
	}{
		{"admin", "student", "admin", true},
		{"admin", "admin", "instructor", true},
		{"instructor", "student", "instructor", true},
		{"instructor", "student", "student", true},
		{"instructor", "student", "admin", false},
		{"instructor", "admin", "student", false},
		{"student", "student", "instructor", false},
	}
	for _, tc := range cases {
		err := checkRoleChange(tc.actor, tc.target, tc.newRole)
		if (err == nil) != tc.allowed {
			t.Fatalf("checkRoleChange(%q,%q,%q) = %v, want allowed=%v", tc.actor, tc.target, tc.newRole, err, tc.allowed)
		}
	}
}

func TestComputeExamScore(t *testing.T) {
	tasksJSON := []byte(`[{"unitSlug":"u1","points":60},{"unitSlug":"u2","points":40}]`)
	if got := computeExamScore(tasksJSON, map[string]bool{"u1": true}); got != 60 {
		t.Fatalf("expected 60, got %d", got)
	}
	if got := computeExamScore(tasksJSON, map[string]bool{"u1": true, "u2": true}); got != 100 {
		t.Fatalf("expected 100, got %d", got)
	}
}

func TestCanAccessClassroom(t *testing.T) {
	stu := auth.User{ID: "u-stu", Role: "student"}
	other := auth.User{ID: "u-other", Role: "student"}
	inst := auth.User{ID: "u-inst", Role: "instructor"}
	otherInst := auth.User{ID: "u-inst2", Role: "instructor"}
	adm := auth.User{ID: "u-adm", Role: "admin"}

	if !canAccessClassroom(stu, "u-inst", []string{"u-stu"}) {
		t.Fatal("enrolled student should access classroom")
	}
	if canAccessClassroom(other, "u-inst", []string{"u-stu"}) {
		t.Fatal("non-member student should not access classroom")
	}
	if !canAccessClassroom(inst, "u-inst", nil) {
		t.Fatal("owner instructor should access classroom")
	}
	if canAccessClassroom(otherInst, "u-inst", nil) {
		t.Fatal("non-owner instructor should not access classroom")
	}
	if !canAccessClassroom(adm, "u-inst", nil) {
		t.Fatal("admin should access any classroom")
	}
}

func TestValidateExamWindow(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	if _, code, _ := validateExamWindow(start, true, 90, start.Add(10*time.Minute)); code != http.StatusConflict {
		t.Fatalf("expected 409 for already submitted, got %d", code)
	}
	if _, code, _ := validateExamWindow(start, false, 90, start.Add(92*time.Minute)); code != http.StatusForbidden {
		t.Fatalf("expected 403 for expired exam, got %d", code)
	}
	if _, code, _ := validateExamWindow(start, false, 90, start.Add(45*time.Minute)); code != 0 {
		t.Fatalf("expected 0 for valid window, got %d", code)
	}
}
