# Progressive Delivery Step Controller with Abort

A canary rollout controller shifts traffic to the new version in fixed steps. After each shift it
waits for a metrics report from real traffic; a report with too few requests is not evidence, a
report that breaches the error or latency budget aborts the release and sends all traffic back to
the previous version, and only a clean report unlocks the next step.

## Task

Line 1: the step weights, comma separated, strictly increasing, 1 <= w <= 100 (the last one is 100).
Line 2: `max_err_pct max_p99_ms min_requests`. The release starts at the first step with no report yet.
Process each event in order:
- `report err_pct p99_ms requests`: if `requests < min_requests` print `HOLD` (state unchanged);
  else if `err_pct > max_err_pct` or `p99_ms > max_p99_ms` print `ROLLED BACK at <w>%`, stop
  processing and print `FINAL weight=0 state=ROLLED_BACK`; else print `PASS at <w>%` and mark the
  current step as passed.
- `shift`: if the current step has no passing report print `BLOCKED no passing report`; else if the
  current step is the last print `BLOCKED at final step`; else print `SHIFT <old>-><new>` and move
  to the next step (passed flag cleared).
After all events (if not rolled back) print `FINAL weight=<w> state=COMPLETE` when the last step is
current and passed, otherwise `FINAL weight=<w> state=CANARY`.

## Input

Line 1: 2..10 integers. Line 2: integers, `0 <= max_err_pct <= 100`, `1 <= max_p99_ms <= 10000`,
`1 <= min_requests <= 10^6`. Then 0..1000 events as described.

## Output

One line per event that produces output, then the FINAL line. No other text. Single final newline.

## Sample

Input:
```text
5,25,50,100
2 800 1000
report 1 420 1500
shift
report 0 500 900
shift
report 3 600 2000
```

Output:
```text
PASS at 5%
SHIFT 5->25
HOLD
BLOCKED no passing report
ROLLED BACK at 25%
FINAL weight=0 state=ROLLED_BACK
```

## Notes

A report with too few requests never passes and never rolls back.
A `shift` without a passing report is blocked but the rollout continues.
