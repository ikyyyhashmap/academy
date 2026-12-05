# Postmortem Evidence Timeline and Action-Item Audit

A postmortem reconstructs what happened from evidence, not from memory. Timeline entries come
from deploy logs, config history, alert systems and chat; contributing factors are the changes that
landed shortly before the first alert, and action items only count when each one has an owner and a
due date and describes a change to the system rather than a criticism of a person.

## Task

Line 1: N (0 <= N <= 500). Next N lines: `<HH:MM> <source> <message>` (message = rest of line).
Then integer K (0 <= K <= 200), then K action items `<id> <owner> <due> <status> [text...]`
(`-` = unowned / undated, status `open` or `done`). Sort timeline by time (stable). An entry whose
message starts with `alert` (case-insensitive) is an alert; `mitigat` is a mitigation; `change` is a
change. Print:
1. `detected_at <HH:MM>` (first alert) or `detected_at never`.
2. `mitigated_at <HH:MM>` (first mitigation) or `mitigated_at never`.
3. `impact_minutes <m>`: first alert to first mitigation; if there is an alert but no mitigation,
   to the last timeline event; 0 if no alert.
4. `changes_before_alert <c>`: changes with `0 <= first_alert - change_time <= 60` minutes.
5. `SUSPECT <HH:MM> <source> <rest>` for each such change in time order, where `<rest>` is the
   message without its first word.
6. `actions <K> open <o> unowned <u> undated <d>`.
7. `blamey_action_items <b>` then `BLAME <id>` for each action whose text (lower-cased) contains
   `should have`, `careless` or `forgot`, in input order.

## Input

Times are valid `HH:MM`. Ids, owners, dates and statuses are tokens without spaces; text may
contain spaces. Lines are at most 300 characters.

## Output

The lines above in order, no blank lines, single final newline. Print times as `HH:MM`.

## Sample

Input:
```text
8
00:10 deploy deploy-v42
00:40 config CHANGE payment-db-pool=5
01:05 prom ALERT high_error_rate
01:20 chat page-oncall
01:35 chat ic-assigned
02:05 chat MITIGATE traffic-shifted
02:10 chat customer-update
03:00 chat resolved
2
AI-1 pay-team 2026-02-01 done
AI-2 - 2026-02-10 open be more careful next time
```

Output:
```text
detected_at 01:05
mitigated_at 02:05
impact_minutes 60
changes_before_alert 1
SUSPECT 00:40 config payment-db-pool=5
actions 2 open 1 unowned 1 undated 0
blamey_action_items 0
```

## Notes

Only the first word decides the kind; compare it lower-cased.
For "never" cases still print all seven groups (empty lists print no extra lines).
