package runner

import (
	"context"
	"strings"
	"testing"
)

func TestBuildNsjailArgs(t *testing.T) {
	args := BuildNsjailArgs(NsjailConfig{
		WorkDir:       "/tmp/work",
		TimeLimitS:    3,
		MemoryLimitMB: 256,
		Command:       []string{"/usr/bin/python3", "/work/solution.py"},
	})
	joined := strings.Join(args, " ")
	for _, want := range []string{"--time_limit 3", "--rlimit_as 256", "--disable_proc", "--bindmount_ro /tmp/work:/work"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in nsjail args: %s", want, joined)
		}
	}
}

func TestValidateTopology(t *testing.T) {
	valid := TopologySpec{
		Nodes: []TopologyNode{
			{ID: "r1", Image: "frr:10"},
			{ID: "r2", Image: "frr:10"},
		},
		Links: []TopologyLink{
			{ID: "l1", A: "r1:eth1", B: "r2:eth1"},
		},
	}
	if err := ValidateTopology(valid); err != nil {
		t.Fatalf("expected valid topology, got %v", err)
	}

	invalid := TopologySpec{
		Nodes: []TopologyNode{{ID: "r1", Image: "frr:10"}},
		Links: []TopologyLink{{ID: "l1", A: "r1:eth1", B: "missing:eth1"}},
	}
	if err := ValidateTopology(invalid); err == nil {
		t.Fatal("expected error for link referencing missing node")
	}
}

func TestGradeCodeEmptyTestsFailsClosed(t *testing.T) {
	res, err := GradeCode(context.Background(), GradeRequest{
		Language: "python",
		Code:     "print(1)",
		Tests:    nil,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Verdict == "AC" {
		t.Fatalf("expected non-AC verdict when no tests are configured, got %+v", res)
	}
}

func TestVethPairNames(t *testing.T) {
	a, b := VethPairNames("topo-1234", "link-1")
	if a == b {
		t.Fatalf("expected distinct veth names, got %q", a)
	}
	if len(a) > 15 || len(b) > 15 {
		t.Fatalf("veth names exceed IFNAMSIZ (15): %q (%d), %q (%d)", a, len(a), b, len(b))
	}
}

func TestValidateGradeArgs(t *testing.T) {
	cases := []struct {
		name       string
		script     string
		scriptPath string
		labPrefix  string
		wantErr    bool
	}{
		{"inline script", "echo OK", "", "acad-net-lab-1", false},
		{"host script path", "", "/srv/grade.sh", "acad-net-lab-1", false},
		{"both", "echo OK", "/srv/grade.sh", "acad-net-lab-1", true},
		{"neither", "", "", "acad-net-lab-1", true},
		{"bad prefix", "echo OK", "", "acad-net-lab-1;id", true},
		{"wrong prefix", "echo OK", "", "acad-lab-1", true},
		{"empty prefix", "echo OK", "", "", true},
		{"blank script", "   \n", "", "acad-net-lab-1", true},
	}
	for _, tc := range cases {
		err := ValidateGradeArgs(tc.script, tc.scriptPath, tc.labPrefix)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: ValidateGradeArgs() = %v, want err=%v", tc.name, err, tc.wantErr)
		}
	}
}
