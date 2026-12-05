# Eradication Ordering from a Persistence Dependency Graph

During eradication the responder removes persistence mechanisms and the root cause. Some mechanisms depend on others: a malicious service is installed by a scheduled task, a cron job re-creates a dropped binary, an implant rewrites its own configuration. If you remove the task before the service, the task simply recreates it. The eradication plan must therefore be ordered so that every mechanism is removed before any mechanism that can re-create it, and any dependency cycle has to be broken by cutting the fewest edges.

## Task

Read `N` mechanisms (ids `m0`..`m(N-1)`) and `M` directed edges `a b` meaning `a` re-creates `b` (so `a` must be removed before `b`).

1. Print a removal order of all `N` mechanisms such that for every edge `a b`, `a` comes before `b`. When several orders are valid, choose the lexicographically smallest sequence of ids (ids compare as strings, e.g. `m10` < `m2`).
2. If the graph contains a cycle, first print the minimum number of edges that must be cut to make it acyclic, as `CUT k`, then the order for the graph with those edges removed. When several minimum cut sets exist, remove the set that is lexicographically smallest when the removed edges are written as `a b` pairs and sorted. The remaining graph uses the same tie-breaking rule as above.

## Input

Line 1: `N M`.
Next `M` lines: `a b`.

```text
3 2
m0 m1
m0 m2
```

Constraints: `1 <= N <= 12`, `0 <= M <= 40`. No self-loops, no duplicate edges.

## Output

Optionally `CUT k`, then one line with the removal order as space-separated ids. No trailing space.

## Notes

- With `N <= 12` an exhaustive search over edge subsets is acceptable; order the subsets by size, then lexicographically by the sorted edge list, and stop at the first acyclic one.
- To get the lexicographically smallest topological order, repeatedly pick the smallest id with in-degree zero.

## Sample
Input:
```text
3 2
m0 m1
m0 m2
```

Output:
```text
m0 m1 m2
```
