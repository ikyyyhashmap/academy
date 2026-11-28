package runner

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type TopologyNode struct {
	ID     string `yaml:"id" json:"id"`
	Label  string `yaml:"label" json:"label"`
	Kind   string `yaml:"kind" json:"kind"`
	Image  string `yaml:"image" json:"image"`
	MgmtIP string `yaml:"mgmt_ip" json:"mgmtIp"`
}

type TopologyLink struct {
	ID     string `yaml:"id" json:"id"`
	A      string `yaml:"a" json:"a"`
	B      string `yaml:"b" json:"b"`
	Subnet string `yaml:"subnet" json:"subnet"`
}

type TopologySpec struct {
	Nodes []TopologyNode `yaml:"nodes" json:"nodes"`
	Links []TopologyLink `yaml:"links" json:"links"`
}

func ValidateTopology(spec TopologySpec) error {
	if len(spec.Nodes) == 0 {
		return fmt.Errorf("topology must define at least one node")
	}
	seen := make(map[string]bool, len(spec.Nodes))
	for _, n := range spec.Nodes {
		if n.ID == "" || n.Image == "" {
			return fmt.Errorf("topology node missing id or image")
		}
		seen[n.ID] = true
	}
	for _, l := range spec.Links {
		aNode, _, okA := strings.Cut(l.A, ":")
		bNode, _, okB := strings.Cut(l.B, ":")
		if !okA || !okB || !seen[aNode] || !seen[bNode] {
			return fmt.Errorf("invalid link %q (%s <-> %s)", l.ID, l.A, l.B)
		}
	}
	return nil
}

// RunHostGrader executes grade.sh strictly host-side on runnerd (never inside student containers).
func RunHostGrader(ctx context.Context, scriptPath, labPrefix string) (bool, string, error) {
	if scriptPath == "" {
		return false, "", fmt.Errorf("grader script path is required")
	}
	cmd := exec.CommandContext(ctx, "/bin/bash", scriptPath, labPrefix)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, strings.TrimSpace(string(out)), nil
	}
	return true, strings.TrimSpace(string(out)), nil
}

// CaptureLinkPCAP captures up to count packets on a host-side veth interface.
func CaptureLinkPCAP(ctx context.Context, iface string, count int) ([]byte, error) {
	if count <= 0 || count > 500 {
		count = 100
	}
	cmd := exec.CommandContext(ctx, "tcpdump", "-i", iface, "-c", fmt.Sprintf("%d", count), "-w", "-")
	return cmd.Output()
}
