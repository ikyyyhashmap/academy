# FinOps Cost Allocation, Budget Status and Unit Cost

FinOps starts with allocation: every line of cloud spend is attributed to a team and a service by
tags, each team sees a budget it can act on, and the platform reports cost per unit (here per
request) so decisions compare unit economics rather than raw totals. Spend on untagged resources is
counted separately because it is the portion nobody can optimise.

## Task

Line 1: B (1 <= B <= 100). Next B lines: `<team> <monthly_budget>` (cents). Then integer M
(1 <= M <= 5000). Next M lines: `<team> <service> <amount>` — one billing line in cents. Then an
integer R: requests served in the month. Compute and print:
1. For each team in budget order: `<team> spent=<s> budget=<b> pct=<p> status=<st>` where `s` is
   the sum of its billing lines, `p = floor(s * 100 / b)` (0 if b is 0), `OVER` if `s > b`,
   `ALERT` if `p >= 80`, else `OK`. Then one line per service of that team sorted by service name:
   `  <service> <amount> share=<q>%` with `q = floor(amount * 100 / s)` (0 if s is 0).
2. `untagged <u>`: total amount of billing lines whose team is not in the budget list.
3. `grand_total <g>`: sum of tagged spend (excludes untagged).
4. `unit_cost <c> micro-cents/request` with `c = floor(g * 1000000 / R)` (0 if R is 0).

## Input

Amounts are integers 1 <= amount <= 10^7. 0 <= budget <= 10^9. 0 <= R <= 10^9. Team and service
names are [a-z0-9-] up to 32 chars.

## Output

The lines above, in order. No blank lines, no decimals; single final newline.

## Sample

Input:
```text
2
payments 1000
search 500
5
payments api 400
payments web 300
search idx 400
payments auth 50
search crawl 150
10000
```

Output:
```text
payments spent=750 budget=1000 pct=75 status=OK
  api 400 share=53%
  auth 50 share=6%
  web 300 share=40%
search spent=550 budget=500 pct=110 status=OVER
  crawl 150 share=27%
  idx 400 share=72%
untagged 0
grand_total 1300
unit_cost 130000 micro-cents/request
```

## Notes

The share of a service is relative to its own team's spend, not the grand total.
Use integer floor division everywhere.
