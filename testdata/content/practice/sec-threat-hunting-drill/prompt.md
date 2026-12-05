# ATT&CK Coverage Gap Analysis for a Hunt Plan

A threat hunter starts from a hypothesis derived from adversary behaviour: which MITRE ATT&CK techniques does our telemetry actually cover? The team maps each detection rule to the techniques it can observe and each log source to the techniques it can supply data for. A technique is only "detectable" when at least one enabled detection covers it; a technique with data but no detection is a hunt candidate; a technique with neither is a blind spot.

## Task

Line 1: `N`, then `N` detection rules `rule|status|techniques` where status is `enabled` or `disabled` and techniques is a comma-separated list of technique ids (e.g. `T1059,T1053`).
Line `N+2`: `M`, then `M` log sources `source|techniques`.
Line `N+M+3`: `K`, then `K` lines each with one technique id from the intelligence report the hunt is based on.

For each intelligence technique in the order given, print one line `technique verdict`:

- `DETECTED`: at least one enabled detection covers it.
- `HUNT`: not detected, but at least one log source supplies data for it.
- `BLIND`: neither.

Then print `SUMMARY detected d hunt h blind b`.

## Input

As described. Technique ids match `T` followed by four digits, with an optional `.NNN` suffix.

```text
1
r1|enabled|T1059
1
sysmon|T1059,T1055
1
T1055
```

Constraints: `1 <= N, M, K <= 500`. Ids contain no spaces.

## Output

`K + 1` lines as described, single spaces.

## Sample
Input:
```text
1
r1|enabled|T1059
1
sysmon|T1059,T1055
1
T1055
```

Output:
```text
T1055 HUNT
SUMMARY detected 0 hunt 1 blind 0
```
