# Audit Findings Overdue and Exception Tracker

An internal audit produces findings with a remediation due date. The GRC team reviews the register every week: findings still open past their due date without a valid risk exception are escalated, closed findings are checked against their due date, and everything else is reported as open work. Producing this report by hand from a spreadsheet is error prone, so the register is processed as text.

## Task

Line 1: `today=YYYY-MM-DD`.
Line 2: `N`.
Next `N` lines: `id|severity|opened|due|closed|exception`, where `closed` is a date or `-` while the finding is open, and `exception` is the date a risk acceptance expires on, or `-`.

Classify each finding:

- `OVERDUE`: open, `exception` is `-`, and `due < today`.
- `EXCEPTION`: open with an exception date that is `>= today`.
- `EXPIRED`: open with an exception date that is `< today`. Treat it as overdue for the days count.
- `CLOSED-LATE`: closed and `closed > due`.
- `CLOSED-ONTIME`: closed and `closed <= due`.
- `OPEN`: open, not overdue, no exception (due date not yet passed).

Print `OVERDUE` and `EXPIRED` findings sorted by severity rank (critical, high, medium, low), then by days overdue descending, then by id, as `id severity days` where days is `(today - due).days`.

Then print in this order, one per line: `CLOSED-LATE n`, `CLOSED-ONTIME n`, `EXCEPTION n`, `OPEN n`.

## Input

As described. All dates are valid ISO dates.

```text
today=2026-03-10
3
F-1|high|2026-01-05|2026-03-01|-|-
F-2|low|2026-01-05|2026-04-01|-|-
F-3|critical|2026-01-05|2026-02-01|2026-02-20|-
```

Constraints: `1 <= N <= 1000`. Ids unique.

## Output

Lines as described. Single spaces.

## Sample
Input:
```text
today=2026-03-10
3
F-1|high|2026-01-05|2026-03-01|-|-
F-2|low|2026-01-05|2026-04-01|-|-
F-3|critical|2026-01-05|2026-02-01|2026-02-20|-
```

Output:
```text
F-1 high 9
CLOSED-LATE 1
CLOSED-ONTIME 0
EXCEPTION 0
OPEN 1
```
