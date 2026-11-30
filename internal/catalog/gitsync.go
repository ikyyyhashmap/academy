package catalog

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// PullGitRepo clones gitURL into dir if dir/.git does not exist, or fetches and resets
// to FETCH_HEAD otherwise. Returns the resolved short commit SHA.
func PullGitRepo(ctx context.Context, gitURL, dir string) (string, error) {
	if gitURL == "" || dir == "" {
		return "", fmt.Errorf("gitURL and dir are required")
	}
	gitDir := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return "", err
		}
		cmd := exec.CommandContext(ctx, "git", "clone", "--depth=1", gitURL, dir)
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git clone: %w (%s)", err, strings.TrimSpace(string(out)))
		}
	} else {
		fetch := exec.CommandContext(ctx, "git", "-C", dir, "fetch", "--depth=1", "origin")
		if out, err := fetch.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git fetch: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		reset := exec.CommandContext(ctx, "git", "-C", dir, "reset", "--hard", "FETCH_HEAD")
		if out, err := reset.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git reset: %w (%s)", err, strings.TrimSpace(string(out)))
		}
	}

	rev := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--short", "HEAD")
	out, err := rev.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// ResolveContentRoot returns dir/testdata/content when dir is a monorepo root,
// or dir itself when dir already contains roadmaps/.
func ResolveContentRoot(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "roadmaps")); err == nil {
		return dir
	}
	nested := filepath.Join(dir, "testdata", "content")
	if _, err := os.Stat(filepath.Join(nested, "roadmaps")); err == nil {
		return nested
	}
	return dir
}
