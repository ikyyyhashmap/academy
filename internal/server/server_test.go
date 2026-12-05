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
	"academy/internal/runner"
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

func TestIsValidLabImage(t *testing.T) {
	cases := []struct {
		ref  string
		want bool
	}{
		{"docker.io/library/alpine:latest", true},
		{"docker.io/library/academy-ctf.web_x:1.0", true},
		{"ghcr.io/academy/owasp-juice-shop:2.1", true},
		{"docker.io/library/alpine", false},                 // missing tag
		{"docker.io/library/Alpine:latest", false},          // uppercase
		{"docker.io/library/alpine:latest;rm -rf /", false}, // shell metachar
		{"docker.io/library/alpine:$(id)", false},           // substitution
		{"docker.io/library/alpine:latest\n", false},        // trailing newline before trim check
		{"docker.io/library/a/b:tag", false},                // nested path
		{"ghcr.io/academy/x@sha256:abc", false},             // digest form
		{"forgejo.lan/academy/frr-lab:10.1", false},         // topology-only registry
		{"", false},
	}
	for _, tc := range cases {
		if got := isValidLabImage(tc.ref); got != tc.want {
			t.Errorf("isValidLabImage(%q) = %v, want %v", tc.ref, got, tc.want)
		}
	}
}

func TestIsValidTopologyImage(t *testing.T) {
	cases := []struct {
		ref  string
		want bool
	}{
		{"forgejo.lan/academy/frr-lab:10.1", true},
		{"forgejo.lan/academy/debian_base-x:1", true},
		{"docker.io/library/alpine:latest", false}, // CTF registry is not a topology registry
		{"ghcr.io/academy/frr:1", false},
		{"forgejo.lan/academy/frr-lab", false},   // missing tag
		{"forgejo.lan/academy/FRR-LAB:1", false}, // uppercase
		{"forgejo.lan/academy/a b:1", false},     // space
		{"forgejo.lan/academy/frr:1;id", false},  // metachar
		{"forgejo.lan/academy/a/b:1", false},     // nested path
		{"forgejo.lan/other/frr-lab:1", false},   // outside the academy namespace
		{"forgejo.lan.evil/academy/frr-lab:1", false},
		{"forgejo.lan/academy/frr-lab:1\n", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isValidTopologyImage(tc.ref); got != tc.want {
			t.Errorf("isValidTopologyImage(%q) = %v, want %v", tc.ref, got, tc.want)
		}
	}
}

func TestParseTopologyYAML(t *testing.T) {
	valid := `
nodes:
  - id: r1
    label: R1-Edge
    kind: router
    image: forgejo.lan/academy/frr-lab:10.1
    mgmt_ip: 10.20.0.11/24
  - id: r2
    label: R2-Core
    kind: router
    image: forgejo.lan/academy/frr-lab:10.1
    mgmt_ip: 10.20.0.12/24
links:
  - id: l1
    a: r1:eth1
    b: r2:eth1
    subnet: 172.30.12.0/30
objectives:
  - id: obj-ospf-full
    description: R1-Edge and R2-Core reach OSPF FULL state on Area 0
    weight: 50
`
	spec, err := parseTopologyYAML(valid)
	if err != nil {
		t.Fatalf("valid topology rejected: %v", err)
	}
	if len(spec.Nodes) != 2 || spec.Nodes[0].ID != "r1" || spec.Nodes[1].Label != "R2-Core" {
		t.Fatalf("unexpected nodes: %+v", spec.Nodes)
	}
	if len(spec.Links) != 1 || spec.Links[0].A != "r1:eth1" {
		t.Fatalf("unexpected links: %+v", spec.Links)
	}
	objs := topologyObjectives(valid)
	if len(objs) != 1 || objs[0].ID != "obj-ospf-full" || objs[0].Weight != 50 {
		t.Fatalf("unexpected objectives: %+v", objs)
	}

	for name, raw := range map[string]string{
		"no nodes":        "nodes: []",
		"bad node id":     "nodes:\n  - id: ../x\n    image: forgejo.lan/academy/frr-lab:1\n",
		"dupe node id":    "nodes:\n  - {id: r1, image: a:1}\n  - {id: r1, image: a:1}\n",
		"dangling link":   "nodes:\n  - {id: r1, image: a:1}\nlinks:\n  - {id: l1, a: r1:eth1, b: ghost:eth1}\n",
		"not yaml":        ":::not yaml[",
		"unknown field":   "nodes:\n  - {id: r1, image: a:1, privileged: true}\n",
		"missing img":     "nodes:\n  - {id: r1}\n",
		"uppercase id":    "nodes:\n  - {id: R1, image: a:1}\n",
		"metachar in id":  "nodes:\n  - {id: 'r1;id', image: a:1}\n",
		"leading dash id": "nodes:\n  - {id: '-r1', image: a:1}\n",
	} {
		if _, err := parseTopologyYAML(raw); err == nil {
			t.Errorf("expected %s topology to be rejected", name)
		}
	}
}

func TestLabSessionStateHelpers(t *testing.T) {
	netState := networkSessionState(runner.TopologySpec{Nodes: []runner.TopologyNode{{ID: "r1"}, {ID: "r2"}}})
	if !isNetworkSession(netState) {
		t.Fatal("network state not detected")
	}
	if !sessionHasNode(netState, "r2") || sessionHasNode(netState, "r3") {
		t.Fatal("node membership check wrong")
	}
	ctfState := ctfSessionState("docker.io/library/alpine:latest")
	if isNetworkSession(ctfState) {
		t.Fatal("ctf state misdetected as network")
	}
	if sessionHasNode(ctfState, "r1") || sessionHasNode([]byte("not json"), "r1") {
		t.Fatal("ctf/corrupt state must not grant node access")
	}
}

func TestSanitizeUnitSpecJSONDropsGraderScript(t *testing.T) {
	spec := `{"slug":"ospf","graderScript":"echo OK","topologyYaml":"nodes: []"}`
	raw, err := json.Marshal(toUnitDTO(db.Unit{Slug: "ospf", Mode: "network", SpecJson: []byte(spec)}))
	if err != nil {
		t.Fatalf("marshal dto: %v", err)
	}
	if strings.Contains(string(raw), "graderScript") {
		t.Fatalf("grader script leaked to public DTO: %s", string(raw))
	}
}
