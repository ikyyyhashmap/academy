# SLO Multi-Window Error Budget Burn Alerting

Implement a Google SRE multi-window, multi-burn-rate alert evaluator.

## Input Format
- Line 1: `slo_target` (float percentage, e.g. `99.9`)
- Line 2: `short_total short_failed` (integers, `1 <= short_total <= 10^9`, `0 <= short_failed <= short_total`)
- Line 3: `long_total long_failed` (integers, `1 <= long_total <= 10^9`, `0 <= long_failed <= long_total`)

## Burn Rate & Alert Rules
- `error_budget = 1.0 - (slo_target / 100.0)`
- `burn_rate = (failed / total) / error_budget`
- Emit `PAGE` if `short_burn >= 14.4` **and** `long_burn >= 14.4`.
- Else emit `TICKET` if `short_burn >= 6.0` **and** `long_burn >= 6.0`.
- Else emit `OK`.

## Output Format
Single line: `<STATUS> <short_burn:.2f> <long_burn:.2f>`

## Example
**Input**
```
99.9
10000 150
120000 1800
```
**Output**
```
PAGE 15.00 15.00
```
