# Sliding-Window Auth Log Anomaly Detector

Implement a brute-force detection rule over authentication logs.

## Input Format
- Line 1: Three integers `N W K` (`1 <= N <= 100000`, `0 <= W <= 86400`, `1 <= K <= N`)
  - `N`: number of log events
  - `W`: sliding window size in seconds (inclusive: `t_end - t_start <= W`)
  - `K`: minimum number of `FAIL` events to trigger an alert
- Next `N` lines: `<timestamp_sec> <src_ip> <status>` where `status` is `OK` or `FAIL`. Events may arrive out of chronological order.

## Output Format
- Output the unique `src_ip` addresses that had at least `K` `FAIL` events within any `W`-second window, sorted lexicographically, one per line.
- If no IP triggers the rule, output `NONE`.

## Example
**Input**
```
5 10 3
100 10.0.0.5 FAIL
104 10.0.0.5 FAIL
106 10.0.0.9 OK
110 10.0.0.5 FAIL
112 10.0.0.9 FAIL
```
**Output**
```
10.0.0.5
```
