# Linux Process Memory Internals & OOM Analysis

## Overview
Understanding how the Linux kernel accounts for virtual memory, resident pages, page cache, and cgroup limits is essential for diagnosing memory leaks, thrashing, and unexpected `SIGKILL` (`OOM-killer`) terminations. In this lab, you will inspect `/proc/<pid>/smaps`, `pmap`, `vmstat`, and cgroup v2 memory pressure metrics to isolate a runaway allocator and recover a service.

## Learning Objectives
- Distinguish between **VSS** (`VmSize`), **RSS** (`VmRSS`), **PSS** (Proportional Set Size), and **USS** (Unique Set Size).
- Interpret `/proc/<pid>/smaps_rollup` and `/proc/<pid>/oom_score_adj`.
- Inspect cgroup v2 memory limits (`memory.max`, `memory.current`, `memory.events`) and PSI (`memory.pressure`).
- Identify anonymous memory leaks vs. page cache growth and tune OOM protection safely.

## Lab Scenario
A background worker service (`mem-worker`) on the target host is periodically killed by the kernel OOM killer, even though `free -h` shows several gigabytes of `available` memory. Your task is to:
1. Locate the active cgroup for `mem-worker` and inspect its `memory.max` and `memory.events` (`oom_kill` count).
2. Measure the process's actual anonymous RSS vs. shared library mappings using `/proc/<pid>/smaps_rollup`.
3. Identify the memory-leaking allocation pattern and extract the flag hidden in the diagnostic bundle.

## Key Commands & Concepts

### 1. Virtual vs. Resident vs. Proportional Memory
```bash
# Quick summary of a process's memory footprint
cat /proc/$(pgrep -f mem-worker)/smaps_rollup

# Detailed per-mapping breakdown (extended)
pmap -x $(pgrep -f mem-worker) | tail -n 20
```
- **Rss**: Total resident pages (includes shared libraries counted in full for every process).
- **Pss**: Proportional Set Size — shared pages divided by the number of sharing processes. Best metric for true physical RAM consumption.
- **Anonymous (`Anon`)**: Heap, stack, and `mmap(MAP_ANONYMOUS)` allocations not backed by a file. Cannot be dropped without swap or killing the process.

### 2. Cgroup v2 Memory Limits & PSI
```bash
# Find the cgroup path of the process
cat /proc/$(pgrep -f mem-worker)/cgroup

# Inspect cgroup v2 limits and OOM events
CGROUP_DIR="/sys/fs/cgroup$(cut -d: -f3 /proc/$(pgrep -f mem-worker)/cgroup)"
cat "$CGROUP_DIR/memory.current"
cat "$CGROUP_DIR/memory.max"
cat "$CGROUP_DIR/memory.events"
cat "$CGROUP_DIR/memory.pressure"
```
If `memory.events` shows `oom_kill > 0`, the process hit its **cgroup** limit, regardless of host-wide free RAM.

### 3. OOM Score & Kernel Logs
```bash
# Check kernel OOM killer messages
dmesg -T | grep -iE 'oom|killed process' | tail -n 20

# Inspect OOM score and adjustment (-1000 to +1000)
cat /proc/$(pgrep -f mem-worker)/oom_score
cat /proc/$(pgrep -f mem-worker)/oom_score_adj
```

## Verification Checklist
- [ ] Identified why `free -h` showed available RAM while the process was OOM-killed (cgroup `memory.max` vs. host RAM).
- [ ] Measured `Pss` and `Anonymous` RSS from `/proc/<pid>/smaps_rollup`.
- [ ] Located the diagnostic flag and submitted it in the workspace.
