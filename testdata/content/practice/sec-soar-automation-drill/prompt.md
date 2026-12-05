# SOAR Playbook Enrichment and Approval Gate

A security orchestration, automation and response (SOAR) platform runs playbooks on alerts: enrich the indicator, look up the asset owner, score the case, and decide whether an automated containment action may run or must wait for a human approval. Automating the wrong action on the wrong host is worse than no automation, so the decision logic is deterministic and auditable.

## Task

Read alerts as `id|type|value|asset_criticality|indicator_hits` where type is `ip`, `domain` or `hash`, criticality is `low`, `medium`, `high` or `critical`, and `indicator_hits` is an integer count of threat-intelligence matches.

Compute a case score:

- type: `ip` 10, `domain` 20, `hash` 30.
- criticality: low 0, medium 10, high 25, critical 40.
- `indicator_hits * 10`.

Decide the action:

1. score `>= 80` on a `critical` asset: `ISOLATE` and the action requires approval (`NEEDS-APPROVAL`).
2. score `>= 80` on any other asset: `ISOLATE`, runs automatically (`AUTO`).
3. score `>= 40`: `BLOCK-IOC`, `AUTO`.
4. otherwise: `CLOSE`, `AUTO`.

Every `hash` case also requires approval regardless of score, because blocking a hash can break a business application; such a case keeps its action but its mode is `NEEDS-APPROVAL`.

Print each case in input order as `id score action mode`. Then print `AUTO n` and `NEEDS-APPROVAL n` with the counts of each mode.

## Input

Line 1: `N`.
Next `N` lines: one alert each.

```text
2
A-1|ip|10.0.0.5|high|4
A-2|hash|abcdef|low|0
```

Constraints: `1 <= N <= 10^4`, `0 <= indicator_hits <= 50`. The `value` field is not used by the score.

## Output

`N + 2` lines as described, single spaces.

## Sample
Input:
```text
2
A-1|ip|10.0.0.5|high|4
A-2|hash|abcdef|low|0
```

Output:
```text
A-1 75 BLOCK-IOC AUTO
A-2 30 CLOSE NEEDS-APPROVAL
AUTO 1
NEEDS-APPROVAL 1
```
