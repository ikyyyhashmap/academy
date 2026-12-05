# MTTD, MTTR and Patch Latency from an Incident Register

Board reporting depends on a small set of outcome metrics: mean time to detect (MTTD), mean time to respond and recover (MTTR), patch latency and control coverage. The SOC computes them from the incident register, where each incident records when it started, was detected, was contained and was closed, and each vulnerability records when it was published and when the patch landed.

## Task

Line 1: `N`, then `N` incidents `id|started|detected|contained|closed|detected_by` with timestamps in hours since the epoch (integers). `detected_by` is `internal` or `external`.

Line `N+2`: `K`, then `K` vulnerabilities `id|published|patched`.

Print:

1. `MTTD x.xx` mean of `detected - started` over all incidents, 2 decimals, round half up.
2. `MTTR x.xx` mean of `closed - detected` over all incidents, same format.
3. `CONTAINMENT x.xx` mean of `contained - detected`.
4. `EXTERNAL-DETECT n` count of incidents detected externally.
5. `PATCH-LATENCY x.xx` mean of `patched - published`, 2 decimals.
6. `SLA-BREACHES n` number of vulnerabilities with `patched - published > 72`.
7. For each incident with `detected - started > 24`, print `SLOW id hours`.

## Input

As described.

```text
2
I-1|0|10|12|20|internal
I-2|100|130|135|160|external
1
V-1|0|80
```

Constraints: `1 <= N, K <= 5000`, all timestamps non-negative integers `<= 10^6`.

## Output

Lines as described. Print every mean with exactly 2 decimals, rounded half up. Single spaces.

## Sample
Input:
```text
2
I-1|0|10|12|20|internal
I-2|100|130|135|160|external
1
V-1|0|80
```

Output:
```text
MTTD 20.00
MTTR 20.00
CONTAINMENT 3.50
EXTERNAL-DETECT 1
PATCH-LATENCY 80.00
SLA-BREACHES 1
SLOW I-2 30
```
