package catalog

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFixtureDirectory(t *testing.T) {
	b, err := LoadDirectory(filepath.Join("..", "..", "testdata", "content"))
	if err != nil {
		t.Fatalf("LoadDirectory failed: %v", err)
	}
	if len(b.Roadmaps) != 4 || len(b.Units) != 433 || len(b.Exams) != 7 || len(b.BlogPosts) != 14 {
		t.Fatalf("unexpected fixture counts: roadmaps=%d units=%d exams=%d blog=%d",
			len(b.Roadmaps), len(b.Units), len(b.Exams), len(b.BlogPosts))
	}
	for _, rm := range b.Roadmaps {
		for _, n := range rm.Nodes {
			if strings.TrimSpace(n.Phase) == "" {
				t.Fatalf("roadmap %s node %s missing phase", rm.Slug, n.ID)
			}
			if len(n.BestPractices) == 0 {
				t.Fatalf("roadmap %s node %s missing best_practices", rm.Slug, n.ID)
			}
		}
	}
	wantUnits := map[string]struct {
		tests  int
		hidden int
	}{
		"dijkstra-routing-table":    {tests: 4, hidden: 3},
		"cidr-longest-prefix-match": {tests: 3, hidden: 2},
		"bgp-best-path-selection":   {tests: 4, hidden: 3},
		"mpls-label-stack-trace":    {tests: 4, hidden: 3},
		"subnet-vlsm-planner":       {tests: 4, hidden: 3},
		"log-anomaly-detector":      {tests: 4, hidden: 3},
		"slo-error-budget-burn":     {tests: 4, hidden: 3},
		"lru-cache-engine":          {tests: 4, hidden: 3},
		"dag-topological-scheduler":    {tests: 4, hidden: 3},
		"rate-limiter-token-bucket":    {tests: 4, hidden: 3},
		"firewall-acl-evaluator":       {tests: 4, hidden: 3},
		"consistent-hashing-ring":      {tests: 4, hidden: 3},
		"x509-chain-expiry-checker":    {tests: 4, hidden: 3},
	}
	seenUnits := make(map[string]bool, len(wantUnits))
	for _, u := range b.Units {
		want, ok := wantUnits[u.Slug]
		if !ok {
			continue
		}
		seenUnits[u.Slug] = true
		if len(u.Tests) != want.tests || u.HiddenTests != want.hidden {
			t.Fatalf("unit %s: tests=%d hidden=%d, want tests=%d hidden=%d",
				u.Slug, len(u.Tests), u.HiddenTests, want.tests, want.hidden)
		}
		if u.Templates["python"] == "" {
			t.Fatalf("unit %s: missing python starter template", u.Slug)
		}
	}
	for slug := range wantUnits {
		if !seenUnits[slug] {
			t.Fatalf("unit %s not found in fixture bundle", slug)
		}
	}

	var foundDijkstra bool
	for _, u := range b.Units {
		if u.Slug == "dijkstra-routing-table" {
			foundDijkstra = true
			if u.Templates["python"] == "" {
				t.Fatal("expected python template to be loaded for dijkstra-routing-table")
			}
			if len(u.Tests) != 4 {
				t.Fatalf("expected 4 tests for dijkstra-routing-table, got %+v", u.Tests)
			}
		}
	}
	if !foundDijkstra {
		t.Fatal("dijkstra-routing-table not found in fixture bundle")
	}
}

func TestRoadmapNodeJSONContract(t *testing.T) {
	node := RoadmapNode{
		ID:            "a",
		Title:         "A",
		Summary:       "summary",
		PrereqIDs:     []string{"b"},
		UnitSlugs:     []string{"u"},
		BestPractices: []string{"practice"},
	}
	raw, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal node: %v", err)
	}
	for _, want := range []string{`"prereq_ids":["b"]`, `"unit_slugs":["u"]`, `"best_practices":["practice"]`, `"summary":"summary"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("expected %s in %s", want, string(raw))
		}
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
