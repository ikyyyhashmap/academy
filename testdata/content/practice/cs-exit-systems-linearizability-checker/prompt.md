# Linearizability Check for a Replicated Register History

A Jepsen-style test drives a distributed key-value store from several client threads and records every operation's **invocation and completion times** along with the value each read returned. The checker's job is to decide whether that history could have been produced by a single atomic register — whether it is **linearizable**. Stale reads on a follower that should have stepped down are exactly what this finds.

## Task

Each operation has a real-time interval `[start, end]`. Writes in this history are **non-overlapping** (they execute one at a time, so they have a total order). The register's initial value is `0`.

A **read** returning `v` is **legal** if either:

1. `v` equals the value written by the **last write that completed at or before the read's start** (`end <= start`), or `v == 0` if no write had completed yet; or
2. `v` equals the value of some write **concurrent** with the read — a write whose interval overlaps the read's interval: `w.start < read.end` and `w.end > read.start`. (Because the two overlap, either order is a valid linearization.)

Otherwise the read is **illegal** (a stale or fabricated read). Report counts and the ids of clients whose reads were illegal, in input order. Duplicates are kept if a client has several illegal reads.

## Input

Line 1: `N`. Then `N` lines:

```text
N
<client> <kind> <start> <end> <value>
```

`kind` is `read` or `write`; times are integers with `start < end`.

Constraints: `1 <= N <= 2*10^5`, `0 <= start < end <= 10^9`, `0 <= value <= 10^9`, client ids are tokens up to 16 chars `[a-z0-9]`. Write intervals do not overlap each other.

## Output

Exactly 4 lines:

```text
WRITES <count>
READS <count>
ILLEGAL <count>
CLIENTS <ids space-separated, in input order>     (or CLIENTS - if none)
```

## Sample

Input:
```text
6
c1 write 0 2 5
c2 read 3 5 5
c3 write 4 6 7
c2 read 6 7 5
c3 read 8 9 7
c1 read 10 11 7
```

Output:
```text
WRITES 2
READS 4
ILLEGAL 1
CLIENTS c2
```

## Notes

- Sort writes by start time (same as by end time since they do not overlap). "Last write completed before the read" is a binary search on the end times: `k = upper_bound(ends, read.start)`.
- A read concurrent with a write may legally return either the old or the new value; rule 2 covers the new one, rule 1 the old one.
- In the sample, `c2`'s second read (6..7) returned `5` while the write of `7` had already completed at `t=6`: a stale read. `c2` is reported once.
- O(N log N) is expected. The general problem (overlapping writes, arbitrary registers) is NP-hard and needs a Wing–Gong style checker; this restricted model keeps it tractable while exercising the same reasoning.
