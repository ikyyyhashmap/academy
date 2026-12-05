# Certification Path Planner: Prerequisites, Cost & Expiry

Certification tracks from Cisco, Juniper, Arista, Nokia, MikroTik and the cloud vendors are directed
graphs: each exam has prerequisites, a cost, a validity period, and recommended study hours. Choosing a
path means finding the cheapest prerequisite-closed set of exams that unlocks a target, and scheduling
them so no exam expires before the goal is reached. A planner that reads a vendor's exam table and answers
"what do I sit, in which order, for how much" is a legitimate exercise on the real artefacts of the topic.

## Task
1. Exams have `id`, `prereqs` (list of ids), `cost`, `valid_months`, `hours`. A path to target T is the
   minimal set S of exams such that T is in S and every prerequisite of every exam in S is in S.
   Minimality is by total cost; this is unique because the prerequisite closure of T is the only candidate.
2. Order S so that every exam comes after all of its prerequisites; ties broken by ascending id. Print the
   order one per line as `id cost hours`.
3. Print `total-cost <sum cost>`, `total-hours <sum hours>`.
4. Expiry check: assume exams are taken in the printed order at 0 months from start, each taking
   `ceil(hours / 40)` months (study pace 40 h/month), sequentially. An exam is *stale* if, at the moment
   the target is passed, its age in months >= valid_months. Print `stale <ids space-separated in order>`
   or `stale none`.

## Input
First line `E T` (1 <= E <= 100). Then E lines: `id cost valid_months hours k p1..pk` (ids `[a-z0-9-]{1..20}`,
1 <= cost <= 2000, 1 <= valid_months <= 48, 1 <= hours <= 2000, 0 <= k < E, prereqs are existing ids,
no cycles). T is an existing id.

## Output
One line per exam in S (order above), then `total-cost`, `total-hours`, `stale` lines. No trailing spaces.

## Sample
Input:
```text
5 ccnp-enterprise
ccna 300 36 240 0
encor 400 36 300 1 ccna
enarsi 400 36 300 1 encor
ccnp-enterprise 0 36 0 2 encor enarsi
optional 150 24 80 1 ccna
```
Output:
```text
ccna 300 240
encor 400 300
enarsi 400 300
ccnp-enterprise 0 0
total-cost 1100
total-hours 840
stale none
```

## Notes
Compute the closure of T with a DFS/BFS over prereqs. Topologically sort the closure by (indegree-0, id)
with a heap. For staleness accumulate elapsed months while walking the order; an exam is stale when
`(finish_time - taken_time) >= valid_months`. O(E log E + edges).
