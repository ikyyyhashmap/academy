# CSPM Finding Prioritisation by Reachable Risk

A cloud security posture management (CSPM) tool dumps hundreds of misconfiguration findings per environment. Raw severity alone does not tell the remediation team what to fix first: an internet-reachable bucket holding restricted data is not the same risk as an internal logging misconfiguration. Posture teams therefore score each finding by exposure, privilege and data class, and drop approved exceptions from the queue.

## Task

Each finding has a base score from its severity: critical 50, high 30, medium 15, low 5.

Add modifiers:

1. `exposed=yes` adds 25.
2. `privileged=yes` adds 20.
3. Data class adds: public 0, internal 5, confidential 10, restricted 20.

Findings whose id appears on the exception line are excluded from the report (but are counted).

Print the remaining findings sorted by score descending, then by id ascending, one per line as `id resource score`. Then print `EXCLUDED n` with the number of excluded findings and `OVER60 n` with the number of remaining findings scoring at least 60.

## Input

Line 1: `exceptions=<ids>`, a comma-separated list of finding ids, or `none`.
Line 2: `N`, the number of findings.
Next `N` lines: `id|resource|severity|exposed|privileged|class`, where exposed and privileged are `yes` or `no`.

```text
exceptions=none
1
f1|bucket-a|high|yes|no|restricted
```

Constraints: `1 <= N <= 10^4`. Ids are unique and contain no spaces or `|`.

## Output

Lines as described, single spaces, no trailing spaces.

## Sample
Input:
```text
exceptions=none
3
f1|bucket-a|high|yes|no|restricted
f2|vm-db|critical|no|yes|confidential
f3|log-group|low|no|no|internal
```

Output:
```text
f2 vm-db 80
f1 bucket-a 75
f3 log-group 10
EXCLUDED 0
OVER60 2
```
