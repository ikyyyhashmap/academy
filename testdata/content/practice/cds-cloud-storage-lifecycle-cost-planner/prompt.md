# Object Storage Lifecycle and Cost Planner

Object storage bills per GB-month in each storage class, and lifecycle rules move objects between classes after a configurable number of days. The cheapest class is not always the right one: archive tiers charge a **retrieval fee per GB and a minimum-duration storage charge** (e.g. 90 or 180 days) if an object is deleted or moved early, and transitions themselves are free but irreversible in terms of days already counted. A planner that replays the lifecycle day by day tells you what a bucket actually costs versus the naive "leave everything in standard" baseline.

## Task

You manage one bucket. Objects are written and deleted over a horizon of `D` days; at each day a lifecycle rule applies. Compute the storage cost per class and the total.

- **Classes**: `STANDARD`, `IA` (infrequent access), `GLACIER`, `DEEP`. Each has a price `p_c` in cents per GB per day and a **minimum duration** `m_c` in days.
- **Lifecycle rule**: an object is transitioned to the next class when its age reaches `t_c` days (age counted from when it **entered** the current class). The chain is `STANDARD -> IA -> GLACIER -> DEEP`; an entry of `-` for a threshold disables the transition out of that class.
- **Cost**: every day an object is live it is charged `price[class] * size` for that day. When an object **leaves** a class (by transition or deletion) after fewer than `m_c` days in that class, the remaining days up to `m_c` are charged once at that class's price. An object alive at the end of the horizon is charged for the days it lived only; the minimum-duration rule is applied at deletion and at transitions, not at the horizon.
- Days are 1-indexed; an object written on day `w` is charged from day `w`.

## Input

Line 1: `D` — horizon in days (`1 <= D <= 365`).

Line 2: four integers — price in cents/GB/day for `STANDARD IA GLACIER DEEP` (`1 <= p <= 1000`).

Line 3: four integers — minimum duration in days for `STANDARD IA GLACIER DEEP` (`0 <= m <= 365`).

Line 4: three integers — transition age thresholds `t_standard t_ia t_glacier` (`1 <= t <= 365` or `-1` for no transition).

Line 5: `N` — number of objects (`1 <= N <= 200`).

Next `N` lines: `size write delete` — size in GB (`1 <= size <= 1000`), write day, delete day (`1 <= write <= delete <= D`).

## Output

Five lines: `STANDARD <cents>`, `IA <cents>`, `GLACIER <cents>`, `DEEP <cents>`, `TOTAL <cents>` — integer cents. Every charge is `price * size * days`, so the result is exact.

## Sample
Input:
```text
10
10 5 1 0
0 30 90 180
2 2 -1
2
1 1 10
2 1 4
```

Output:
```text
STANDARD 60
IA 450
GLACIER 90
DEEP 0
TOTAL 600
```

## Notes

- Walk each object day by day (`D <= 365`, `N <= 200`): charge the day, age the object one day, then decide whether a transition fires (age in class `>= t_c` and the object is still live).
- Apply the minimum-duration surcharge on **leaving** a class (transition or final deletion), charging the shortfall at the class price once.
- All arithmetic is integer; keep cents as integers throughout.
