package catalog

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFixtureDirectory(t *testing.T) {
	b, err := LoadDirectory(filepath.Join("..", "..", "testdata", "content"))
	if err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}
	if len(b.Roadmaps) != 3 || len(b.Units) != 9 || len(b.Exams) != 2 || len(b.BlogPosts) != 4 {
		t.Fatalf("unexpected fixture counts: roadmaps=%d units=%d exams=%d blog=%d",
			len(b.Roadmaps), len(b.Units), len(b.Exams), len(b.BlogPosts))
	}
	var foundDijkstra bool
	for _, u := range b.Units {
		if u.Slug == "dijkstra-routing-table" {
			foundDijkstra = true
			if u.Templates["python"] == "" {
				t.Fatal("expected python template to be loaded for dijkstra-routing-table")
			}
			if len(u.Tests) != 1 || u.Tests[0].Name != "sample1" {
				t.Fatalf("expected 1 sample1 test for dijkstra-routing-table, got %+v", u.Tests)
			}
		}
	}
	if !foundDijkstra {
		t.Fatal("dijkstra-routing-table not found in fixture bundle")
	}
}

func TestValidateDAGRejectsCycle(t *testing.T) {
	cyclic := RoadmapSpec{
		Slug:  "cyclic",
		Title: "Cyclic",
		Nodes: []RoadmapNode{
			{ID: "a", Title: "A", PrereqIDs: []string{"b"}},
			{ID: "b", Title: "B", PrereqIDs: []string{"a"}},
		},
	}
	if err := ValidateDAG(cyclic); err == nil {
		t.Fatal("expected cycle detection error")
	}
}

func TestVerifyForgejoSignature(t *testing.T) {
	secret := "forgejo-test-secret"
	body := []byte(`{"after":"9f3a1c8d"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !VerifyForgejoSignature(secret, body, sig) {
		t.Fatal("expected valid signature to verify")
	}
	if VerifyForgejoSignature(secret, body, "sha256=deadbeef") {
		t.Fatal("expected invalid signature to fail")
	}
}

func TestLoadBlogRejectsInvalidKind(t *testing.T) {
	dir := t.TempDir()
	blogDir := filepath.Join(dir, "blog")
	if err := os.MkdirAll(blogDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nslug: bad\ntitle: Bad\nkind: video\n---\nBody\n"
	if err := os.WriteFile(filepath.Join(blogDir, "bad.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDirectory(dir); err == nil {
		t.Fatal("expected invalid blog kind to fail")
	}
}
