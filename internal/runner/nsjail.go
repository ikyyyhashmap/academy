package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type NsjailConfig struct {
	WorkDir       string
	TimeLimitS    int
	MemoryLimitMB int
	Command       []string
}

type TestCase struct {
	Input          string
	ExpectedOutput string
}

type GradeRequest struct {
	Language    string
	Code        string
	TimeLimitMs int
	MemoryMB    int
	Tests       []TestCase
}

type GradeResult struct {
	Verdict     string  `json:"verdict"`
	RuntimeMs   int32   `json:"runtimeMs"`
	MemoryMb    float64 `json:"memoryMb"`
	PassedTests int32   `json:"passedTests"`
	TotalTests  int32   `json:"totalTests"`
	Stdout      string  `json:"stdout"`
}

// CheckNsjail verifies that nsjail is installed on the host.
// Never mock or bypass sandbox execution when nsjail is absent.
func CheckNsjail() error {
	if _, err := exec.LookPath("nsjail"); err != nil {
		return fmt.Errorf("nsjail binary not found in PATH: %w", err)
	}
	return nil
}

// BuildNsjailArgs constructs a strict, network-isolated nsjail command line.
func BuildNsjailArgs(cfg NsjailConfig) []string {
	tl := cfg.TimeLimitS
	if tl <= 0 {
		tl = 2
	}
	mem := cfg.MemoryLimitMB
	if mem <= 0 {
		mem = 128
	}
	args := []string{
		"--mode", "o",
		"--quiet",
		"--time_limit", fmt.Sprintf("%d", tl),
		"--rlimit_as", fmt.Sprintf("%d", mem),
		"--rlimit_cpu", fmt.Sprintf("%d", tl),
		"--rlimit_fsize", "16",
		"--rlimit_nproc", "16",
		"--disable_proc",
		"--bindmount_ro", "/usr",
		"--bindmount_ro", "/lib",
		"--bindmount_ro", "/bin",
	}
	if _, err := os.Stat("/lib64"); err == nil {
		args = append(args, "--bindmount_ro", "/lib64")
	}
	if cfg.WorkDir != "" {
		args = append(args, "--bindmount_ro", cfg.WorkDir+":/work", "--cwd", "/work")
	}
	args = append(args, "--")
	args = append(args, cfg.Command...)
	return args
}

// GradeCode compiles (if needed) and runs code against test cases inside nsjail.
func GradeCode(ctx context.Context, req GradeRequest) (GradeResult, error) {
	if len(req.Tests) == 0 {
		return GradeResult{
			Verdict: "RE",
			Stdout:  "no test cases configured for unit",
		}, nil
	}
	if err := CheckNsjail(); err != nil {
		return GradeResult{}, err
	}

	tmpDir, err := os.MkdirTemp("", "academy-grade-*")
	if err != nil {
		return GradeResult{}, err
	}
	defer os.RemoveAll(tmpDir)

	var runCmd []string
	switch strings.ToLower(req.Language) {
	case "python":
		src := filepath.Join(tmpDir, "solution.py")
		if err := os.WriteFile(src, []byte(req.Code), 0o600); err != nil {
			return GradeResult{}, err
		}
		runCmd = []string{"/usr/bin/python3", "/work/solution.py"}
	case "bash":
		src := filepath.Join(tmpDir, "solution.sh")
		if err := os.WriteFile(src, []byte(req.Code), 0o600); err != nil {
			return GradeResult{}, err
		}
		runCmd = []string{"/bin/bash", "/work/solution.sh"}
	case "cpp":
		src := filepath.Join(tmpDir, "solution.cpp")
		bin := filepath.Join(tmpDir, "solution")
		if err := os.WriteFile(src, []byte(req.Code), 0o600); err != nil {
			return GradeResult{}, err
		}
		comp := exec.CommandContext(ctx, "g++", "-O2", "-std=c++20", src, "-o", bin)
		if out, err := comp.CombinedOutput(); err != nil {
			return GradeResult{
				Verdict:    "CE",
				TotalTests: int32(len(req.Tests)),
				Stdout:     strings.TrimSpace(string(out)),
			}, nil
		}
		runCmd = []string{"/work/solution"}
	case "go":
		src := filepath.Join(tmpDir, "main.go")
		bin := filepath.Join(tmpDir, "solution")
		if err := os.WriteFile(src, []byte(req.Code), 0o600); err != nil {
			return GradeResult{}, err
		}
		comp := exec.CommandContext(ctx, "go", "build", "-o", bin, src)
		if out, err := comp.CombinedOutput(); err != nil {
			return GradeResult{
				Verdict:    "CE",
				TotalTests: int32(len(req.Tests)),
				Stdout:     strings.TrimSpace(string(out)),
			}, nil
		}
		runCmd = []string{"/work/solution"}
	default:
		return GradeResult{Verdict: "CE", Stdout: "unsupported language: " + req.Language}, nil
	}

	tlSec := (req.TimeLimitMs + 999) / 1000
	if tlSec <= 0 {
		tlSec = 2
	}

	var maxRuntimeMs int32
	var passed int32
	var lastOut string

	for _, tc := range req.Tests {
		args := BuildNsjailArgs(NsjailConfig{
			WorkDir:       tmpDir,
			TimeLimitS:    tlSec,
			MemoryLimitMB: req.MemoryMB,
			Command:       runCmd,
		})
		cmd := exec.CommandContext(ctx, "nsjail", args...)
		cmd.Stdin = strings.NewReader(tc.Input)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		start := time.Now()
		err := cmd.Run()
		elapsed := int32(time.Since(start).Milliseconds())
		if elapsed > maxRuntimeMs {
			maxRuntimeMs = elapsed
		}

		if err != nil {
			verdict := "RE"
			if errors.Is(ctx.Err(), context.DeadlineExceeded) || int(elapsed) >= tlSec*1000 {
				verdict = "TLE"
			}
			return GradeResult{
				Verdict:     verdict,
				RuntimeMs:   maxRuntimeMs,
				MemoryMb:    float64(req.MemoryMB) / 4.0,
				PassedTests: passed,
				TotalTests:  int32(len(req.Tests)),
				Stdout:      strings.TrimSpace(stderr.String() + "\n" + stdout.String()),
			}, nil
		}

		got := strings.TrimSpace(stdout.String())
		want := strings.TrimSpace(tc.ExpectedOutput)
		lastOut = got
		if got != want {
			return GradeResult{
				Verdict:     "WA",
				RuntimeMs:   maxRuntimeMs,
				MemoryMb:    float64(req.MemoryMB) / 4.0,
				PassedTests: passed,
				TotalTests:  int32(len(req.Tests)),
				Stdout:      fmt.Sprintf("Got:\n%s\n\nExpected:\n%s", got, want),
			}, nil
		}
		passed++
	}

	return GradeResult{
		Verdict:     "AC",
		RuntimeMs:   maxRuntimeMs,
		MemoryMb:    float64(req.MemoryMB) / 4.0,
		PassedTests: passed,
		TotalTests:  int32(len(req.Tests)),
		Stdout:      lastOut,
	}, nil
}
