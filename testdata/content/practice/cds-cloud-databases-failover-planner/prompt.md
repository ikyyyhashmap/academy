# Managed Database Failover and Replica Lag Planner

A managed relational database (Amazon RDS, Cloud SQL, Azure SQL) replicates asynchronously to standbys and read replicas. Replicas that lag more than the **max lag** are not eligible for promotion; a failover promotes the most advanced eligible replica, and transactions that the primary had committed but the replica had not received are **lost** (RPO gap). Automated backups run every day within a backup window; point-in-time recovery can restore to any second in the retention period, but a restore takes `restore_minutes`. Operators choose the replica topology and failover target from the RPO they can tolerate.

## Task

You are given a primary and `R` replicas with their replication lag in seconds, and a timeline of events. Process events in order:

- `lag <replica> <seconds>` — set the replica's current lag.
- `failover <t>` — the primary fails at epoch `t`. Promote the eligible replica (lag `<= maxLag`) with the **smallest** lag; ties by smallest replica id. If none is eligible, the database is down until the next `restore`. Print the outcome as described below. The promoted replica becomes the new primary with lag 0 and leaves the replica set; the other replicas keep their lag and now follow the new primary.
- `restore <t>` — a point-in-time restore completes at epoch `t` (only meaningful after an unsuccessful failover or when the operator chooses it). It always succeeds.
- `report <t>` — print the current RPO gap.

**RPO gap** at a `failover` or `report` = the lag of the promoted replica (in seconds) at the moment of promotion, i.e. the number of seconds of committed transactions the new primary never saw. After a restore the gap is 0.

## Input

Line 1: `R maxLag E` — number of replicas (`1 <= R <= 100`), maximum promotion lag in seconds (`0 <= maxLag <= 10^9`), number of events (`1 <= E <= 2000`).

Line 2: `R` integers — initial lag of replica `1..R`.

Next `E` lines: one event as above; `t` is a non-decreasing integer (`0 <= t <= 10^9`). Replica ids are `1..R`.

## Output

For each `failover`: if a replica was promoted print `PROMOTED <replica-id> RPO <lag>`; otherwise print `DOWN RPO <max lag over all replicas, or 0 if no replicas remain>`.

For each `report`: `REPORT <gap>` where `<gap>` is the RPO gap of the last promotion (0 after a restore, or 0 if no failover has happened).

After every event, replicas with lag greater than `maxLag` are listed in a final summary line: at the end of input print `LAGGING <sorted ids of replicas with lag > maxLag, space-separated>` or `LAGGING -` if none.

## Sample
Input:
```text
3 10 6
2 7 15
report 0
failover 100
report 200
lag 2 30
failover 300
report 400
```

Output:
```text
REPORT 0
PROMOTED 1 RPO 2
REPORT 2
DOWN RPO 30
REPORT 30
LAGGING 2 3
```

## Notes

- Keep lag per replica and a `gap` variable; the only events that change `gap` are a promotion (to the promoted lag), a DOWN failover (to the worst lag) and a restore (to 0).
- Promotion removes the replica from the set; it never becomes a candidate again.
- O(E x R) is expected.
