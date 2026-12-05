package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"academy/internal/runner"
	"gopkg.in/yaml.v3"
)

// defaultLabImage is the pinned fallback for CTF labs that do not declare an
// `image:` in unit.yaml.
const defaultLabImage = "docker.io/library/alpine:latest"

// Lab images are restricted to two trusted registries with an explicit tag.
// The ref must match exactly (no trimming), is lowercase only, has no
// whitespace or shell metacharacters, no digests, no
// nested paths: anything else is rejected before it reaches runnerd.
var (
	labImageRe       = regexp.MustCompile(`^(?:docker\.io/library/[a-z0-9._-]+|ghcr\.io/[a-z0-9._-]+/[a-z0-9._-]+):[a-z0-9._-]{1,128}$`)
	topologyImageRe  = regexp.MustCompile(`^forgejo\.lan/academy/[a-z0-9._-]{1,128}:[a-z0-9._-]{1,128}$`)
	topologyNodeIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
)

func isValidLabImage(ref string) bool {
	return labImageRe.MatchString(ref)
}

func isValidTopologyImage(ref string) bool {
	return topologyImageRe.MatchString(ref)
}

// Local DTOs mirroring the runnerd HTTP contract. They deliberately do not
// import runner's manager types so the control plane stays decoupled from the
// worker implementation; the JSON field names are the contract.
type networkStartRequest struct {
	ID         string              `json:"id"`
	Spec       runner.TopologySpec `json:"spec"`
	TTLMinutes int                 `json:"ttlMinutes"`
}

type labStartResponse struct {
	ID         string                `json:"id"`
	Status     string                `json:"status"`
	TargetIp   string                `json:"targetIp"`
	TTLSeconds int                   `json:"ttlSeconds"`
	Mode       string                `json:"mode"`
	Nodes      []runner.TopologyNode `json:"nodes"`
}

type networkGradeRequest struct {
	Script     string `json:"script,omitempty"`
	ScriptPath string `json:"scriptPath,omitempty"`
	LabPrefix  string `json:"labPrefix"`
}

type topologyObjective struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Weight      int    `json:"weight"`
	Passed      bool   `json:"passed"`
}

type labGradeResponse struct {
	Passed     bool                `json:"passed"`
	Output     string              `json:"output"`
	Objectives []topologyObjective `json:"objectives"`
	Points     int32               `json:"points"`
}

// topologyDoc is the full topology.yaml shape (superset of runner.TopologySpec,
// which only carries nodes/links).
type topologyDoc struct {
	Nodes      []runner.TopologyNode `yaml:"nodes" json:"nodes"`
	Links      []runner.TopologyLink `yaml:"links" json:"links"`
	Objectives []topologyObjective   `yaml:"objectives" json:"objectives"`
}

// parseTopologyYAML decodes a unit's topology.yaml into the runnerd
// `/network/start` spec shape. Node ids are constrained because runnerd embeds
// them in container names and PTY URLs; image allowlisting is done by the caller.
func parseTopologyYAML(raw string) (runner.TopologySpec, error) {
	var doc topologyDoc
	dec := yaml.NewDecoder(strings.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return runner.TopologySpec{}, fmt.Errorf("parse topology.yaml: %w", err)
	}
	if len(doc.Nodes) == 0 {
		return runner.TopologySpec{}, fmt.Errorf("topology must define at least one node")
	}
	seen := map[string]bool{}
	for _, n := range doc.Nodes {
		if !topologyNodeIDRe.MatchString(n.ID) {
			return runner.TopologySpec{}, fmt.Errorf("invalid node id %q", n.ID)
		}
		if seen[n.ID] {
			return runner.TopologySpec{}, fmt.Errorf("duplicate node id %q", n.ID)
		}
		seen[n.ID] = true
	}
	if doc.Links == nil {
		doc.Links = []runner.TopologyLink{}
	}
	spec := runner.TopologySpec{Nodes: doc.Nodes, Links: doc.Links}
	if err := runner.ValidateTopology(spec); err != nil {
		return runner.TopologySpec{}, err
	}
	return spec, nil
}

func topologyObjectives(topologyYAML string) []topologyObjective {
	var doc topologyDoc
	if err := yaml.Unmarshal([]byte(topologyYAML), &doc); err != nil {
		return []topologyObjective{}
	}
	if doc.Objectives == nil {
		return []topologyObjective{}
	}
	return doc.Objectives
}

// labSessionState is persisted in lab_sessions.state_json.
type labSessionState struct {
	Kind    string   `json:"kind"`
	NodeIds []string `json:"nodeIds"`
}

func isNetworkSession(stateJSON []byte) bool {
	var st labSessionState
	return json.Unmarshal(stateJSON, &st) == nil && st.Kind == "network"
}

func sessionHasNode(stateJSON []byte, nodeID string) bool {
	var st labSessionState
	if json.Unmarshal(stateJSON, &st) != nil {
		return false
	}
	for _, id := range st.NodeIds {
		if id == nodeID {
			return true
		}
	}
	return false
}

func networkSessionState(spec runner.TopologySpec) []byte {
	ids := make([]string, 0, len(spec.Nodes))
	for _, n := range spec.Nodes {
		ids = append(ids, n.ID)
	}
	out, _ := json.Marshal(labSessionState{Kind: "network", NodeIds: ids})
	return out
}

// postRunner signs a JSON request to runnerd with the shared bearer token and
// returns the response only for 2xx statuses.
func (s *Server) postRunner(r *http.Request, path string, payload []byte, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, strings.TrimRight(s.cfg.RunnerURL, "/")+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.RunnerAuthToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("runnerd unreachable: %w", err)
	}
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		return nil, fmt.Errorf("%s", strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

// nodeWSPath builds the runnerd per-node PTY path for a lab session.
func nodeWSPath(labID, nodeID string) string {
	return "/network/" + url.PathEscape(labID) + "/" + url.PathEscape(nodeID) + "/ws"
}

func ctfSessionState(image string) []byte {
	out, _ := json.Marshal(struct {
		Kind  string `json:"kind"`
		Image string `json:"image"`
	}{Kind: "ctf", Image: image})
	return out
}
