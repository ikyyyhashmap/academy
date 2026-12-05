# Tenant Isolation: Quotas and Cross-Tenant Network Policy

Tenants sharing a cluster are separated by namespace-scoped guardrails: a ResourceQuota per
tenant namespace caps how much a tenant can consume, and NetworkPolicy denies traffic between
namespaces of different tenants unless an explicit allow exists. You write the evaluator a platform
team uses to dry-run what their guardrails would do before applying them.

## Task

Line 1: `N M`. Next N lines: `<ns> <tenant> <quota_cpu>`. Next M lines: `<src_ns> <dst_ns>` — an
explicit NetworkPolicy allow from src to dst. Then integer Q, then Q queries:
- `pod <name> <ns> <cpu>`: if `ns` is unknown print `<name> REJECTED unknown-namespace`; else if
  `used + cpu > quota` print `<name> REJECTED cpu-quota <used>+<cpu>><quota>`; else admit it
  (add cpu to the namespace usage) and print `<name> ADMITTED tenant=<tenant>`.
- `flow <src> <dst>`: if either namespace is unknown print `FLOW <src>-><dst> unknown-namespace`;
  else if the two namespaces belong to different tenants AND there is no allow entry for
  `src -> dst`, print `FLOW <src>-><dst> DENIED cross-tenant`; else `FLOW <src>-><dst> ALLOWED`.
After all queries print for each namespace sorted by name: `QUOTA <ns> cpu=<used>/<quota>`.

## Input

0 <= N <= 500, 0 <= M <= 2000, 1 <= Q <= 5000. 0 <= quota_cpu <= 10^6, 1 <= cpu <= 10^4.
Names are [a-z0-9-]. Usage only ever increases.

## Output

One line per query in input order, then the QUOTA lines. Single final newline, no blank lines.

## Sample

Input:
```text
3 1
shop-a red 4
shop-b blue 2
shared red 8
shop-a shared
4
pod web shop-a 2
pod api shop-b 3
pod side shared 6
flow shop-a shared
flow shop-a shop-b
```

Output:
```text
web ADMITTED tenant=red
api REJECTED cpu-quota 0+3>2
side ADMITTED tenant=red
FLOW shop-a->shared ALLOWED
QUOTA shared cpu=6/8
QUOTA shop-a cpu=2/4
QUOTA shop-b cpu=0/2
```

## Notes

Same-tenant flows are always allowed, even between different namespaces.
Quota is only consumed by admitted pods; rejected pods leave usage unchanged.
