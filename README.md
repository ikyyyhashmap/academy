# Unified CS, Networking & Cybersecurity Academy

A high-speed, utilitarian learning, classroom, and lab workbench combining **interactive prerequisite roadmaps**, **modular courses**, **timed practical exams (PTSA)**, **classroom cohorts & gradebooks**, **multi-language code grading**, **ephemeral CTF WebShell labs**, and **declarative network topologies**.

All curriculum content is authored in Git (**Zero-CMS GitOps**) and synced automatically via signed Forgejo webhooks or CLI.

---

## Architecture

```mermaid
flowchart LR
  Browser["Browser (Svelte 5 SPA)"] -->|HTTPS| HAProxy["HAProxy VIP (172.16.1.100)"]
  HAProxy -->|"HTTP :8085"| Server["cmd/server (Go Control Plane · dell1)"]
  Server -->|"pgx / sqlc"| PG["PostgreSQL 16 (127.0.0.1:5432)"]
  Forgejo["Forgejo Git Repo"] -->|"HMAC Webhook"| Server
  Server -->|"Bearer + WS PTY :8096"| Runnerd["cmd/runnerd (thinkstation1)"]
  Runnerd -->|"Tier 1"| Nsjail["nsjail Code Grader"]
  Runnerd -->|"Tier 2/3"| Podman["Rootless Podman + table inet academy_labs"]
```

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend (`web/`)** | Svelte 5 (runes, TypeScript), Vite 8, Tailwind CSS v4, `@xyflow/svelte`, CodeMirror 6, `@xterm/xterm`, `paneforge`, `marked` + `katex` + `shiki` |
| **Control Plane (`cmd/server`)** | Go 1.27+ `net/http`, `coder/websocket`, `pgx/v5`, `sqlc` (raw SQL), `goose` migrations, Argon2id + HTTP-only session cookies |
| **Worker Daemon (`cmd/runnerd`)** | `nsjail` (Tier 1), rootless Podman + `creack/pty` WebSocket PTY (Tier 2), host-side `grade.sh` + `tcpdump` (Tier 3) |
| **Infrastructure** | Nomad + Podman, HAProxy + Keepalived, `nftables` (`table inet academy_labs`), Restic backups to MooseFS |

---

## Repository Layout

```text
/
├── cmd/
│   ├── server/          # Control Plane CLI (serve, migrate, sync, seed, promote)
│   └── runnerd/         # Worker daemon for Tier 1/2/3 execution
├── internal/
│   ├── auth/            # Argon2id hashing, session tokens, RBAC middleware
│   ├── catalog/         # YAML/Markdown loader, DAG cycle validator, Git pull & sync
│   ├── db/              # sqlc-generated PostgreSQL queries
│   ├── grading/         # Dynamic per-user HMAC flag generation & verification
│   ├── runner/          # nsjail, Podman + WS PTY, and network topology helpers
│   └── server/          # HTTP/WS handlers, rate limiter, DTO sanitizers
├── db/
│   ├── migrations/      # goose SQL migrations
│   └── queries/         # sqlc SQL query definitions
├── deploy/
│   ├── haproxy/         # HAProxy ACL & backend config
│   ├── nftables/        # Isolated table inet academy_labs egress rules
│   ├── nomad/           # Nomad jobs (academy-pg, academy-server, academy-runnerd)
│   ├── scripts/         # Restic PostgreSQL backup script
│   ├── systemd/         # Daily backup service & timer
│   └── README.md        # Datacenter deployment runbook
├── docs/
│   └── TEACHER_AUTHORING_GUIDE.md
├── .agents/
│   └── skills/
│       └── academy-teacher/SKILL.md   # Reusable AI agent skill for curriculum authoring
├── testdata/content/    # Curriculum repo (roadmaps, courses, practice, exams, blog)
├── web/                 # Svelte 5 frontend
├── Containerfile        # Multi-stage OCI build (node -> golang -> alpine)
├── compose.yaml         # Local PostgreSQL + server stack
└── Makefile             # test, build, image, push, deploy, migrate, sync, seed
```

---

## Quick Start (Local Development)

### 1. Start PostgreSQL & Server via Compose
```bash
cp .env.example .env
podman compose up -d
```
The server listens on `http://127.0.0.1:8085` with `AUTO_MIGRATE=true`.

### 2. Sync Curriculum & Seed Accounts
```bash
export DATABASE_URL="postgres://academy:academy_dev@127.0.0.1:5432/academy?sslmode=disable"
make sync
make seed
```
Seeded dev accounts (password from `SEED_PASSWORD`, default `academy-dev-pass`):
- **Instructor:** `evance` (`vance@academy.lan`)
- **Student:** `mlin` (`mlin@academy.lan`)
- **Classroom:** `CS-410: Network & Cyber Defense` (invite code: `NETSEC-410`)

