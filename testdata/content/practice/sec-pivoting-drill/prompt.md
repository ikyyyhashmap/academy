# Tunnel Route Selection with Bandwidth and Latency Constraints

During a red team engagement the operator reaches a segmented network through a sequence of compromised hosts: a SOCKS proxy on the first hop, a reverse port forward through the second, a ligolo-ng tunnel to a third. Each hop has a latency and a maximum throughput. A chain of tunnels is as slow as its slowest hop and as narrow as its narrowest. The operator picks the chain that meets the mission's bandwidth requirement with the lowest end-to-end latency.

## Task

Read `N` nodes and `M` directed hops `a b latency_ms bandwidth_kbps`. Then `S T B`: start, target, required bandwidth in kbps.

A chain is valid only if every hop on it has `bandwidth_kbps >= B`. Among valid chains from `S` to `T`, find the one with minimum total latency. Ties are broken by the lexicographically smallest node sequence.

Print:

1. `LATENCY l` (total latency) or `LATENCY unreachable`.
2. `PATH a b c`, or `PATH -`.
3. `BOTTLENECK k`, the minimum bandwidth along the chosen path (or `-`).
4. `HOPS h`, the number of hops (edges).

## Input

Line 1: `N M`.
Next `M` lines: hops.
Line `M+2`: `S T B`.

```text
4 4
edge core 10 1000
core db 20 500
edge db 60 5000
core db 5 100
edge db 500
```

Constraints: `1 <= N <= 2000`, `0 <= M <= 20000`, `1 <= latency <= 1000`, `1 <= bandwidth <= 10^6`. Nodes are single words. Self-loops in the input are ignored.

## Output

Four lines as described.

## Notes

- Filter edges by `bandwidth >= B` first, then run Dijkstra with `(latency, path)` tie-breaking. O((N + M) log N) is expected.

## Sample
Input:
```text
4 4
edge core 10 1000
core db 20 500
edge db 60 5000
core db 5 100
edge db 500
```

Output:
```text
LATENCY 30
PATH edge core db
BOTTLENECK 500
HOPS 2
```
