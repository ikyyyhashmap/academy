# Trust Boundary Violation Checker for a Reference Design

A reference design lists components, the trust zone each sits in, the data classification each component is allowed to handle, and the allowed flows between components. Reviewing the design by hand is error prone, so architects check it mechanically: a flow is a violation when it crosses into a less trusted zone without passing an authenticated gateway, when the destination is not cleared for the data's classification, or when the source has more privilege than the flow requires.

## Task

Zones have trust levels: `internet` 0, `dmz` 1, `internal` 2, `restricted` 3, `management` 4. Classifications: `public` 0, `internal` 1, `confidential` 2, `restricted` 3.

Read `N` components `name|zone|max_class` and `M` flows `src|dst|class|gateway` where gateway is `yes` or `no`.

For each flow, in input order, collect every rule that fails:

1. `crosses-trust`: the source zone trust is lower than the destination zone trust and `gateway` is `no`.
2. `over-class`: the flow's class is higher than the destination's `max_class`.
3. `store-escalation`: the flow's class is higher than the source's `max_class` (the source is forwarding data it is not cleared for).

Print `OK src dst` if no rule fails, else `VIOLATION src dst rules` with the failing rule names in the order above, joined by commas. Then print `TOTAL ok n violated m`.

## Input

Line 1: `N M`.
Next `N` lines: components.
Next `M` lines: flows.

```text
2 1
web|dmz|internal
api|internal|internal
web api internal no
```

Constraints: `1 <= N <= 200`, `0 <= M <= 2000`. Names are single words. Flows reference existing components.

## Output

`M + 1` lines as described. Single spaces.

## Sample
Input:
```text
2 1
web|dmz|internal
api|internal|internal
web api internal no
```

Output:
```text
VIOLATION web api crosses-trust
TOTAL ok 0 violated 1
```
