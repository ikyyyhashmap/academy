# Fullstack Distributed Systems & SRE Exam

**Duration:** 90 minutes  
**Total Points:** 100

## Exam Overview
This exam tests your ability to implement core distributed systems primitives in code and recover production infrastructure from out-of-band state drift.

## Tasks
1. **Token Bucket Rate Limiter (30 pts)** — Implement a deterministic token bucket rate limiter in Python, Go, or C++.
2. **Consistent Hashing Ring with Virtual Nodes (40 pts)** — Implement an FNV-1a consistent hashing ring supporting `ADD`, `REMOVE`, and `GET`.
3. **Terraform IaC Drift Recovery (30 pts)** — Reconcile drifted infrastructure state and restore clean `terraform plan` convergence.

## Rules
- All tasks run against pinned catalog commit SHA (`pin_commit_sha: true`).
- Code tasks are graded against hidden test suites upon submission.
