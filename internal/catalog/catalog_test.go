package catalog

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
)

func TestLoadFixtureDirectory(t *testing.T) {
	b, err := LoadDirectory(filepath.Join("..", "..", "testdata", "content"))
	if err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}
	if len(b.Roadmaps) != 1 || len(b.Units) != 3 || len(b.Exams) != 1 || len(b.BlogPosts) != 1 {
		t.Fatalf("unexpected fixture counts: roadmaps=%d units=%d exams=%d blog=%d",
			len(b.Roadmaps), len(b.Units), len(b.Exams), len(b.BlogPosts))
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
