# Multi-Cloud Portability and Egress Cost Scorer

A workload is described as a graph of **components** (services, databases, queues, object stores) with data flows between them. Each component can be placed on one of several **providers** (or on-prem). Portability is not free: a component marked `proprietary` (e.g. a managed vendor-specific database or queue) costs a **porting penalty** when it must run on a different provider than its native one, and every cross-provider edge pays **egress** per GB. A co-location edge is free. The architecture question is the classic one: which placement minimises total monthly cost, and how much does a "keep it portable" constraint (every component on its native provider) really save or cost?

## Task

Compute the **optimal placement** of all components onto providers, and the cost of the **portable** placement, and report the difference.

- Component `i` has a native provider `native_i`, a base run cost `run_i` on its native provider, and a flag `prop_i` (1 if proprietary). Running a component on a non-native provider costs `run_i * portingMultiplier` if it is proprietary, else `run_i` (open components port for free in this model).
- Edge `(u -> v, g GB/month)` costs `0` if `u` and `v` are on the same provider, else `egress_per_gb * g`.
- The **optimal** placement minimises the total (run + egress) cost. `N` is small, but `P^N` grows fast: a brute force that evaluates every vector is too slow for `N = 12, P = 4`, so bound the search.
- The **portable** placement puts every component on its native provider.
- Report `optimal`, `portable`, and the list of components that the optimal placement moves off their native provider.

## Input

Line 1: `N P egress_per_gb portingMultiplier` (`1 <= N <= 12`, `1 <= P <= 4`, `0 <= egress_per_gb <= 10^6`, `1 <= portingMultiplier <= 10`).

Providers are numbered `0..P-1`.

Next `N` lines: `native run prop` (`0 <= native < P`, `0 <= run <= 10^6`, `prop` in `{0,1}`).

Line `N+2`: `E` — number of edges (`0 <= E <= 60`). Each: `u v gb` (`0 <= u, v < N`, `u != v`, `0 <= gb <= 10^6`).

## Output

Three lines:
`OPTIMAL <cost>`
`PORTABLE <cost>`
`MOVED <sorted component ids that the optimal placement runs off their native provider, space-separated>` — exactly `MOVED -` when none.

Tie-break among equal-cost optimal placements: prefer the one with fewer moved components, then lexicographically smallest placement vector (components in id order).

## Sample
Input:
```text
3 2 10 3
0 100 0
0 100 1
1 120 0
2
0 1 5
1 2 20
```

Output:
```text
OPTIMAL 320
PORTABLE 520
MOVED 2
```

## Notes

- `P^N` placements with `N <= 12`, `P <= 4` is at most about 16.8 million — too slow in pure Python, so prune: process components in order and bound the partial cost (a partial placement whose run + resolved-edge cost already exceeds the best is abandoned).
- Edges only become "resolved" once both endpoints are placed; add egress the moment the second endpoint is assigned.
- Tie-break exactly as stated: cost, then number moved, then the placement vector.
