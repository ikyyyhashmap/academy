# Deployment Rolling Update Simulator

During a rollout the Deployment controller repeatedly (1) creates as many new pods as the surge budget allows, then (2) deletes old pods while staying above the availability floor, then sleeps. SREs reason about this loop to answer "how many pods of each version run at each step, and how long until the rollout finishes".

The controller works in steps. State is `(old, new)`.

- **Scale up:** create `min(replicas - new, replicas + maxSurge - (old + new))` new pods (never negative).
- **Scale down:** delete `min(old, (old + new) - (replicas - maxUnavailable))` old pods (never negative).

Starting from `(replicas, 0)`, apply scale-up then scale-down to form one step, and print the state after each step until `(0, replicas)` is reached.

## Input

A single line: `replicas maxSurge maxUnavailable` with `1 <= replicas <= 60`, `0 <= maxSurge, maxUnavailable <= 60`.

## Output

If `maxSurge = 0` and `maxUnavailable = 0` the rollout can never progress: print the single line `STUCK`.

Otherwise print one line per step, `old new` separated by one space, ending with the final line `0 <replicas>`. The final line counts as a step line only if a step produced it; otherwise it is printed once the state is already `(0, replicas)`.

## Sample
Input:
```text
5 1 1
```

Output:
```text
3 1
1 3
0 5
```

## Notes

- Simulate; do not look for a closed form. Clamp both phase deltas at zero so a zero surge or zero unavailable budget cannot produce negative pod counts.
- With `maxSurge = 0` no new pod may be created until an old one is gone, so old pods are removed first and the total stays at `replicas`.
- Each step moves at least one pod, so at most `replicas` lines are printed; O(replicas).
