# Trace Analysis: Service Self-Time and the Critical Path

A distributed trace arrives as a set of spans: gateway, auth, orders, database, cache. The p99 is slow, and the only way to find out why is to compute two things from the span tree: the critical path (the chain of nested spans that accounts for the end-to-end latency) and the self-time per service (time a span spent working, not waiting on its children). Services with large self-time are where the latency is actually being generated.

## Task

Given N spans forming a single tree (one root span), compute:

1. The **critical path**: starting at the root span, repeatedly descend into the child span with the latest **end time** (start + duration) until a span with no children is reached. The path is the sequence of span ids visited, root first.
2. The **self-time** per service: for every span, `duration - sum(durations of its direct children)`. Sum these values per service name (several spans may share a service).

Print the critical path, then each service in lexicographic order with its total self-time in milliseconds.

## Input

First line: integer `N`. Then `N` lines:

```text
N
<span_id> <parent_id> <service> <start_ms> <duration_ms>
```

`parent_id` is `0` for the root span. Exactly one span has `parent_id` equal to `0`. Each child's interval `[start, start+duration]` lies inside its parent's interval. Children never overlap each other, and children's intervals are disjoint from each other and inside the parent.

Constraints: `1 <= N <= 10^5`; `0 <= start <= 10^9`; `1 <= duration <= 10^6`; ids and service names are tokens without spaces.

## Output

Line 1: `CRITICAL` followed by the span ids of the critical path, space-separated, root first.
Then one line per distinct service, sorted lexicographically: `<service> <total_self_time_ms>`.

## Sample

Input:
```text
7
s1 0 gateway 0 230
s2 s1 auth 5 30
s3 s1 orders 10 150
s4 s3 db 15 60
s5 s3 cache 20 10
s6 s1 orders 100 40
s7 s6 db 105 20
```

Output:
```text
CRITICAL s1 s3 s4
db 60
gateway 10
orders 80
```

## Notes

- Build a map from span id to its children, then walk down from the root; you never need a full depth-first recursion.
- Ties on end time between two siblings: pick the one that appears first in the input.
- A service's self-time is summed over all of its spans; the same service name can appear in several unrelated places in the tree. O(N log N) is expected (the log factor comes only from sorting service names).
