# AGENTS.md — Unified CS, Networking & Cybersecurity Academy

## 1. Project Purpose
A utilitarian, high-speed learning, classroom, and lab workbench combining six complementary domains into one unified platform:
- **roadmap.sh:** Interactive prerequisite DAG skill trees, node state tracking (`Locked`, `Available`, `In Progress`, `Done`, `Skipped`), slide-over node drawers with curated resources, and auto-completion tied to verified units.
- **HTB Academy:** Modular courses (`Module` → `Section`), inline checkpoints, ephemeral on-demand target instances, skill assessments, and multi-task scenario exams.
- **CyLab / picoCTF:** Classroom cohorts (invite codes, rosters, assignments, gradebook), always-open practice catalog (`picoGym`), dynamic per-user HMAC flags, and browser-based WebShell terminals.
- **LeetCode:** Multi-language code editor (Python, C++, Go, Bash) with editable sample/custom test cases (`Run`), hidden evaluation suites (`Submit` → `AC`/`WA`/`TLE`/`MLE`/`RE`/`CE`), runtime/memory metrics, and playground scratchpad.
- **Cisco NetAcad:** Pre-defined interactive network topologies with live **"Check Results"** objective grading checklists and timed PTSA skills assessments.
- **PNETLab (v1):** Real container-backed topologies (Linux, FRR, Open vSwitch) wired via `veth`, multi-tab HTML5 browser consoles, and per-link `tcpdump` packet capture with `.pcap` download. *(v2 expands to QEMU/KVM `vrnetlab`, Cisco IOL, freeform hot-pluggable topology editing, `noVNC` GUI desktop, and instructor live-join.)*

**Content Authoring Rule:** Zero web CMS. All roadmaps, courses, practice units, and exams are authored in an internal **Forgejo** Git repository (`172.16.1.52`) using a strict directory convention and synced via signed webhooks (with a local `--dir` CLI sync path for dev/testing).

---

## 2. Datacenter & Cluster Context (`172.16.1.0/24` Lean Nomad + Podman)
Design all backend and runner components for our actual homelab/datacenter environment:
- **Existing Forgejo + OCI Registry (`172.16.1.52`):** Runs on `dell1` with `FORGEJO__PACKAGES__ENABLED=true`. Hosts both the Git content repository and custom lab/FRR/OVS/CTF container images.
- **MooseFS Shared Storage (`/mnt/mfs/academy/`):** Bulk binary artifacts, large PCAPs, challenge binaries, and future v2 QEMU/IOL images live in MooseFS and are referenced by `sha256` digest in `unit.yaml`—never commit large binaries to Git.
- **Control Plane (`cmd/server`):** Stateless Go monolith + PostgreSQL deployed as Nomad jobs on `dell1` behind HAProxy (`172.16.1.100`). Stateful DB data lives on local disk (`/srv/nomad-data/academy-pg`) with Restic backups to `/mnt/mfs/backup/restic`.
- **Worker Daemon (`cmd/runnerd`):** Runs on a dedicated, isolated runner node/VM (NEVER on workstation `iky`, and avoid colliding with Keepalived/HAProxy on `dell2`). Communicates with `cmd/server` over internal HTTP/JSON + WebSocket PTY streams authenticated with a shared bearer/mTLS token.
- **Mandatory Lab Egress Isolation:** Lab nodes host untrusted exploit/network traffic on a LAN containing Nomad, Qdrant (`:6333`), CyberSec RAG (`:8095`), Firecrawl (`:3002`), LLM router (`:8090`), Forgejo (`:3000`), and MooseFS.
  - Use a dedicated `nftables` table (`table inet academy_labs`)—never flush existing host tables.
  - Default-deny lab egress to RFC1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), Tailscale CGNAT (`100.64.0.0/10`), and link-local (`169.254.0.0/16`).
  - Never expose `host.containers.internal` inside student containers.

---

