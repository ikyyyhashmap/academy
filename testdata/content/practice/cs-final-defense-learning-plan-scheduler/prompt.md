# Twelve-Month Learning Plan Scheduler With Hour Budget

The final deliverable of a specialization plan is a schedule: a set of learning activities (a course, a paper, a lab, a project), each with an estimated hour cost and prerequisites, fitted into a twelve-month calendar under a fixed monthly study-hours budget. A plan that ignores prerequisites or the hour budget is a wish list. This tool turns one into a feasible month-by-month schedule — or names the activity that cannot fit.

## Task

You are given `N` activities, a monthly budget `H` hours and `M` months.

1. **Topological order**: build the prerequisite graph. If it contains a cycle, print `INFEASIBLE CYCLE` and stop. Otherwise compute a topological order; when several activities are available, pick the lexicographically smallest name (deterministic).
2. **Schedule**: process activities in that order. For activity `a` with prerequisite set `P(a)`, the earliest allowed month index is `max(month(p) + 1 for p in P(a))`, or `0` if there are none (a prerequisite must be in a **strictly earlier** month). Place `a` in the **first** month `m >= earliest` with `used[m] + hours(a) <= H`. Months are indexed `0..M-1`.
3. If `hours(a) > H`, or no month from `earliest` to `M-1` has room, print `INFEASIBLE SCHEDULE <a>` for the **first** such activity in topological order and stop.
4. If all activities are placed, print each activity `name M<month_number>` (1-based) sorted by name, then `LAST M<k>` where `k` is the last month that contains any activity.

## Input

Line 1: `N H M`. Then `N` lines:

```text
N H M
<name> <hours> <prereqs>
```

`<prereqs>` is a comma-separated list of names or `-` for none.

Constraints: `1 <= N <= 10^5`, `1 <= H <= 10^6`, `1 <= M <= 12`, `0 <= hours <= 10^6`, names are up to 32 chars `[a-z0-9-]`, unique. Every prerequisite names another activity (no self-reference except via a cycle).

## Output

Either a single line `INFEASIBLE CYCLE` or `INFEASIBLE SCHEDULE <name>`, **or** `N + 1` lines:

```text
<name> M<month>      (N lines, sorted by name)
LAST M<last_month>
```

## Sample

Input:
```text
5 25 12
go-basics 15 -
go-concurrency 20 go-basics
raft-paper 10 go-concurrency
distributed-lab 25 raft-paper
k8s-basics 15 -
```

Output:
```text
distributed-lab M4
go-basics M1
go-concurrency M2
k8s-basics M3
raft-paper M3
LAST M4
```

## Notes

- Kahn's algorithm with a min-heap gives both the cycle detection and the lexicographic tie-break in O(N log N + E).
- `k8s-basics` lands in M3, not M1: after the topological pass, M1 and M2 are already full (25 h each) even though k8s has no prerequisites.
- A month scan is at most 12 steps, so scheduling is O(12 N) after the sort.
- In the sample the plan needs 4 months out of 12; the remaining slack is where reading, open-source work and community participation fit. Reschedule when a real month overruns.
