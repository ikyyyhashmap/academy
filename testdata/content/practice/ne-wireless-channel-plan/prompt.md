# Wi-Fi Channel Plan: Co-Channel & Adjacent-Channel Conflict Minimizer

In high-density Wi-Fi, APs that hear each other on the same channel share airtime (co-channel contention),
while APs on adjacent, partially overlapping channels interfere destructively. A channel plan assigns each AP
one channel so that the weighted interference between nearby APs is minimised. This is a graph colouring
problem with soft costs — the planner used behind every serious 2.4/5 GHz deployment.

## Task
1. N APs and K channels (channel ids `0..K-1`). M conflict pairs `u v w`: APs u and v are neighbours with
   weight w (how much they hear each other).
2. Assign every AP a channel c so that the total cost is minimal:
   * Same channel (co-channel) costs `w` (airtime sharing).
   * Adjacent channel (|c_u - c_v| == 1) costs `2*w` (worse than co-channel: no CSMA protection).
   * Different, non-adjacent channel costs 0.
3. Print the minimal total cost. Then the assignment: `c_0 c_1 ... c_{N-1}` choosing the lexicographically
   smallest assignment among those with minimal cost.

## Input
First line `N K M` (1 <= N <= 12, 1 <= K <= 5, 0 <= M <= N*(N-1)/2). Then M lines `u v w` (0 <= u < v <= N-1,
1 <= w <= 100). No duplicate pairs.

## Output
Line 1: `cost <minimal total cost>`.
Line 2: `channels` followed by N integers — the channel of AP 0, AP 1, ..., space separated.
No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
4 3 4
0 1 10
1 2 10
2 3 10
0 3 1
```
Output:
```text
cost 0
channels 0 2 0 2
```

## Notes
N <= 12 and K <= 5 gives at most 5^12 assignments — too many for brute force in Python within the time
limit, but the cost is a sum over edges, so assignment AP i only interacts with already-assigned APs.
Use DFS over APs in order with branch-and-bound (prune when the partial cost >= best) and keep the
lexicographically smallest optimum by trying channels in ascending order and only replacing the best on a
strict improvement. O(K^N) worst case, pruned heavily in practice.
