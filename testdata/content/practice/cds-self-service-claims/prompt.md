# Self-Service Claims: Quota, TTL and Expiry Accounting

Self-service infrastructure lets a team claim a database or environment from an API instead of a
ticket. The platform enforces two guardrails behind the interface: each team has a quota per
resource kind, and every claim has a time-to-live so abandoned sandboxes free their quota instead of
accumulating forever.

## Task

Line 1: space-separated quotas `<kind>=<limit>` (limit is the maximum total cost a team may have
alive at once for that kind). Line 2: `now` (integer minute). Line 3: N. Next N lines:
`<id> <team> <kind> <cost> <ttl> <created>` in arrival order.
A claim is alive at `now` when `created + ttl > now`. Process claims in order:
- `<id> EXPIRED` if the claim is not alive at `now` (its quota is not consumed).
- `<id> DENIED quota <kind> limit <L> used <u>` if adding its cost to the team's alive usage for
  that kind would exceed the kind's limit (L is the limit, u the usage before this claim; a claim
  with no declared limit is denied).
- otherwise `<id> PROVISIONED expires_at <created+ttl>` and its cost is added to usage.
After all claims print, for each (team, kind) with usage > 0 sorted by team then kind:
`USAGE <team> <kind> <used>/<limit>`.

## Input

1..10 quotas, 0 <= limit <= 10^6. 0 <= now <= 10^9. 1 <= N <= 2000. 1 <= cost <= 1000,
1 <= ttl <= 10^6, 0 <= created <= 10^9.

## Output

One line per claim in input order, then the USAGE lines. Single final newline, no blank lines.

## Sample

Input:
```text
db=2 bucket=1
100
5
c1 red db 1 50 80
c2 blue db 1 50 80
c3 red db 1 500 80
c4 red bucket 1 50 60
c5 red bucket 1 50 90
```

Output:
```text
c1 PROVISIONED expires_at 130
c2 PROVISIONED expires_at 130
c3 PROVISIONED expires_at 580
c4 PROVISIONED expires_at 110
c5 DENIED quota bucket limit 1 used 1
USAGE blue db 1/2
USAGE red bucket 1/1
USAGE red db 2/2
```

## Notes

A claim created in the past still counts if `created + ttl > now`.
Quota is per team AND per kind.
