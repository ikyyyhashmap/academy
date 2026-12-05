# Roadmap Study DAG: Phase Order & Critical Path

A network engineering curriculum (and every vendor cert track) is a directed acyclic graph: each topic has
prerequisites and belongs to a phase. Before committing to a study cadence you need the order in which topics
can be taken inside each phase, and the longest prerequisite chain — the critical path that sets the minimum
time to reach the most advanced topic.

## Task
1. Read N topics, each with a phase number, and M prerequisite edges (`p q` meaning `p` must be studied before `q`).
2. Produce a topological order of all topics. Ties are broken by (phase ascending, then id ascending) — use Kahn's
   algorithm with that priority so a topic is only emitted once all its prerequisites are emitted.
3. Group the order by phase: print phase 1 line, then phase 2, etc. (only phases that have topics, ascending).
4. Compute the longest path (in number of topics) in the DAG. If several paths tie in length, print the
   lexicographically smallest sequence of ids (compare the space-joined strings).

## Input
First line `N M` (1 <= N <= 10^4, 0 <= M <= 2*10^4). Next N lines: `id phase` (id is `[a-z0-9-]{1..20}`, unique;
phase is 1..9). Next M lines: `p q` — both ids exist, no cycles, no duplicate edges.

## Output
For each phase present, ascending: `Phase <n>: <ids separated by single spaces>`.
Then one line: `Critical path: <n> <ids joined by " -> ">`.
No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
6 6
eth 1
linux 1
tcp 1
ospf 2
bgp 3
ipv6 2
eth tcp
linux ospf
tcp ospf
ospf bgp
tcp ipv6
ipv6 bgp
```
Output:
```text
Phase 1: eth linux tcp
Phase 2: ipv6 ospf
Phase 3: bgp
Critical path: 4 eth -> tcp -> ipv6 -> bgp
```

## Notes
Kahn's algorithm with a heap keyed by (phase, id) is O((N+M) log N). For the critical path do a longest-path DP
in topological order, remembering the predecessor that gives the lexicographically smallest tie.
