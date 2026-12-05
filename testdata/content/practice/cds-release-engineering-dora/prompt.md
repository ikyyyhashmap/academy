# DORA Metrics From Deployment and Incident Logs

Release engineering is measured, not asserted. The four DORA metrics are computed straight from
two logs every pipeline already produces: deployment records (commit time, deploy time) and incident
records (which deployment triggered them, when service was restored). You write the monthly report
that turns those logs into deployment frequency, lead time, change failure rate and time to restore.

## Task

Given N deployments and M incidents, compute and print exactly five lines:
1. `deployment_frequency X.Y/month` where X.Y is `N * 43200 / span` rounded half up to one decimal,
   `span = last deploy time - first deploy time` in minutes (if span is 0 treat it as 43200).
2. `lead_time_median Lmin`: lower median of `deploy - commit` over deployments.
3. `change_failure_rate P%`: percentage of deployments that are referenced by at least one
   incident, rounded half up to an integer.
4. `mttr_median Rmin`: lower median of incident durations (`end - start`); `0` if there are no
   incidents.
5. `lead_time_class C` with `under-1-hour` (L <= 60), `under-1-day` (L <= 1440),
   `under-1-week` (L <= 10080), else `over-1-week`.
Lower median of a sorted list of length k is the element at index `floor((k-1)/2)`.
"Rounded half up" means `floor(x + 0.5)`, computed with integers.

## Input

Line 1: `N M` (1 <= N <= 10^5, 0 <= M <= 10^5). Next N lines: `<id> <commit_min> <deploy_min>`.
Next M lines: `<deploy_id> <start_min> <end_min>`. Times are epoch minutes, `0 <= t <= 10^9`,
`commit_min <= deploy_min`, `start_min < end_min`. Ids are [a-z0-9-], unique per deployment;
an incident's `deploy_id` may reference a deployment that is not in the list (ignore it for the
failure rate, still count it for MTTR).

## Output

Five lines as specified, with the exact literal `/month`, `min` and `%` suffixes.

## Sample

Input:
```text
6 2
r1 1000 1010
r2 2000 2030
r3 3000 3005
r4 4000 4500
r5 5000 5001
r6 6000 6002
r2 2100 2160
r4 4600 4800
```

Output:
```text
deployment_frequency 51.9/month
lead_time_median 5min
change_failure_rate 33%
mttr_median 60min
lead_time_class under-1-hour
```

## Notes

Watch for the rounding of the frequency: compute tenths with integer arithmetic, e.g.
`(N * 43200 * 10 * 2 + span) // (span * 2)`.
O(N + M log M) is expected.
