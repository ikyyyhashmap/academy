package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"academy/internal/runner"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	addr := envOr("LISTEN_ADDR", ":8095")
	controlURL := strings.TrimRight(os.Getenv("CONTROL_PLANE_URL"), "/")
	token := os.Getenv("RUNNER_AUTH_TOKEN")
	labs := runner.NewLabManager()
	topos := runner.NewTopologyManager()

	if err := runner.CheckNsjail(); err != nil {
		log.Printf("WARNING: Tier 1 code grader disabled: %v (never mocking sandbox)", err)
	} else if controlURL != "" && token != "" {
		go pollTier1Loop(ctx, controlURL, token)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		_, podmanErr := exec.LookPath("podman")
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"nsjail": runner.CheckNsjail() == nil,
			"podman": podmanErr == nil,
			"tier3":  podmanErr == nil,
		})
	})

	requireToken := func(next http.HandlerFunc) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token == "" {
				http.Error(w, "runner token unset", http.StatusServiceUnavailable)
				return
			}
			hdr := r.Header.Get("Authorization")
			if !strings.HasPrefix(hdr, "Bearer ") ||
				subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(hdr, "Bearer ")), []byte(token)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next(w, r)
		})
	}

	mux.Handle("POST /labs/start", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID       string `json:"id"`
			UserID   string `json:"userId"`
			UnitSlug string `json:"unitSlug"`
			Image    string `json:"image"`
			Flag     string `json:"flag"`
			TTLMin   int    `json:"ttlMinutes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		inst, err := labs.StartLab(r.Context(), body.ID, body.UserID, body.UnitSlug, body.Image, body.Flag, time.Duration(body.TTLMin)*time.Minute)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, inst)
	}))

	mux.Handle("POST /labs/stop", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := labs.StopLab(r.Context(), body.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}))

	mux.Handle("GET /labs/{id}/ws", requireToken(func(w http.ResponseWriter, r *http.Request) {
		labs.AttachPTY(w, r, "acad-lab-"+r.PathValue("id"))
	}))

	mux.Handle("POST /network/grade", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			// `script` is the grade.sh body sent by the control plane from the
			// synced content repo (instructor-authored, validated at sync). It is
			// never sourced from a student request. `scriptPath` is kept for
			// backward compatibility; supplying both or neither is rejected.
			Script     string `json:"script"`
			ScriptPath string `json:"scriptPath"`
			LabPrefix  string `json:"labPrefix"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		ok, out, err := runner.RunHostGrader(r.Context(), body.Script, body.ScriptPath, body.LabPrefix)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"passed": ok, "output": out})
	}))

	mux.Handle("POST /network/start", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID     string              `json:"id"`
			Spec   runner.TopologySpec `json:"spec"`
			TTLMin int                 `json:"ttlMinutes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
			http.Error(w, "invalid json or missing id", http.StatusBadRequest)
			return
		}
		inst, err := topos.StartTopology(r.Context(), body.ID, body.Spec, time.Duration(body.TTLMin)*time.Minute)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, inst)
	}))

	mux.Handle("POST /network/stop", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
			http.Error(w, "invalid json or missing id", http.StatusBadRequest)
			return
		}
		if err := topos.StopTopology(r.Context(), body.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}))

	mux.Handle("GET /network/{id}/{node}/ws", requireToken(func(w http.ResponseWriter, r *http.Request) {
		topos.AttachNodePTY(w, r, r.PathValue("id"), r.PathValue("node"))
	}))

	mux.Handle("POST /network/pcap", requireToken(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Container string `json:"container"`
			Iface     string `json:"iface"`
			Count     int    `json:"count"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Iface == "" {
			http.Error(w, "invalid json or missing iface", http.StatusBadRequest)
			return
		}
		pcap, err := runner.CaptureLinkPCAP(r.Context(), body.Container, body.Iface, body.Count)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.tcpdump.pcap")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(pcap)
	}))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("academy runnerd listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func pollTier1Loop(ctx context.Context, controlURL, token string) {
	client := &http.Client{Timeout: 15 * time.Second}
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, controlURL+"/api/internal/runner/claim", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			if resp.StatusCode != http.StatusOK {
				resp.Body.Close()
				continue
			}
			var job struct {
				ID            string `json:"id"`
				UserID        string `json:"userId"`
				UnitSlug      string `json:"unitSlug"`
				Language      string `json:"language"`
				Code          string `json:"code"`
				TimeLimitMs   int    `json:"timeLimitMs"`
				MemoryLimitMb int    `json:"memoryLimitMb"`
				Tests         []struct {
					Input          string `json:"input"`
					ExpectedOutput string `json:"expectedOutput"`
				} `json:"tests"`
			}
			err = json.NewDecoder(resp.Body).Decode(&job)
			resp.Body.Close()
			if err != nil || job.ID == "" {
				continue
			}

			tests := make([]runner.TestCase, 0, len(job.Tests))
			for _, tc := range job.Tests {
				tests = append(tests, runner.TestCase{
					Input:          tc.Input,
					ExpectedOutput: tc.ExpectedOutput,
				})
			}
			res, gerr := runner.GradeCode(ctx, runner.GradeRequest{
				Language:    job.Language,
				Code:        job.Code,
				TimeLimitMs: job.TimeLimitMs,
				MemoryMB:    job.MemoryLimitMb,
				Tests:       tests,
			})
			if gerr != nil {
				res = runner.GradeResult{Verdict: "RE", Stdout: gerr.Error()}
			}
			payload, _ := json.Marshal(map[string]any{
				"id":          job.ID,
				"userId":      job.UserID,
				"unitSlug":    job.UnitSlug,
				"verdict":     res.Verdict,
				"runtimeMs":   res.RuntimeMs,
				"memoryMb":    res.MemoryMb,
				"passedTests": res.PassedTests,
				"totalTests":  res.TotalTests,
				"stdout":      res.Stdout,
			})
			compReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, controlURL+"/api/internal/runner/complete", bytes.NewReader(payload))
			compReq.Header.Set("Authorization", "Bearer "+token)
			compReq.Header.Set("Content-Type", "application/json")
			if compResp, err := client.Do(compReq); err == nil {
				compResp.Body.Close()
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
