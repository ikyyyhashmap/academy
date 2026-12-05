# Compliance Evidence Collector with Retention Window

Compliance as code means every control in the framework is a check that can be proven from
automatically collected evidence, and evidence has a shelf life: an audit log setting verified a year
ago does not prove the log is still on. A collector maps each control to the audit events or settings
that would prove it, and marks the control PASS, WEAK or FAIL depending on what evidence exists inside
the retention window.

## Task

Line 1: C (1 <= C <= 200). Next C lines: `<id> <check> <arg>` where check is one of:
- `verb` — proven by audit events whose verb equals `arg`.
- `actor` — proven by audit events whose actor equals `arg`.
- `resource` — proven by audit events whose resource equals `arg`.
- `setting` — proven by a `setting` event for key `arg` with value `enabled`.
Then records in any order, processed in input order:
- `retention <days>` — set the retention window (default: infinite if never given).
- `today <day>` — the assessment day (default 0).
- `event <day> <actor> <verb> <resource>` — an audit event; it is evidence for every control whose
  check matches (one event can prove several controls).
- `setting <key> <value> <day>` — evidence only for `setting` controls with that key when value is
  `enabled`.
At the end print, for each control in input order, `<id> <status> evidence=<n>` where `n` is the
number of evidence items with `today - day <= retention`, and status is `PASS` when the control is a
`setting` control with at least one fresh item OR any other control with at least two fresh items,
`WEAK` with exactly one fresh item, `FAIL` with none.

## Input

Days are integers 0 <= day <= 10^6. 1 <= C <= 200, at most 5000 records. Ids, actors, verbs,
resources and keys are tokens without spaces.

## Output

C lines in input order, exactly `<id> <status> evidence=<n>`. Single final newline.

## Sample

Input:
```text
3
C1 verb delete-pod
C2 setting audit-log
C3 actor admin@corp
retention 30
today 100
event 95 admin@corp login console
setting audit-log enabled 90
event 20 admin@corp delete-pod pod-x
event 96 admin@corp delete-pod pod-y
```

Output:
```text
C1 WEAK evidence=1
C2 PASS evidence=1
C3 PASS evidence=2
```

## Notes

`retention` and `today` may appear anywhere; apply the final values at the end.
Evidence older than the retention window counts as absent.
