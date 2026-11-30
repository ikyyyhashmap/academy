package runner

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

type LabInstance struct {
	ID          string    `json:"id"`
	ContainerID string    `json:"containerId"`
	UnitSlug    string    `json:"unitSlug"`
	UserID      string    `json:"userId"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

// LabManager manages rootless Podman lab containers and their TTLs.
type LabManager struct {
	mu        sync.Mutex
	instances map[string]LabInstance
}

func NewLabManager() *LabManager {
	return &LabManager{
		instances: make(map[string]LabInstance),
	}
}

// StartLab launches a hardened, network-isolated Podman container and writes
// the dynamic HMAC flag to /root/flag.txt (0400) instead of environment variables.
func (m *LabManager) StartLab(ctx context.Context, id, userID, unitSlug, image, flag string, ttl time.Duration) (LabInstance, error) {
	if _, err := exec.LookPath("podman"); err != nil {
		return LabInstance{}, fmt.Errorf("podman not found: %w", err)
	}
	if ttl <= 0 {
		ttl = 45 * time.Minute
	}
	name := "acad-lab-" + id
	args := []string{
		"run", "-d", "--rm",
		"--name", name,
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--pids-limit=128",
		"--memory=256m",
		"--network=none",
		image,
		"sleep", fmt.Sprintf("%d", int(ttl.Seconds())),
	}
	out, err := exec.CommandContext(ctx, "podman", args...).CombinedOutput()
	if err != nil {
		return LabInstance{}, fmt.Errorf("podman run: %w (%s)", err, string(out))
	}
	if flag != "" {
		cmd := exec.CommandContext(ctx, "podman", "exec", "-i", name, "sh", "-c", "cat > /root/flag.txt && chmod 0400 /root/flag.txt")
		cmd.Stdin = strings.NewReader(flag + "\n")
		_ = cmd.Run()
	}

	inst := LabInstance{
		ID:          id,
		ContainerID: name,
		UnitSlug:    unitSlug,
		UserID:      userID,
		ExpiresAt:   time.Now().Add(ttl),
	}
	m.mu.Lock()
	m.instances[id] = inst
	m.mu.Unlock()
	return inst, nil
}

func (m *LabManager) StopLab(ctx context.Context, id string) error {
	m.mu.Lock()
	inst, ok := m.instances[id]
	if ok {
		delete(m.instances, id)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	return exec.CommandContext(ctx, "podman", "rm", "-f", inst.ContainerID).Run()
}

// AttachPTY upgrades the HTTP request to a WebSocket and bridges a Podman exec PTY.
func (m *LabManager) AttachPTY(w http.ResponseWriter, r *http.Request, containerID string) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "closed")

	cmd := exec.CommandContext(r.Context(), "podman", "exec", "-it", containerID, "/bin/sh")
	ptmx, err := pty.Start(cmd)
	if err != nil {
		_ = conn.Close(websocket.StatusInternalError, err.Error())
		return
	}
	defer ptmx.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				if werr := conn.Write(ctx, websocket.MessageBinary, buf[:n]); werr != nil {
					cancel()
					return
				}
			}
			if err != nil {
				cancel()
				return
			}
		}
	}()

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			break
		}
		if _, err := io.Writer(ptmx).Write(data); err != nil {
			break
		}
	}
}
