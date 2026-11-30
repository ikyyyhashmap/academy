---
slug: cs-systems-performance-guide
title: "Linux Process Memory Internals & Performance Guide"
kind: guide
author: Academy Systems Team
published_at: 2026-11-30
read_minutes: 7
tags: [linux, memory, performance, systems]
linked_unit_slug: linux-process-memory-internals
summary: A practical guide to reading /proc/<pid>/maps, smaps, RSS vs. PSS, and diagnosing page-fault bottlenecks in Linux processes.
---

# Linux Process Memory Internals & Performance Guide

Understanding how Linux accounts for virtual and physical memory is essential for diagnosing OOM kills, memory leaks, and latency spikes.

## Virtual Address Space vs. Resident Memory

- **VSS (Virtual Set Size):** Total address space mapped by the process, including unallocated pages and shared libraries.
- **RSS (Resident Set Size):** Pages currently backed by physical RAM, including shared pages counted in full for each process.
- **PSS (Proportional Set Size):** Shared pages divided proportionally across all processes mapping them—the best metric for true memory footprint.

## Inspecting `/proc/<pid>/smaps_rollup`

```bash
cat /proc/$(pgrep -n myservice)/smaps_rollup
```

Look at `Pss`, `Private_Dirty`, and `SwapPss` to separate heap growth from shared-library mappings.

## Next Steps

Practice these inspection techniques hands-on in [Linux Process Memory Internals](/workspace/linux-process-memory-internals).