## 3. Tech Stack (Locked — Do Not Deviate)
- **Frontend (`web/`):**
  - Svelte 5 (runes, TypeScript), Vite 8, Tailwind CSS v4 (`@tailwindcss/vite`).
  - Split panes: `paneforge`.
  - DAG roadmaps & network topologies: `@xyflow/svelte`.
  - Code editor: CodeMirror 6 (`codemirror`, `@codemirror/lang-python`, `@codemirror/lang-cpp`, `@codemirror/lang-go`, `@codemirror/theme-one-dark`).
  - Terminals: `@xterm/xterm` + `@xterm/addon-fit`.
  - Markdown/Math/Code/Sanitization: `marked` + `katex` (`output: 'mathml'`) + `shiki` (dynamically lazy-loaded per language) + native Sanitizer API (`Element.prototype.setHTML`) with code-split lazy `dompurify` fallback.
  - Design standard: Strictly follow `DESIGN.md` (anti-slop utilitarian workbench) and `modern-web-guidance` patterns.
- **Backend (`cmd/`, `internal/`, Phases 2–3):**
  - Go 1.27+ stdlib `net/http` (`ServeMux` method/path routing), `coder/websocket`.
  - Database: PostgreSQL + `sqlc` (raw SQL in `db/queries/`, zero ORMs) + `goose` migrations.
  - Auth: Argon2id password hashing + HTTP-only secure cookie sessions + RBAC (`student`, `instructor`, `admin`).
  - Queueing: PostgreSQL `FOR UPDATE SKIP LOCKED` for Tier 1 async code grading jobs (no Redis required in v1).
- **Worker Execution Tiers (`cmd/runnerd`, Phase 3):**
  - **Tier 1 (Code Grader):** `nsjail` (sub-second, `--network none`, strict cgroups/seccomp, compile+run resource metrics).
  - **Tier 2 (Interactive Labs/CTFs):** Rootless Podman containers + PTY (`creack/pty`), ephemeral TTL reaper, dynamic HMAC flags bound to `(user_id, unit_id, instance_id)` (never exposed in `/proc/*/environ` for privesc labs).
  - **Tier 3 (NetAcad/PNETLab v1):** Podman containers (`FRRouting`, `Open vSwitch`, `Alpine/Debian`) wired via Linux `veth` (`vishvananda/netlink`) through a narrow privileged network-plumbing helper; `grade.sh` always executes on the `runnerd` grader side outside student containers (never mounted readable inside targets).

---

## 4. Repository Layout
```text
/
├── AGENTS.md
├── DESIGN.md
├── cmd/
│   ├── server/          # Control Plane entrypoint (Phase 2)
│   └── runnerd/         # Worker daemon entrypoint (Phase 3)
├── internal/
│   ├── auth/            # Sessions, Argon2id, RBAC, Classroom invites
│   ├── catalog/         # Local/Forgejo syncer, YAML validator, DAG cycle check
│   ├── classrooms/      # Cohorts, assignments, gradebook queries
│   ├── grading/         # Submission ledger, HMAC flag verifier, PG job queue
│   ├── lab/             # Lab lifecycle, TTL reaper, WS-to-PTY proxy
│   └── runner/          # Tier 1 (nsjail), Tier 2 (Podman), Tier 3 (veth/netlink)
├── db/
│   ├── migrations/      # goose SQL migrations
│   └── queries/         # sqlc query files
├── testdata/content/    # Local fixture content repo for offline sync/testing
└── web/                 # Svelte 5 frontend (Phase 1)
    └── src/
        ├── lib/
        │   ├── types/   # Locked TypeScript contracts matching YAML/API
        │   ├── stores/  # mockStore.svelte.ts (Phase 1) -> API client (Phase 2)
        │   ├── utils/   # Sanitizer, theme toggle, polyfills, markdown
        │   └── components/
        └── routes/      # Roadmaps, Catalog, Workspace, Exams, Classrooms, Playground
```

---

## 5. Forgejo Content Repo Contract & YAML Schemas

Directory mapping:
- `roadmaps/<slug>.yaml` → `/roadmaps/:slug`
- `courses/<course>/<unit>/` → `/courses` & `/workspace/:slug` (`unit.yaml`, `lesson.md`, optional `topology.yaml`, `grade.sh`)
- `practice/<slug>/` → `/practice` & `/workspace/:slug` (`unit.yaml`, `prompt.md`, `template/`, `tests/` or `artifacts/`)
- `exams/<slug>/` → `/exams/:id` (`exam.yaml`, `instructions.md`, optional `topology.yaml`)

### Minimal Schema Examples