### 3. Frontend Dev Server (Hot Reload)
```bash
cd web
npm install
npm run dev
```
Vite proxies `/api/*` requests to `http://127.0.0.1:8085`.

### 4. Run Tests & Checks
```bash
make test
# Runs: go vet ./... && go test -race ./... && cd web && npm run check && npm run build
```

---

## Datacenter Deployment (`172.16.1.0/24`)

See [deploy/README.md](deploy/README.md) for the full Nomad + Podman + HAProxy + Restic runbook:
- **`academy-pg`** (`dell1`): `postgres:16-alpine` bound to `127.0.0.1:5432` with `host_volume "academy_pg"`.
- **`academy-server`** (`dell1`): `localhost/academy-server:latest` on `:8085` behind HAProxy VIP `172.16.1.100` (`acad.ikyyy.web.id`).
- **`academy-runnerd`** (`thinkstation1`): `:8096` with `table inet academy_labs` blocking lab egress to RFC1918, Tailscale CGNAT, and link-local ranges.

---

## Curriculum Authoring & Teacher Guide

All courses, roadmaps, coding problems, CTF labs, exams, and blog posts are authored in Git.
Read [docs/TEACHER_AUTHORING_GUIDE.md](docs/TEACHER_AUTHORING_GUIDE.md) for full YAML/Markdown templates and classroom workflows, or use the [.agents/skills/academy-teacher/SKILL.md](.agents/skills/academy-teacher/SKILL.md) agent skill.

Common CLI commands:
```bash
# Validate YAML, tests, and roadmap DAGs without touching PostgreSQL
go run ./cmd/server sync --dir ./testdata/content --dry-run

# Promote an existing user to instructor or admin
go run ./cmd/server promote --user <handle-or-email> --role instructor
```

---

## API Overview

| Group | Endpoints | Auth / RBAC |
| :--- | :--- | :--- |
| **Auth** | `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me` | Public (rate-limited) / Session |
| **Catalog** | `GET /api/roadmaps`, `GET /api/units`, `GET /api/exams`, `GET /api/exams/{id}`, `GET /api/blog`, `GET /api/leaderboard` | Public (hidden tests stripped) |
| **Submissions & Flags** | `POST /api/units/{slug}/submissions`, `GET /api/units/{slug}/submissions`, `POST /api/units/{slug}/flag`, `GET /api/me/solves` | Authenticated |
| **Labs (PTY)** | `POST /api/labs/{slug}/start`, `POST /api/labs/{slug}/stop`, `POST /api/labs/{slug}/extend`, `GET /api/labs/{slug}/ws` | Authenticated |
| **Exams** | `POST /api/exams/{id}/start`, `POST /api/exams/{id}/submit`, `PUT /api/exams/{id}/report` | Authenticated (server-enforced window & score) |
| **Classrooms** | `GET /api/classrooms`, `POST /api/classrooms/join`, `GET /api/classrooms/{id}/details`, `POST /api/classrooms`, `POST /api/classrooms/{id}/assignments`, `GET /api/classrooms/{id}/gradebook` | Member / Owner Instructor / Admin |
| **Admin & Sync** | `GET /api/admin/sync-runs`, `POST /api/admin/sync`, `GET /api/admin/labs`, `POST /api/admin/users/role`, `POST /api/webhooks/forgejo` | Instructor / Admin / HMAC |
| **Internal Runner** | `POST /api/internal/runner/claim`, `POST /api/internal/runner/complete` | `RUNNER_AUTH_TOKEN` Bearer |

---

## Security & Current Status

- **Auth & Rate Limiting:** Argon2id password hashing, HTTP-only session cookies, per-IP fixed-window rate limits on `/api/auth/login`, `/api/auth/register`, and `/api/units/{slug}/flag`.
- **RBAC & Data Isolation:** Hidden test cases (`hidden*.in/.out`) are stripped from public `/api/units` responses; classroom rosters/grades/invite codes are scoped to owners/admins/self; exam deadlines and scores are enforced server-side.
- **Execution Isolation:**
  - **Tier 2 (`mode: ctf`):** Hardened rootless Podman (`--network=none --cap-drop=ALL --security-opt=no-new-privileges`) with dynamic HMAC `/root/flag.txt` (`0400`) and `table inet academy_labs`.
  - **Tier 1 (`mode: code`):** Fails closed when `nsjail` is not installed on the runner host.
  - **Tier 3 (`mode: network`):** `topology.yaml` and `grade.sh` are validated at sync time; multi-container FRR/OVS `veth` plumbing is planned for the next runner iteration.
