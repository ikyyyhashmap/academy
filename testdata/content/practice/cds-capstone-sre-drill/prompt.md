# Capstone SRE: Error Budget, Incident Timeline and Recovery

You are the on-call engineer for a service with a 99.9% availability SLO measured over a
rolling window. During a disaster-recovery exercise a dependency fails, the service serves
errors, you declare an incident, fail over to the standby region and later restore from
backup. The tools that matter here are arithmetic: an error budget burning down tells you
when to freeze releases, and the incident timeline reconstructed from the event log is what
the postmortem and the DR report are built from.

## Task

You are given the window length, the SLO, an RTO and an RPO, and a chronologically ordered
event log. Reconstruct the incident and report:

1. **Budget.** `budget = W * (10000 - SLO) / 10000` minutes, where `SLO` is in
   ten-thousandths of a percent (`9990` = 99.9%). Print with exactly one decimal, rounded
   half up.
2. **Downtime.** The service is down from each `DOWN` event (inclusive) until the next
   `UP` event (exclusive). A `DOWN` with no later `UP` counts until the end of the window
   (minute `W`). The log is well-formed: `DOWN` and `UP` strictly alternate and never start
   with `UP`. Other event kinds (`DEPLOY`, `ALERT`, ...) are noise for the arithmetic.
3. **Exhaustion.** Walk the down intervals in order. The budget is exhausted at the first
   minute of downtime at which cumulative downtime `>= budget`. Print
   `exhausted_at=<absolute minute>` (the timestamp of that downtime minute) or
   `exhausted_at=none` if cumulative downtime never reaches the budget.
4. **Remaining.** `remaining = budget - downtime`, one decimal, half up. If it is negative
   print the literal `over` instead of a number.
5. **MTTR.** Mean duration of all down intervals, exactly two decimals, half up. With no
   down intervals print `0.00`.
6. **Timeline.** For each down interval print
   `incident <i> start=<s> end=<e> dur=<d>` with 1-based `i` and exclusive `e`.
7. **DR verdict.** `dr=pass` if every single incident duration is `<= RTO` and total
   downtime is `<= RPO`; otherwise `dr=fail`.

## Input

```text
<W> <SLO> <RTO> <RPO> <N>
<minute> <KIND>          (N lines, minute strictly increasing, 0 <= minute < W)
```

Constraints: `1 <= W <= 10^6`, `9000 <= SLO <= 9999`, `0 <= RTO, RPO <= 10^6`,
`0 <= N <= 10^5`. `KIND` is an uppercase string of at most 12 letters.

## Output

Lines in this order, no trailing spaces, single final newline:

```text
budget=<one decimal>
downtime=<integer>
exhausted_at=<minute|none>
remaining=<one decimal>|over
mttr=<two decimals>
incident <i> start=<s> end=<e> dur=<d>      (one per down interval, ascending)
dr=pass|dr=fail
```

## Sample

Input:
```text
10080 9990 30 120 5
100 DOWN
130 UP
200 DEPLOY
600 DOWN
660 UP
```

Output:
```text
budget=10.1
downtime=90
exhausted_at=110
remaining=over
mttr=45.00
incident 1 start=100 end=130 dur=30
incident 2 start=600 end=660 dur=60
dr=fail
```

## Notes

- Work in integer budget units: `budget_units = W * (10000 - SLO)` where one unit is
  `1/10000` of a minute. Downtime of `d` minutes consumes `d * 10000` units. The first
  downtime minute `k` (1-based) at which `k * 10000 >= budget_units` is the exhausted minute;
  with `budget = 10.08` that is the 11th minute.
- Half-up rounding of a non-negative rational `num/den` to `p` decimals is
  `(num * 2 * 10^p + den) // (2 * den)` scaled by `10^p`; do it in integers.
- O(N + W) is expected, but you never need to iterate minutes: every quantity is derived
  from the interval list.
