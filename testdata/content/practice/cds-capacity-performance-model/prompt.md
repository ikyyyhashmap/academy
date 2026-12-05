# Capacity Model: Saturation Point and Headroom Forecast

A load test ramps traffic until latency or errors breach the service objective; the last clean
step is the saturation point of the current cluster. Capacity planning turns that into a
per-cluster effective capacity at a target utilisation, a headroom forecast against traffic growth,
and the number of servers needed before the forecast peak exceeds it.

## Task

Line 1: `slo_p99_ms max_err_pct`. Line 2: K. Next K lines: `rps p99_ms err_pct` in increasing rps
order (the load test ramp on the current cluster). Then `servers target_util_pct`, then
`peak_rps_today growth_rps_per_week horizon_weeks`. Compute:
1. `saturation_rps S`: the rps of the last consecutive step from the start whose `p99_ms <= slo_p99_ms`
   and `err_pct <= max_err_pct`. 0 if the first step already fails.
2. `effective_capacity_rps E = floor(S * target_util_pct / 100)`.
3. `headroom_rps max(E - peak_rps_today, 0)`.
4. `weeks_to_saturation`: 0 if `peak_rps_today > E`; `beyond-horizon` if growth <= 0 or the
   first week `w >= 0` with `peak + w*growth > E` is `> horizon_weeks`; otherwise that `w`.
5. `servers_needed N`: the smallest integer such that `N` servers keep the peak in the saturation
   week (`peak + w*growth`, with `w = horizon_weeks` when beyond the horizon) at or below target:
   `N = ceil(peak_w * servers * 100 / (S * target_util_pct))`.
6. `verdict OVER_CAPACITY` if `peak_rps_today > E`, else `verdict OK`.
If S is 0, print `saturation_rps 0`, `effective_capacity_rps 0`, `headroom_rps 0`,
`weeks_to_saturation 0`, `servers_needed unknown`, `verdict OVER_CAPACITY`.

## Input

2 <= K <= 100. 1 <= slo_p99_ms <= 10000, 0 <= max_err_pct <= 100, 1 <= servers <= 10000,
1 <= target_util_pct <= 100, 0 <= rps <= 10^6, -10^6 <= growth_rps_per_week <= 10^6,
0 <= horizon_weeks <= 520, 0 <= peak_rps_today <= 10^7. Times are integers.

## Output

Six lines as specified, in order. All arithmetic is integer; print no decimals.

## Sample

Input:
```text
400 1
5
100 120 0
200 180 0
400 250 0
600 380 1
800 720 6
10 60
3000 250 12
```

Output:
```text
saturation_rps 600
effective_capacity_rps 360
headroom_rps 0
weeks_to_saturation 0
servers_needed 84
verdict OVER_CAPACITY
```

## Notes

Growth may be negative (traffic shrinking); then the saturation week is beyond the horizon.
Use ceiling division with integers, never floats.
