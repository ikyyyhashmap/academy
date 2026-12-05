package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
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

type TopologyInstance struct {
	ID         string            `json:"id"`
	Containers map[string]string `json:"containers"`
	ExpiresAt  time.Time         `json:"expiresAt"`
}

// TopologyManager manages Tier 3 multi-container Podman topologies wired with veth pairs.
type TopologyManager struct {
	mu        sync.Mutex
	instances map[string]TopologyInstance
}

func NewTopologyManager() *TopologyManager {
	return &TopologyManager{
		instances: make(map[string]TopologyInstance),
	}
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

// VethPairNames returns deterministic <=15-char Linux interface names for a link.
func VethPairNames(topoID, linkID string) (string, string) {
	sum := sha256.Sum256([]byte(topoID + ":" + linkID))
	tag := hex.EncodeToString(sum[:5]) // 10 hex chars
	return "va" + tag, "vb" + tag      // 12 chars <= IFNAMSIZ (15)
}

func (m *TopologyManager) StartTopology(ctx context.Context, id string, spec TopologySpec, ttl time.Duration) (TopologyInstance, error) {
	if err := ValidateTopology(spec); err != nil {
		return TopologyInstance{}, err
	}
	if ttl <= 0 {
		ttl = 60 * time.Minute
	}

	containers := make(map[string]string, len(spec.Nodes))
	pids := make(map[string]string, len(spec.Nodes))
	cleanup := func() {
		for _, cname := range containers {
			_ = exec.CommandContext(context.Background(), "podman", "rm", "-f", cname).Run()
		}
	}

	for _, n := range spec.Nodes {
		cname := fmt.Sprintf("acad-net-%s-%s", id, n.ID)
		args := []string{
			"run", "-d", "--rm",
			"--name", cname,
			"--network=none",
			"--pids-limit=256",
			"--memory=256m",
			"--cap-add=NET_ADMIN,NET_RAW",
			n.Image,
			"sleep", fmt.Sprintf("%d", int(ttl.Seconds())),
		}
		if out, err := exec.CommandContext(ctx, "podman", args...).CombinedOutput(); err != nil {
			cleanup()
			return TopologyInstance{}, fmt.Errorf("start node %s: %w (%s)", n.ID, err, strings.TrimSpace(string(out)))
		}
		containers[n.ID] = cname

		pidOut, err := exec.CommandContext(ctx, "podman", "inspect", "-f", "{{.State.Pid}}", cname).CombinedOutput()
		if err != nil {
			cleanup()
			return TopologyInstance{}, fmt.Errorf("inspect pid %s: %w (%s)", n.ID, err, strings.TrimSpace(string(pidOut)))
		}
		pid := strings.TrimSpace(string(pidOut))
		if pid == "" || pid == "0" {
			cleanup()
			return TopologyInstance{}, fmt.Errorf("invalid pid %q for node %s", pid, n.ID)
		}
		pids[n.ID] = pid
		_ = exec.CommandContext(ctx, "nsenter", "-t", pid, "-n", "ip", "link", "set", "lo", "up").Run()
	}

	for idx, l := range spec.Links {
		aNode, aIf, _ := strings.Cut(l.A, ":")
		bNode, bIf, _ := strings.Cut(l.B, ":")
		linkKey := l.ID
		if linkKey == "" {
			linkKey = fmt.Sprintf("l%d", idx)
		}
		vA, vB := VethPairNames(id, linkKey)
		if out, err := exec.CommandContext(ctx, "ip", "link", "add", vA, "type", "veth", "peer", "name", vB).CombinedOutput(); err != nil {
			cleanup()
			return TopologyInstance{}, fmt.Errorf("ip link add %s: %w (%s)", linkKey, err, strings.TrimSpace(string(out)))
		}
		for _, side := range []struct {
			veth  string
			pid   string
			ifce  string
			label string
		}{
			{vA, pids[aNode], aIf, l.A},
			{vB, pids[bNode], bIf, l.B},
		} {
			if out, err := exec.CommandContext(ctx, "ip", "link", "set", side.veth, "netns", side.pid).CombinedOutput(); err != nil {
				cleanup()
				return TopologyInstance{}, fmt.Errorf("move %s to netns %s: %w (%s)", side.veth, side.label, err, strings.TrimSpace(string(out)))
			}
			if out, err := exec.CommandContext(ctx, "nsenter", "-t", side.pid, "-n", "ip", "link", "set", side.veth, "name", side.ifce).CombinedOutput(); err != nil {
				cleanup()
				return TopologyInstance{}, fmt.Errorf("rename %s -> %s: %w (%s)", side.veth, side.ifce, err, strings.TrimSpace(string(out)))
			}
			if out, err := exec.CommandContext(ctx, "nsenter", "-t", side.pid, "-n", "ip", "link", "set", side.ifce, "up").CombinedOutput(); err != nil {
				cleanup()
				return TopologyInstance{}, fmt.Errorf("link up %s: %w (%s)", side.ifce, err, strings.TrimSpace(string(out)))
			}
		}
	}

	inst := TopologyInstance{
		ID:         id,
		Containers: containers,
		ExpiresAt:  time.Now().Add(ttl),
	}
	m.mu.Lock()
	m.instances[id] = inst
	m.mu.Unlock()
	return inst, nil
}

func (m *TopologyManager) StopTopology(ctx context.Context, id string) error {
	m.mu.Lock()
	inst, ok := m.instances[id]
	if ok {
		delete(m.instances, id)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	for _, cname := range inst.Containers {
		_ = exec.CommandContext(ctx, "podman", "rm", "-f", cname).Run()
	}
	return nil
}

func (m *TopologyManager) AttachNodePTY(w http.ResponseWriter, r *http.Request, id, nodeID string) {
	lm := NewLabManager()
	lm.AttachPTY(w, r, fmt.Sprintf("acad-net-%s-%s", id, nodeID))
}

// gradeScriptRe constrains the lab prefix passed as $1 to grade.sh. It must
// match runnerd's own container naming (acad-net-<topologyID>-<nodeID>) so the
// argument can never smuggle shell metacharacters into a grader.
var gradeLabPrefixRe = regexp.MustCompile(`^acad-net-[a-z0-9][a-z0-9-]{0,63}$`)

// ValidateGradeArgs enforces that a grader is invoked with EITHER an inline
// script body or a host script path, never both or neither, and that the lab
// prefix is well-formed. The inline body comes from the control plane (the
// synced, instructor-authored content repo) — never from a student — so the
// trust boundary is identical to a path-based script.
func ValidateGradeArgs(script, scriptPath, labPrefix string) error {
	if (script == "") == (scriptPath == "") {
		return fmt.Errorf("exactly one of script or scriptPath is required")
	}
	if !gradeLabPrefixRe.MatchString(labPrefix) {
		return fmt.Errorf("invalid labPrefix")
	}
	if script != "" && strings.TrimSpace(script) == "" {
		return fmt.Errorf("grader script is empty")
	}
	return nil
}

// RunHostGrader executes grade.sh strictly host-side on runnerd (never inside
// student containers). Exactly one of script (inline body) or scriptPath
// (pre-staged file on the runner host) must be provided; the script receives
// the lab prefix as $1.
func RunHostGrader(ctx context.Context, script, scriptPath, labPrefix string) (bool, string, error) {
	if err := ValidateGradeArgs(script, scriptPath, labPrefix); err != nil {
		return false, "", err
	}
	if script != "" {
		f, err := os.CreateTemp("", "acad-grade-*.sh")
		if err != nil {
			return false, "", fmt.Errorf("create grader temp file: %w", err)
		}
		tmpPath := f.Name()
		defer os.Remove(tmpPath)
		if err := f.Chmod(0o500); err != nil {
			f.Close()
			return false, "", fmt.Errorf("chmod grader temp file: %w", err)
		}
		if _, err := f.WriteString(script); err != nil {
			f.Close()
			return false, "", fmt.Errorf("write grader temp file: %w", err)
		}
		if err := f.Close(); err != nil {
			return false, "", fmt.Errorf("close grader temp file: %w", err)
		}
		scriptPath = tmpPath
	}
	cmd := exec.CommandContext(ctx, "/bin/bash", scriptPath, labPrefix)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, strings.TrimSpace(string(out)), nil
	}
	return true, strings.TrimSpace(string(out)), nil
}

// CaptureLinkPCAP captures up to count packets on a container netns interface or host interface.
func CaptureLinkPCAP(ctx context.Context, container, iface string, count int) ([]byte, error) {
	if count <= 0 || count > 500 {
		count = 100
	}
	if container != "" {
		pidOut, err := exec.CommandContext(ctx, "podman", "inspect", "-f", "{{.State.Pid}}", container).CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("inspect container %s: %w (%s)", container, err, strings.TrimSpace(string(pidOut)))
		}
		pid := strings.TrimSpace(string(pidOut))
		return exec.CommandContext(ctx, "nsenter", "-t", pid, "-n", "tcpdump", "-i", iface, "-c", fmt.Sprintf("%d", count), "-w", "-").Output()
	}
	return exec.CommandContext(ctx, "tcpdump", "-i", iface, "-c", fmt.Sprintf("%d", count), "-w", "-").Output()
}