**`roadmaps/network-cyber-defense.yaml`**
```yaml
slug: network-cyber-defense
title: Network & Cyber Defense Engineer
nodes:
  - id: tcp-ip
    title: TCP/IP & Subnetting
    prereq_ids: [linux-shell]
    unit_slugs: [cidr-longest-prefix-match]
    resources:
      - title: RFC 4632 CIDR
        url: https://datatracker.ietf.org/doc/html/rfc4632
```

**`courses/netsec/ospf-area0-repair/unit.yaml`**
```yaml
slug: ospf-area0-repair
title: OSPF Area 0 Adjacency Repair
mode: network              # code | ctf | network
category: Routing
difficulty: medium         # easy | medium | hard
points: 100
topology: topology.yaml
grader: grade.sh           # Executed host-side by runnerd, never inside student container
artifacts:
  - name: ospf-reference.cfg
    sha256: e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
```

**`courses/netsec/ospf-area0-repair/topology.yaml`**
```yaml
nodes:
  - id: r1
    label: R1-Edge
    kind: router           # router | switch | server | pc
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
```

**`exams/midterm-netsec-ptsa/exam.yaml`**
```yaml
slug: midterm-netsec-ptsa
title: Midterm Network & Security PTSA
duration_minutes: 90
pin_commit_sha: true       # Active attempt locks catalog commit_sha at start time
tasks:
  - unit_slug: ospf-area0-repair
    points: 60
  - unit_slug: linux-privesc-suid
    points: 40
```

---

## 6. Development Phases
- **Phase 1 (Current Focus — Clickable Svelte 5 Prototype):** Build the full Svelte 5 UI against locked TypeScript contracts (`web/src/lib/types/domain.ts`) and `web/src/lib/stores/mockStore.svelte.ts`. Deliver all 6 routes (`/roadmaps/:slug`, `/courses` & `/practice`, `/workspace/:slug` with `Code`/`CTF`/`Network` modes, `/exams/:id`, `/classrooms/:id` with Student & Teacher Gradebook views, `/playground`).
- **Phase 2 (Go Control Plane & Sync):** PostgreSQL schema (`goose` + `sqlc`), Auth/RBAC, Classrooms & Gradebook API, local `--dir` + Forgejo webhook syncer with DAG cycle validation, exam `commit_sha` pinning, HMAC flag verification. Replace `mockStore` methods with HTTP/WS calls.
- **Phase 3 (`runnerd` Execution Tiers):** Implement Tier 1 (`nsjail` code judge), Tier 2 (rootless Podman + WS PTY), and Tier 3 (FRR/OVS `veth` topologies + `tcpdump` PCAP + host-side `grade.sh`).
- **Phase 4 (v2 Extensions):** QEMU/KVM (`vrnetlab`) + Cisco IOL images on `/mnt/mfs`, freeform PNETLab hot-pluggable topology editing, `noVNC` GUI desktop, instructor live-join.

---

## 7. Non-Negotiable Rules & Guardrails
1. **Verify Before Finishing:**
   - Frontend: `cd /home/admin/academy/web && npm run check && npm run build`
   - Backend (Phase 2+): `go vet ./... && go test -race ./...`
2. **Design & Web Standards:** Adhere strictly to `DESIGN.md` (zero AI-slop aesthetics) and `modern-web-guidance` (native `<dialog>`, `[popover]`, semantic tables with `aria-sort` and `@container`, `color-scheme: light dark` with `light-dark()`, `Element.prototype.setHTML` + lazy DOMPurify fallback). Never render untrusted Markdown with raw `{@html}`.
3. **Store Isolation:** All mock/API state lives in `web/src/lib/stores/`. Components never hardcode dummy datasets.
4. **Never Weaken Isolation:** Never disable seccomp, cgroups, `--network none` (Tier 1), `table inet academy_labs` RFC1918/Tailscale egress deny rules, or rootless execution to make a test pass.
5. **No Custom Sandbox Syscalls:** Always invoke `nsjail`, Podman, or QEMU/Firecracker for untrusted code—never hand-roll `unshare`/`chroot` in Go.
6. **No Secrets in Code:** Read all HMAC keys, DB DSNs, session secrets, and Forgejo webhook secrets from environment variables.
7. **Stop and Ask:** If a host dependency (`nsjail`, Podman, `/dev/kvm`, `nft`) is missing on a target node, stop and report it rather than silently mocking security boundaries.
