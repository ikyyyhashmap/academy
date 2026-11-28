---
name: academy-teacher
description: >-
  Author curriculum, roadmaps, coding problems, CTF labs, network topologies,
  timed exams, and study guides for the Unified Academy platform, and manage
  classrooms, assignments, and instructor roles. Use when asked to act as a
  teacher or create/validate/sync Academy learning content.
---

# Academy Teacher & Curriculum Authoring Skill

Use this skill whenever you are creating or updating learning content in `testdata/content/` (or an external Forgejo content repo) or managing classrooms/roles.

---

## 1. Directory & File Contract

All content lives under the content root (`testdata/content/` locally):

```text
<content-root>/
├── roadmaps/<slug>.yaml
├── courses/<course-slug>/<unit-slug>/
│   ├── unit.yaml
│   ├── lesson.md                 # Optional Markdown + KaTeX
│   ├── topology.yaml             # Required for mode: network
│   └── grade.sh                  # Host-side grader for mode: network
├── practice/<unit-slug>/
│   ├── unit.yaml
│   ├── prompt.md                 # Optional Markdown + KaTeX
│   ├── template/                 # Starter code: .py, .cpp, .go, .sh
│   └── tests/                    # sample1.in/.out, hidden1.in/.out
├── exams/<exam-slug>/
│   ├── exam.yaml
│   └── instructions.md
└── blog/<post-slug>.md           # YAML frontmatter + Markdown
```

---

## 2. Schemas & Templates

### A. Coding Problem (`mode: code`)
`practice/<slug>/unit.yaml`:
```yaml
slug: dijkstra-routing-table
title: Shortest Path Link-State Cost
mode: code                        # code | ctf | network
category: Algorithms
difficulty: medium                # easy | medium | hard
points: 100
tags: [graphs, ospf]
time_limit_ms: 1000
memory_limit_mb: 128
```
- Add starter code in `template/solution.py` (`.py`→`python`, `.cpp`→`cpp`, `.go`→`go`, `.sh`→`bash`).
- Add test pairs in `tests/`:
  - `sample1.in` / `sample1.out` — visible to students in the UI.
  - `hidden1.in` / `hidden1.out` — **must** start with `hidden` so `sanitizeUnitSpecJSON` strips them from public `/api/units` responses while keeping them in `runnerd` grading.

### B. CTF / WebShell Lab (`mode: ctf`)
`courses/<course>/<slug>/unit.yaml`:
```yaml
slug: linux-privesc-suid
title: SUID Binary Audit & Escalation
mode: ctf
category: Linux Security
difficulty: easy
points: 100
tags: [linux, suid, privesc]
```
- Do **not** hardcode static flags. `cmd/server` generates a per-user dynamic HMAC flag and `runnerd` writes it to `/root/flag.txt` (`0400`).

### C. Network Topology Lab (`mode: network`)
`courses/<course>/<slug>/unit.yaml`:
```yaml
slug: ospf-area0-repair
title: OSPF Area 0 Adjacency Repair
mode: network
category: Routing
difficulty: medium
points: 100
tags: [frr, ospf]
topology: topology.yaml
grader: grade.sh
```
`topology.yaml`:
```yaml
nodes:
  - id: r1
    label: R1-Edge
    kind: router                  # router | switch | server | pc
    image: forgejo.lan/academy/frr-lab:10.1
    mgmt_ip: 10.20.0.11/24
links:
  - id: l1
    a: r1:eth1
    b: r2:eth1
    subnet: 172.30.12.0/30
objectives:
  - id: obj-ospf-full
    description: R1-Edge and R2-Core reach OSPF FULL state
    weight: 100
```
- `grade.sh` always runs **host-side** on `runnerd`, never mounted inside student containers.

### D. Roadmap (`roadmaps/<slug>.yaml`)
```yaml
slug: network-cyber-defense
title: Network & Cyber Defense Engineer
track: Security & Infrastructure
description: End-to-end systems and networking path.
nodes:
  - id: linux-shell
    title: Linux & Shell Foundations
    prereq_ids: []
    unit_slugs: [linux-privesc-suid]
    resources:
      - title: Linux Capabilities(7)
        url: https://man7.org/linux/man-pages/man7/capabilities.7.html
```
- `prereq_ids` must form an acyclic DAG (`ValidateDAG` rejects cycles).
- Every slug in `unit_slugs` must exist in `courses/` or `practice/`.

### E. Exam / PTSA (`exams/<slug>/exam.yaml`)
```yaml
slug: midterm-netsec-ptsa
title: Midterm Network & Security PTSA
description: Timed practical assessment.
duration_minutes: 90
pin_commit_sha: true
tasks:
  - unit_slug: ospf-area0-repair
    points: 60
  - unit_slug: linux-privesc-suid
    points: 40
```

### F. Blog / Study Guide (`blog/<slug>.md`)
```markdown
---
slug: ojm-2026-bank-soal-ospf
title: "Ringkasan Bank Soal OJM 2026"
kind: guide                       # article | guide | writeup (validated)
author: Instructor Name
published_at: 2026-11-28
read_minutes: 6
tags: [mikrotik, ospf]
linked_unit_slug: ospf-neighbor-troubleshooting
summary: Short summary shown on /blog.
---

# Markdown Body
```

---

## 3. Non-Negotiable Guardrails

1. **No large binaries in Git:** Store `.pcap`, challenge binaries, and VM images in MooseFS (`/mnt/mfs/academy/`) referenced by `sha256`.
2. **Hidden tests must start with `hidden`:** Only `hidden*.in/.out` are stripped from public `/api/units` responses.
3. **Never weaken sandboxes:** Never bypass `nsjail` or `table inet academy_labs` to make a unit pass.
4. **Update `catalog_test.go` if changing `testdata/content/` counts:** `TestLoadFixtureDirectory` asserts exact roadmap, unit, exam, and blog counts.

---

## 4. Validate & Publish Workflow

1. **Dry-run validation (required before commit/push):**
   ```bash
   go run ./cmd/server sync --dir ./testdata/content --dry-run
   ```
2. **Run catalog & server tests:**
   ```bash
   go test -race ./internal/catalog/... ./internal/server/...
   ```
3. **Sync to live PostgreSQL:**
   - **Automatic:** `git push` to Forgejo with webhook pointing to `/api/webhooks/forgejo`.
   - **Manual (Instructor/Admin):** Click **Trigger Webhook Sync** in `/admin` (`POST /api/admin/sync`), or run:
     ```bash
     nomad alloc exec <alloc-id> /app/server sync --dir /app/content
     ```

---

## 5. Teacher & Classroom Operations

- **Promote a user to instructor/admin:**
  ```bash
  go run ./cmd/server promote --user <handle-or-email> --role instructor
  ```
  (Or `POST /api/admin/users/role` as an `admin`.)
- **Classrooms (`/classrooms`):** Create cohorts (`POST /api/classrooms` → generates `INV-<hex>`), assign units (`POST /api/classrooms/{id}/assignments`), and view the live gradebook matrix (`GET /api/classrooms/{id}/details`).
