# Incident Command Timeline Audit

Incident command is a process with observable artefacts: when the commander took the role, when
severity was declared, whether stakeholders were updated on the agreed cadence, and whether the
commander was also the one typing the fix. An incident review tool replays the timeline and checks it
against the response standard so the debrief starts from facts.

## Task

Line 1: `detect_min ic_sla_min cadence_min`. Then chronological events `t kind [args]`:
`ic <name>`, `ops <name>`, `sev <n>`, `update`, `comms`, `mitigated`, `resolved`; unknown kinds
(e.g. `page`) are ignored. Print:
1. `time_to_ic <first ic time - detect>` or `time_to_ic MISSING`.
2. `time_to_mitigation <mitigated - detect>` or `MISSING`.
3. `severity <highest sev>` or `UNDECLARED`.
4. `updates <number of update/comms events at or before mitigation>` (all if never mitigated).
5. `max_gap <g>` where gaps are measured from detect to the first update and between consecutive
   updates, only up to mitigation; `0` if there are none.
6. `violations <n>` then `- <violation>` lines in chronological order of detection:
   - `ic_sla_breached`: first `ic` time - detect > ic_sla_min.
   - `role_conflict <name> at <t>`: an `ic` event naming the current ops, or an `ops` event naming
     the current ic.
   - `severity_after_mitigation at <t>`: `sev` after mitigation.
   - `severity_undeclared_at_mitigation`: mitigation with no prior `sev`.
   - `uncoordinated_update at <t>` / `uncoordinated_comms at <t>`: such an event before any `ic`.
   - `resolved_before_mitigation`: `resolved` before mitigation.
   - `cadence_gap at <t> gap <g>`: a gap (as in item 5) larger than cadence_min, one per gap.
   - `no_update_before_mitigation`: no update before mitigation and mitigation - detect > cadence_min.
   Violations 1-6 are appended as the timeline is scanned; cadence ones after the scan.

## Input

Line 1: integers, `0 <= detect_min <= 10^6`. Then 1..2000 events with `0 <= t <= 10^7` (not
necessarily sorted; process in input order), names are [a-z]+, `1 <= sev <= 5`.

## Output

Lines 1-6 in order, followed by one `- ` line per violation. Single final newline.

## Sample

Input:
```text
100 15 30
90 page oncall
110 ic dana
120 sev 2
130 ops lee
140 update
180 update
200 comms
215 update
230 mitigated
300 resolved
```

Output:
```text
time_to_ic 10
time_to_mitigation 130
severity 2
updates 4
max_gap 40
violations 2
- cadence_gap at 140 gap 40
- cadence_gap at 180 gap 40
```

## Notes

"Current ic" starts as none and changes with every `ic` event; `ops` likewise.
The first `ic` event sets time_to_ic even if a later one reassigns the role.
