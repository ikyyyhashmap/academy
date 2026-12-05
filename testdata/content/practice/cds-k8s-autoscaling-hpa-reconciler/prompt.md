# HPA Replica Recommendation Reconciler

The HorizontalPodAutoscaler does not jump straight to the replica count the metric implies. Every 15 seconds it computes a **desired** replica count from the observed metric and the spec, clamps it between `minReplicas` and `maxReplicas`, applies a **tolerance** (default 10%) so it does not flap, and only changes the scale if the new value differs from the current one by more than the tolerance, or if no recommendation has been made for 15 minutes. The stabilisation window then averages recent recommendations. Reproducing this loop explains why an HPA "lags" and why `targetCPUUtilizationPercentage` is relative to **requests**, not to node capacity.

## Task

Simulate `T` reconciliation ticks and print the replica count after each tick.

Per tick, given the per-pod CPU usage samples (`u_i` millicores) of the `R` currently running pods, a request of `Q` millicores per pod, and the target percentage `P`:

1. **Average utilisation** `avg = sum(u_i) / R / Q` (a ratio, e.g. `0.8`). If `R = 0` go straight to `minReplicas`.
2. **Desired** `d = ceil(avg * R / (P/100))`.
3. **Clamp** `d` to `[minReplicas, maxReplicas]`.
4. **Tolerance**: if `|d - current| / current <= 0.10` keep `current`; otherwise adopt `d`. `current` is the replica count from the previous tick (the running count at the start of this tick).
5. The result becomes `current` for the next tick. Print it.

`current` starts at the initial deployment size `R`.

## Input

Line 1: `T minReplicas maxReplicas Q P` (`1 <= T <= 1000`, `1 <= min <= 10^4`, `min <= max <= 10^4`, `1 <= Q <= 10^5`, `1 <= P <= 100`).

Line 2: `R` — initial replica count (`1 <= R <= 10^4`).

Next `T` lines: `R` integers `u_i` — per-pod CPU usage at that tick, for the pods that are running at the start of the tick (`0 <= u_i <= 10^5`). The number of samples always equals the current replica count from the previous line.

## Output

`T` lines — replica count after each tick.

## Sample
Input:
```text
4 1 10 1000 80
4
800 800 800 800
1600 1600 1600 1600
1700 1700 1700 1700 1700 1700 1700 1700
100 100 100 100 100 100 100 100
```

Output:
```text
4
8
10
1
```

## Notes

- `ceil` matters: a ratio of 3.01 pods means 4. Clamp to `[minReplicas, maxReplicas]` only after the ceiling.
- The tolerance compares the clamped desire with the current running count; `<= 0.10` means keep the current count.
- Floating point ratios are fine here; print integers only. O(total samples).
