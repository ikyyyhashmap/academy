# Managed Cluster Node Pool Rolling Upgrade Planner

Managed Kubernetes (EKS, GKE, AKS) upgrades a node pool by surge: the platform creates extra nodes of the new version, cordons and drains old nodes in waves, and removes the surplus at the end. The operator chooses `maxSurge` (extra nodes, an absolute count or a percentage of the pool) and `maxUnavailable`; the platform must respect the pod capacity of the new nodes while it moves workloads. A planner that replays those waves tells you how many waves an upgrade takes and how many old nodes remain after each one.

Simplified model for one pool:

- The pool starts with `N` old (`v1`) nodes. Node `i` hosts `p_i` pods.
- `S` new (`v2`) nodes are created before wave 1. `S` is an absolute integer or `P%` of `N`, rounded **up**. The effective surge is `max(1, min(S, N))` — the platform always needs at least one node to drain onto.
- Each v2 node holds at most `B` pods. Pods of a drained node must all move to v2 nodes that have room; a node's pods are never split across waves.
- **Wave:** scan old nodes in index order. A node is drained if (a) fewer than `maxUnavailable` nodes have already been drained this wave (when `maxUnavailable = 0` the limit is 1), and (b) its pods fit entirely in the free capacity of the current v2 nodes, placed first-fit in v2 node order. Nodes that do not fit are skipped and stay old. After the wave, one empty v2 node is created for every node drained.
- The upgrade ends when no old nodes remain. It always terminates because an empty v2 node can take any single old node (`p_i <= B`).

## Input

Line 1: `N S B` — old node count, surge setting, pod budget per v2 node (`1 <= N <= 2000`; `S` is an integer `0..N` or `P%` with `1 <= P <= 100`; `1 <= B <= 10^9`).

Line 2: `maxUnavailable` (`0 <= maxUnavailable <= N`).

Line 3: `p_1 ... p_N` (`0 <= p_i <= B`).

## Output

Line 1: `SURGE <effective surge>`.

Line 2: `WAVES <number of waves>`.

Then one line per wave, `<old remaining> <v2 nodes>` after that wave.

## Sample
Input:
```text
4 1 10
1
4 6 3 7
```

Output:
```text
SURGE 1
WAVES 4
3 2
2 3
1 4
0 5
```

## Notes

- Normalise the surge first: `50%` of 3 nodes rounds up to 2; a surge of 0 is raised to 1 and a surge above `N` is capped at `N`.
- Track free capacity per v2 node, not a single total: a node's pods must fit without being split, so first-fit order decides whether a later node still fits this wave.
- O(waves x N x v2) is fine for `N <= 2000`; the wave count is at most `N`.
