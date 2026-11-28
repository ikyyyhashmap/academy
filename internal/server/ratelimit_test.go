package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiterAllowAndMiddleware(t *testing.T) {
	rl := NewRateLimiter()
	now := time.Now()

	for i := 0; i < 3; i++ {
		ok, _ := rl.Allow("10.0.0.1", 3, time.Minute, now)
		if !ok {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}
	if ok, retry := rl.Allow("10.0.0.1", 3, time.Minute, now); ok || retry <= 0 {
		t.Fatalf("expected 4th request to be rate limited, got ok=%v retry=%v", ok, retry)
	}

	// Window reset allows again
	if ok, _ := rl.Allow("10.0.0.1", 3, time.Minute, now.Add(61*time.Second)); !ok {
		t.Fatal("expected request after window reset to be allowed")
	}

	mw := rl.Middleware(1, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req1 := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req1.Header.Set("X-Forwarded-For", "192.168.1.50, 172.16.1.100")
	rec1 := httptest.NewRecorder()
	mw.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req2.Header.Set("X-Forwarded-For", "192.168.1.50")
	rec2 := httptest.NewRecorder()
	mw.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec2.Code)
	}
}
