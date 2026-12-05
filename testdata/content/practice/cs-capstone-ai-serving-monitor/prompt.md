# Serving Monitor: Drift, Threshold Sweep and Cost Envelope

A deployed classifier needs monitoring in three dimensions: whether the **input distribution has drifted** from the reference data it was validated on, what **precision/recall** it delivers at the confidence threshold you ship with, and how those numbers move if you raise the threshold to cut manual review cost. This drill computes all three from a prediction log using exact rational arithmetic — the same math that feeds a model-monitoring dashboard.

## Task

You are given a reference histogram of model confidence over `B` equal-width bins, a stream of `N` scored predictions, and a list of candidate thresholds.

1. **Drift**: bin each prediction's confidence into `B` bins (bin `i` covers scores `s` with `s*B/101` floor-divided landing in `i`; bin index `min(s*B // 101, B-1)`, scores are 0..100). Compute the **total variation distance** between the current bin distribution and the reference distribution:
   `TV = 100 * sum_i |cur_i/N - ref_i/R|` where `R = sum(ref)`. Report `TV` as a reduced fraction. If `TV > 20` (strict), append `ALERT`, else `OK`.
2. **Threshold sweep**: for each threshold `t` (in the order given): take the rows with `confidence >= t` (the predictions you auto-accept). Print the count accepted, **precision** = correct / accepted, and **recall** = correct-accepted / (rows with `label == 1`). Fractions reduced; `0/1` when a denominator is zero.

## Input

Line 1: `N B`. Line 2: `B` integers (reference counts). Then `N` lines:

```text
N B
r_1 ... r_B
<confidence 0..100> <label 0|1> <correct 0|1>
...
t_1,t_2,...,t_k
```

The last line is a comma-separated list of integer thresholds.

Constraints: `1 <= N <= 10^5`, `2 <= B <= 20`, `1 <= k <= 50`, `0 <= t <= 100`, `0 <= r_i <= 10^6`.

## Output

Line 1: `TV <num>/<den> <ALERT|OK>`.
Then one line per threshold: `T <t> <accepted> <prec_num>/<prec_den> <rec_num>/<rec_den>`.

## Sample

Input:
```text
6 4
10 10 10 10
90 1 1
80 1 1
70 0 0
95 1 0
60 1 0
85 1 1
50,80,95
```

Output:
```text
TV 100/1 ALERT
T 50 6 1/2 3/5
T 80 4 3/4 3/5
T 95 1 0/1 0/1
```

## Notes

- Use exact fractions (`fractions.Fraction` in Python; reduce with gcd in C++/Go). Floating point drift sums accumulate rounding error at the 20% boundary.
- Precision here is "accepted and correct / accepted"; recall is "accepted and correct / all ground-truth positives". Raising the threshold trades recall for precision — the sweep shows that directly.
- O(N + k*N) is expected: a sort by confidence plus a sweep lets you get O(N log N + k) instead — a worthwhile improvement at N = 10^5 with k = 50.
- TV distance is a symmetric, bounded drift signal; a production monitor would typically use PSI or KL divergence, which agree on "far" but differ in the tail.
