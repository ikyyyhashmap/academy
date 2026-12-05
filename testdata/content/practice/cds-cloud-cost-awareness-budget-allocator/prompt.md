# Cloud Cost Allocation and Budget Alert Evaluator

Cloud cost management works on three layers: a **bill** (per-resource, per-day cost with a pricing dimension such as per-hour compute, per-GB storage, per-GB egress), a **tag taxonomy** that allocates each cost line to a cost centre, and **budgets** with alert thresholds that are evaluated against the *forecast* month-end spend. Forecasting assumes the remaining days of the month spend at the average daily rate so far (a simple, explainable model — the real ones use regression, but the alerting logic is the same). Cost lines without an owner tag are "untagged" and are reported separately, because an unallocated spend is the first thing a FinOps team hunts.

## Task

Given cost lines, a set of tag-based allocation rules, and budgets, compute for each cost centre: month-to-date actual spend, forecast month-end spend, and which alerts fire.

- **Cost line**: `day resource service amount key=value ...`. `day` is `1..D` (the current day of the month is `D`), `amount` in cents, followed by zero or more tags.
- **Allocation**: the first rule (in input order) whose `service` and tag selectors all match the line's tags assigns the line to the rule's cost centre. `service` may be `*`. Lines matching no rule go to `untagged`.
- **Forecast**: `actual + avg_daily * (days_in_month - D)` where `avg_daily = actual / D` (integer division of cents).
- **Alerts**: each budget belongs to a cost centre and has thresholds expressed as percentages of the budget amount. A threshold `p` fires when `forecast >= budget_amount * p / 100` (integer arithmetic). Print every firing threshold, sorted ascending, for that cost centre's budget.

## Input

Line 1: `D days_in_month` — current day and month length (`1 <= D <= days_in_month <= 31`).

Line 2: `R` — number of allocation rules (`1 <= R <= 50`). Each: `cost_centre service k=v,...` — selectors are `k=v` pairs joined by `,` or `-` for any tags (service `*` means any service).

Line next: `B` — number of budgets (`1 <= B <= 20`). Each: `cost_centre amount thresholds` — thresholds are comma-separated percentages (`1 <= p <= 1000`), at least one.

Line next: `N` — number of cost lines (`1 <= N <= 5000`). Each: `day resource service amount [tags]` — `tags` are `k=v` pairs joined by `,` or `-`.

## Output

One block per cost centre that has a budget, in input order:
`<cost_centre> ACTUAL <cents> FORECAST <cents> ALERTS <p1> <p2> ...` (the word `ALERTS` followed by the firing percentages in ascending order, or `none`).

Then a final line `UNTAGGED <cents>` — the actual month-to-date spend that matched no rule.

## Sample
Input:
```text
10 30
3
team-a ec2 owner=alpha
team-b s3 -
shared * env=shared
2
team-a 100000 50,80,100
team-b 50000 90
7
1 i-1 ec2 1000 owner=alpha,env=prod
2 i-1 ec2 1000 owner=alpha,env=prod
3 vol-1 s3 2000 team=beta
4 i-9 ec2 5000 owner=gamma
5 bucket s3 3000 env=shared
6 cdn cloudfront 4000 -
7 i-1 ec2 1000 owner=alpha
```

Output:
```text
team-a ACTUAL 3000 FORECAST 9000 ALERTS none
team-b ACTUAL 5000 FORECAST 15000 ALERTS none
UNTAGGED 9000
```

## Notes

- Allocation is first-match-wins in rule order; a rule with `-` selectors matches every line of its service.
- Forecast uses integer division for the daily average before multiplying out; `amt * p // 100` for thresholds keeps everything in integer cents.
- O(N x R); keep one accumulator per cost centre.
