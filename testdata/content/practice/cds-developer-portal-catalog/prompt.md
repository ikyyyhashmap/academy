# Service Catalog Scorecard with Dependency Reach

A service catalog is only useful when its metadata is trustworthy. Each service records an owner,
a criticality tier, its dependencies and which operational artefacts exist (runbook, on-call rota,
SLO). Scorecards turn that into a per-service number and flag the services that are critical but
missing the basics — including those that depend on a dependency nobody has registered.

## Task

Line 1: N (1 <= N <= 2000). Next N lines:
`<name> <owner> <tier> <deps> [flags...]` where `deps` is a comma list or `-` and flags are any of
`runbook oncall slo`. The dependency graph is acyclic. A service "depends on a dangling dependency"
if any dependency is not in the catalog, or (transitively) any dependency does so. `depth` of a
service is 0 if it has no dependencies (a missing dependency counts as depth 0 and is not
traversed), else 1 + max(depth of its dependencies).
Print one line per service sorted by name:
`<name> score=<s> tier=<tier> depth=<d> missing=<list>` where score starts at 100 and
`-25` if owner does not start with `team-` (missing `owner`), `-20` without `runbook` (missing
`runbook`), `-20` without `oncall` (missing `oncall`), `-25` if tier is `critical` and no `slo`
(missing `slo`), `-10` if it depends on a dangling dependency (missing `deps`). Score is floored at
0. `missing` lists the failed checks in the order owner, runbook, oncall, slo, deps joined by commas,
or `none`.

## Input

Names, owners and tiers are [a-z0-9-] up to 32 chars; tier is `critical`, `tier1`, `tier2` or
`tier3`. At most 20 dependencies per service.

## Output

N lines sorted by service name, exactly the format above. Single final newline.

## Sample

Input:
```text
5
api team-payments critical auth runbook oncall slo
auth team-iam critical - runbook oncall slo
billing team-payments tier2 api runbook oncall
search team-discovery tier2 index runbook
index team-discovery tier2 - oncall
```

Output:
```text
api score=100 tier=critical depth=1 missing=none
auth score=100 tier=critical depth=0 missing=none
billing score=100 tier=tier2 depth=2 missing=none
index score=80 tier=tier2 depth=0 missing=runbook
search score=80 tier=tier2 depth=1 missing=oncall
```

## Notes

Compute depth and dangling-reach together with memoised DFS over the acyclic graph.
O(N + E) is expected.
