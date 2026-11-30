# CS Systems & Algorithms Practical Exam

**Duration:** 90 minutes  
**Total Points:** 100

## Exam Overview

This practical assessment tests your ability to implement core data structures, graph scheduling algorithms, and diagnose Linux process memory behavior under time constraints.

## Tasks

1. **`lru-cache-engine` (35 pts):** Implement an $O(1)$ Least Recently Used (LRU) cache supporting `get` and `put` operations with capacity eviction.
2. **`dag-topological-scheduler` (35 pts):** Build a topological task scheduler over a directed acyclic graph (DAG) that detects cycles and outputs a valid execution order.
3. **`linux-process-memory-internals` (30 pts):** Inspect `/proc/<pid>/maps`, `smaps`, and page-fault metrics on the target environment to answer the memory accounting checkpoints.

## Rules & Submission

- Your catalog `commit_sha` is pinned when you start the attempt.
- Use `Run` to test against sample cases before clicking `Submit` for full hidden-suite evaluation.
- Manage your time: aim for ~30 minutes per task.
