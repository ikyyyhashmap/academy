package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
