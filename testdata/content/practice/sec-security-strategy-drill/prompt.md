# Security Roadmap Investment Optimiser Under Budget

A security roadmap turns risk into initiatives: each initiative reduces risk exposure by an expected amount, costs a budget and headcount over the planning horizon, and may depend on another initiative landing first (you cannot roll out MFA everywhere before identity consolidation). Leadership gives a fixed budget. The strategy lead picks the set of initiatives with the highest total risk reduction that fits the budget and respects the dependencies.

## Task

Read `N` initiatives `name|cost|risk_reduction|depends_on` where `depends_on` is a single prerequisite name or `-`. Then line `N+1`: `B`, the budget.

Choose a subset `S` such that:

- total cost of `S` `<= B`;
- for every initiative in `S`, its prerequisite (if any) is also in `S`.

Maximise total risk reduction. Ties: prefer the smaller total cost; then the lexicographically smallest sorted list of names.

Print the chosen initiatives sorted by name, one per line, then `RISK r` and `COST c`. Print nothing else. If the best subset is empty print only `RISK 0` and `COST 0`.

## Input

Line 1: `N`.
Next `N` lines: initiatives.
Line `N+1`: `B`.

```text
3
mfa|50|40|idp
idp|100|60|-
siem|80|50|-
150
```

Constraints: `1 <= N <= 18`, `1 <= cost <= 10^4`, `1 <= risk_reduction <= 10^4`, `0 <= B <= 10^5`. Prerequisites reference existing initiatives; there are no cycles.

## Output

Sorted names, then `RISK r`, then `COST c`. Single spaces.

## Notes

- With `N <= 18`, enumerate all `2^N` subsets, reject those that violate budget or dependencies, and keep the best. Check dependencies with a bitmask. O(2^N * N) is expected.

## Sample
Input:
```text
3
mfa|50|40|idp
idp|100|60|-
siem|80|50|-
150
```

Output:
```text
idp
mfa
RISK 100
COST 150
```
