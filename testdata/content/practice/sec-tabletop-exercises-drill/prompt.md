# Tabletop Exercise Inject Sequencer and AAR Gap Tracker

A tabletop exercise walks legal, communications and engineering leads through a scenario using timed injects (new information introduced by the facilitator). Each inject expects the team to make a decision; the after-action report (AAR) records which decisions were made, which were missed, and which gaps in people, process and tooling each missed decision exposes.

## Task

Line 1: `N`, then `N` injects `time|id|category|decision` where category is one of `legal`, `comms`, `eng`, `exec` and decision is `made` or `missed`.

Line `N+2`: `K`, then `K` gap records `id|gap_type|owner`, where gap_type is `people`, `process` or `tooling`.

1. Print injects sorted by `time` (an integer minute) ascending, then by id, as `[time] id category decision`.
2. Print `MISSED n` with the number of missed decisions.
3. For each missed inject that has a gap record, print `GAP id gap_type owner`; for missed injects without a gap record print `GAP id unassigned -`. Order by inject id.
4. Print `CATEGORY category n` for each of the four categories in the order legal, comms, eng, exec, with the count of missed decisions in that category.

## Input

As described.

```text
2
15|I-2|comms|made
0|I-1|legal|missed
1
I-1|process|Legal
```

Constraints: `1 <= N <= 500`, `0 <= K <= N`. Ids unique.

## Output

Lines as described. Single spaces.

## Sample
Input:
```text
2
15|I-2|comms|made
0|I-1|legal|missed
1
I-1|process|Legal
```

Output:
```text
[0] I-1 legal missed
[15] I-2 comms made
MISSED 1
GAP I-1 process Legal
CATEGORY legal 1
CATEGORY comms 0
CATEGORY eng 0
CATEGORY exec 0
```
