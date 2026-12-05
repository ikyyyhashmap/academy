# Progressive Delivery Gate With Automatic Rollback

A shippable product needs a deployment it can roll back. In progressive delivery a new version steps through rings (canary → staging → production) with increasing traffic, and a release gate decides after each ring whether to promote or roll back. Here you implement that gate as a deterministic program: the same rule that would run in a CI/CD pipeline.

## Task

You receive the observed metrics at each ring **in deployment order**, the current and candidate version strings, the error-rate budget (percent) and the latency budget (milliseconds).

1. **Ring evaluation**: iterate rings in order. A ring **passes** if `errors / requests * 100 <= error_budget_pct` (exact rational comparison, no float rounding) **and** `latency_ms <= latency_budget_ms`. Stop at the first failing ring.
2. **Result**:
   - If every ring passes: `RESULT PROMOTED <last_ring_traffic>` where `<last_ring_traffic>` is the traffic percent of the final ring.
   - Otherwise: `RESULT ROLLED_BACK <traffic_before> <failing_ring_name>` where `<traffic_before>` is the traffic percent of the last ring that passed (`0` if the first ring failed).
3. **Bump**: compare the candidate version with the current one as semantic versions (`MAJOR.MINOR.PATCH`, ignoring any `-pre` or `+build` suffix). Print `MAJOR`, `MINOR`, `PATCH` for the first differing component that increased, `SAME` if equal, `DOWNGRADE` if the candidate is lower.
4. **ACTIVE**: the version left running: the candidate if promoted, otherwise the current one.

## Input

Line 1: integer `N` (number of rings). Then `N` lines:

```text
<name> <traffic%> <requests> <errors> <latency_ms>
```

The last line:

```text
<current_version> <candidate_version> <error_budget_pct> <latency_budget_ms>
```

Constraints: `1 <= N <= 100`; `0 <= traffic <= 100`; `0 <= requests <= 10^9`; `0 <= errors <= requests`; versions have the form `X.Y.Z` optionally followed by `-text` or `+text`; `0 <= error_budget_pct <= 100`. `requests` may be `0`, which counts as a 0% error rate.

## Output

Exactly 3 lines:

```text
BUMP <MAJOR|MINOR|PATCH|SAME|DOWNGRADE>
RESULT PROMOTED <traffic>            (or)   RESULT ROLLED_BACK <traffic> <ring_name>
ACTIVE <version>
```

## Sample

Input:
```text
3
canary 5 2000 15 180
staging 25 10000 600 220
production 100 200000 9000 260
1.4.2 1.4.3 1 250
```

Output:
```text
BUMP PATCH
RESULT ROLLED_BACK 5 staging
ACTIVE 1.4.2
```

## Notes

- Compare error rates as fractions (`errors * 100 <= budget * requests`) to avoid float rounding at the boundary; `15/2000` is exactly `0.75%`.
- Traffic percents are the ring's *share of total traffic*, so `ROLLED_BACK 5 staging` means the canary (5%) passed and the system stays there.
- `1.0.0-rc.1 → 1.0.0` is `SAME` under the core-version rule; real pipelines treat a pre-release suffix separately — a deliberate simplification here.
- O(N) time.
