# Panduan Teacher & Pembuatan Soal (Academy Authoring Guide)

Semua materi (Roadmap, Course, Practice/Soal Coding, CTF Lab, Network Topology, Exam/PTSA, dan Blog/Writeup) disimpan di repositori Git (**Forgejo** — tanpa web CMS). Saat Anda `git push`, Forgejo mengirim webhook ke control plane (`academy-server`) yang otomatis memvalidasi YAML/DAG dan melakukan sinkronisasi ke PostgreSQL.

---

## 1. Struktur Direktori Konten

```text
content-repo/
├── roadmaps/
│   └── <slug>.yaml                 # Peta belajar (DAG)
├── courses/
│   └── <nama-course>/
│       └── <slug-unit>/
│           ├── unit.yaml           # Metadata unit
│           ├── lesson.md           # Materi (Markdown + KaTeX)
│           ├── topology.yaml       # (Opsional, wajib untuk mode: network)
│           └── grade.sh            # (Opsional, dijalankan host-side oleh runnerd)
├── practice/
│   └── <slug-unit>/
│       ├── unit.yaml
│       ├── prompt.md               # Deskripsi soal
│       ├── template/               # Starter code (solution.py/.cpp/.go/.sh)
│       └── tests/                  # sample1.in|.out (tampil), hidden1.in|.out (rahasia)
├── exams/
│   └── <slug-exam>/
│       ├── exam.yaml
│       └── instructions.md
└── blog/
    └── <slug-post>.md              # YAML frontmatter + Markdown
```

> **Aturan Biner Besar:** Jangan commit file besar (`.pcap`, binary challenge, image VM) ke Git. Simpan di MooseFS (`/mnt/mfs/academy/`) dan referensikan `sha256`-nya.

---

## 2. Membuat Soal Coding (`mode: code`)

Cocok untuk soal algoritma/pemrograman (`practice/<slug>/`).

**`practice/dijkstra-routing-table/unit.yaml`**
```yaml
slug: dijkstra-routing-table
title: Shortest Path Link-State Cost
mode: code                  # code | ctf | network
category: Algorithms
difficulty: medium          # easy | medium | hard
points: 100
tags: [graphs, ospf]
time_limit_ms: 1000
memory_limit_mb: 128
```

**`practice/dijkstra-routing-table/prompt.md`**
```markdown
# Shortest Path Link-State Cost

Hitung biaya minimum dari router `0` ke seluruh router.

## Rumus
$$d[v] = \min(d[v], d[u] + w(u,v))$$
```

Tambahkan starter code di `template/solution.py` (ekstensi yang didukung: `.py`, `.cpp`, `.go`, `.sh`) dan test case di `tests/sample1.in` + `tests/sample1.out`.

- **Sample test** (`sample*.in|.out`) dikirim ke UI dan boleh dilihat siswa untuk `Run`.
- **Hidden test** (`hidden*.in|.out`) hanya dikirim ke `runnerd` saat `Submit`; isi dan expected output-nya **tidak pernah** dikembalikan oleh API publik. Gunakan awalan `hidden` untuk setiap test rahasia.
- Unit `mode: code` tanpa test case akan ditolak saat submit (`RE: no test cases configured for unit`) — fail-closed, bukan auto-AC.

---

## 3. Membuat Lab CTF / WebShell (`mode: ctf`)

Cocok untuk lab Linux privilege escalation, forensics, atau web exploitation (`courses/<course>/<slug>/` atau `practice/<slug>/`).

**`courses/linux/linux-privesc-suid/unit.yaml`**
```yaml
slug: linux-privesc-suid
title: SUID Binary Audit & Escalation
mode: ctf
category: Linux Security
difficulty: easy
points: 100
tags: [linux, suid, privesc]
```

**`courses/linux/linux-privesc-suid/lesson.md`**
```markdown
# SUID Binary Audit

Cari binary SUID root pada target menggunakan `find / -perm -4000 2>/dev/null`, lalu baca `/root/flag.txt`.
```

> Flag dinamis per-user (`FLAG{...}`) otomatis dibuat oleh control plane via HMAC dan ditulis ke `/root/flag.txt` (`0400`) di dalam container saat lab dinyalakan.

---

## 4. Membuat Lab Jaringan (`mode: network`)

Cocok untuk lab FRRouting / Open vSwitch (`courses/<course>/<slug>/`).

**`courses/netsec/ospf-area0-repair/unit.yaml`**
```yaml
slug: ospf-area0-repair
title: OSPF Area 0 Adjacency Repair
mode: network
category: Routing
difficulty: medium
points: 100
tags: [frr, ospf, netacad]
topology: topology.yaml
grader: grade.sh
```

**`courses/netsec/ospf-area0-repair/topology.yaml`**
```yaml
nodes:
  - id: r1
    label: R1-Edge
    kind: router            # router | switch | server | pc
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
    description: R1-Edge dan R2-Core mencapai state OSPF FULL di Area 0
    weight: 100
```

**`courses/netsec/ospf-area0-repair/grade.sh`** (selalu dieksekusi di host `runnerd`, **bukan** di dalam container siswa):
```bash
#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab prefix required}"
podman exec "${PREFIX}-r1" vtysh -c "show ip ospf neighbor" | grep -q "Full"
```

---

## 5. Membuat Roadmap (`roadmaps/<slug>.yaml`)

`prereq_ids` membentuk DAG (tidak boleh ada cycle). `unit_slugs` harus merujuk ke `slug` unit yang ada.

