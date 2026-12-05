# Responsible-AI Release Gate: Slice Metrics and Fairness Gaps

An aggregate accuracy number hides the failures that matter. Before a model ships, the responsible-AI review evaluates it **per slice** (age group, region, language, device class) and applies explicit gates: every slice must have enough evaluated examples, every slice must clear a minimum recall, and the gap between the best and worst slice must be bounded. This drill implements that gate with exact arithmetic so a boundary case cannot be rounded into a pass.

## Task

Each slice has a confusion matrix: `TP FP FN TN`. Three thresholds are given: `min_support`, `max_gap_pct`, and `min_recall` as a fraction `min_recall_num/min_recall_den`.

For each slice compute:
- `support = TP + FN`, `recall = TP / support` (`n/a` if support is 0), `FPR = FP / (FP + TN)` (`0/1` if the denominator is 0).
- status: `LOW_SUPPORT` if `support < min_support`; else `LOW_RECALL` if `recall < min_recall` (exact rational comparison); else `OK`.

Then:
- **GAP** = max recall − min recall over slices whose status is not `LOW_SUPPORT` and whose recall is defined (`0/1` if fewer than two such slices).
- **OVERALL** recall = sum(TP) / (sum(TP) + sum(FN)) over all slices (`0/1` if the denominator is 0).
- **VERDICT**: `SHIP` only if no slice has a failing status **and** `GAP * 100 <= max_gap_pct`; otherwise `BLOCK`.

All fractions are printed in lowest terms.

## Input

Line 1: `N`. Then `N` lines `<name> <TP> <FP> <FN> <TN>`. Last line: `<min_support> <max_gap_pct> <min_recall_num> <min_recall_den>`.

```text
N
<name> <TP> <FP> <FN> <TN>
...
<min_support> <max_gap_pct> <min_recall_num> <min_recall_den>
```

Constraints: `1 <= N <= 1000`, `0 <= TP,FP,FN,TN <= 10^6`, `1 <= min_support <= 10^6`, `0 <= max_gap_pct <= 100`, `0 <= min_recall_num <= min_recall_den`, `1 <= min_recall_den <= 1000`.

## Output

`N` lines `SLICE <name> <recall> <fpr> <status>` in input order, then:

```text
GAP <fraction>
OVERALL <fraction>
VERDICT SHIP|BLOCK
```

`<recall>` is `num/den` or `n/a`. Fractions reduced.

## Sample

Input:
```text
3
adult 90 10 10 90
senior 7 2 3 18
teen 40 5 10 45
20 10 4 5
```

Output:
```text
SLICE adult 9/10 1/10 OK
SLICE senior 7/10 1/10 LOW_SUPPORT
SLICE teen 4/5 1/10 OK
GAP 1/10
OVERALL 137/160
VERDICT BLOCK
```

## Notes

- Use exact fractions (`fractions.Fraction`; gcd reduction in C++/Go). A float `0.7999999` would turn a borderline `LOW_RECALL` into `OK`.
- `LOW_SUPPORT` slices are excluded from the GAP: a slice with three examples can show a huge gap that is only noise. That is why the sample GAP is computed from `adult` and `teen` only.
- In the sample the overall recall looks healthy (`137/160 ≈ 0.86`) yet the verdict is BLOCK because `senior` has support 10 < 20. A model card that reported only the aggregate would have shipped it.
- O(N) plus fraction arithmetic; reduce after every operation to keep numbers small.