```yaml
slug: network-cyber-defense
title: Network & Cyber Defense Engineer
track: Security & Infrastructure
description: Jalur belajar jaringan dan keamanan dari dasar Linux hingga OSPF & CTF.
nodes:
  - id: linux-shell
    title: Linux & Shell Foundations
    prereq_ids: []
    unit_slugs: [linux-privesc-suid]
    resources:
      - title: Linux Capabilities(7)
        url: https://man7.org/linux/man-pages/man7/capabilities.7.html
  - id: routing-ospf
    title: Dynamic Routing & OSPF
    prereq_ids: [linux-shell]
    unit_slugs: [ospf-area0-repair]
```

---

## 6. Membuat Ujian / PTSA (`exams/<slug>/`)

**`exams/midterm-netsec-ptsa/exam.yaml`**
```yaml
slug: midterm-netsec-ptsa
title: Midterm Network & Security PTSA
description: Ujian praktik berbatas waktu dengan commit SHA terkunci.
duration_minutes: 90
pin_commit_sha: true
tasks:
  - unit_slug: ospf-area0-repair
    points: 60
  - unit_slug: linux-privesc-suid
    points: 40
```

Tambahkan `instructions.md` di folder yang sama untuk aturan ujian.

---

## 7. Menulis Blog / Writeup (`blog/<slug>.md`)

```markdown
---
slug: ospf-passive-interface-deep-dive
title: "Writeup: Debugging OSPF Passive Interface"
kind: writeup               # article | guide | writeup
author: Prof. Elena Vance
published_at: 2026-11-28
read_minutes: 5
tags: [ospf, frr]
linked_unit_slug: ospf-area0-repair
summary: Kenapa passive-interface memblokir OSPF Hello di link transit.
---

# Debugging OSPF Passive Interface

Gunakan `no passive-interface eth1` di `vtysh`...
```

---

## 8. Validasi & Sinkronisasi

### Validasi lokal sebelum `git push`
```bash
go run ./cmd/server sync --dir ./testdata/content --dry-run
```
Perintah ini mengecek seluruh YAML, validitas link `topology.yaml`, dan memastikan tidak ada cycle pada DAG roadmap.

### Sinkronisasi ke Production
- **Otomatis:** `git push` ke repo Forgejo yang sudah terpasang webhook ke `https://acad.ikyyy.web.id/api/webhooks/forgejo` (atau internal LAN `http://172.16.1.6:8085/api/webhooks/forgejo`).
- **Manual (Instructor/Admin):** Buka halaman `/admin` di web lalu klik **Trigger Webhook Sync**, atau jalankan:
  ```bash
  nomad alloc exec <alloc-id> /app/server sync --dir /app/content
  ```

---

## 9. Akun Teacher & Promosi Role

Registrasi mandiri di `/login` selalu membuat akun dengan role **`student`**. Untuk menggunakan fitur Teacher/Instructor:

- **Akun seed bawaan:** `evance` (`vance@academy.lan`), password dari env `SEED_PASSWORD` (default dev: `academy-dev-pass`). **Segera ganti di production.**
- **Promosi user menjadi Instructor via CLI:**
  ```bash
  nomad alloc exec <alloc-id> /app/server promote --user <handle-atau-email> --role instructor
  ```
- **Promosi via API (oleh Instructor/Admin):** `POST /api/admin/users/role` dengan body `{"identifier":"<handle-atau-email>","role":"instructor"}`. Instructor hanya dapat mempromosikan `student` → `instructor`; pemberian role `admin` dan perubahan akun `admin` hanya boleh dilakukan oleh `admin`.

---

## 10. Mengelola Classroom & Gradebook (Di Web UI)

Login sebagai akun **Instructor**, lalu buka `/classrooms`:
1. **Create Classroom:** Klik **New Classroom**, isi nama kelas dan semester — sistem otomatis membuat **Invite Code** dengan format `INV-<hex>` (contoh: `INV-A1B2C3D4E5F6`; kode `NETSEC-410` hanya ada pada kelas hasil `seed`).
2. **Assign Unit:** Buka kelas, klik **Assign Unit**, pilih `unit` dan tenggat waktu (`dueDate`).
3. **Gradebook:** Matriks nilai siswa otomatis ter-update setiap kali siswa menyelesaikan soal (`AC` di code judge, flag HMAC valid di CTF, atau `grade.sh` lulus di network lab).

---

## 11. Status & Keterbatasan Saat Ini

- **Test rahasia:** `tests/hidden*.in|.out` tidak pernah muncul di `GET /api/units*`; hanya `sample*` (plus `template`) yang tersedia untuk UI. `runnerd` menerima seluruh test lewat endpoint claim yang terautentikasi.
- **Promosi role:** `admin` hanya bisa diberikan oleh `admin`; CLI `promote` gagal jika user tidak ditemukan.
- **`lesson.md` / `prompt.md`:** Opsional di loader (jika tidak ada, deskripsi unit kosong). `blog/*.md` wajib memiliki `kind: article | guide | writeup`.
- **`mode: code`:** Loader membaca `template/` dan `tests/*.in` + `tests/*.out`, lalu mengirimnya ke `runnerd`. `GradeCode` bersifat **fail-closed** (menolak jika unit tidak punya test case atau jika binary `nsjail` belum terpasang di `thinkstation1`).
- **`mode: ctf`:** Berjalan penuh di Podman (`--network=none`, `/root/flag.txt` `0400` dengan HMAC dinamis) + WebSocket PTY.
- **`mode: network`:** `topology.yaml` dan `grade.sh` sudah divalidasi oleh `loader`, namun plumbing multi-container FRR/OVS `veth` belum dihubungkan ke `handleStartLab` (saat ini masih single-container `alpine:latest`).
