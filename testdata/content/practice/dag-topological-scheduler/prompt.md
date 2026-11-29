# DAG Topological Build Scheduler

Given a set of build tasks and directed prerequisite dependencies, compute the **lexicographically smallest** valid execution order using Kahn's algorithm with a min-heap, or detect if a dependency cycle exists.

## Input Format
- Line 1: Two integers `N M` (`1 <= N <= 50000`, `0 <= M <= 100000`)
- Next `N` lines: unique task names (alphanumeric/hyphens, no spaces)
- Next `M` lines: `<prereq> <task>` indicating `<prereq>` must complete before `<task>` can start.

## Output Format
- A single line with the `N` task names in the lexicographically smallest valid topological order, separated by single spaces.
- If the dependency graph contains a cycle, output `CYCLE`.

## Example
**Input**
```
4 3
api
db
ui
worker
db api
db worker
api ui
```
**Output**
```
db api ui worker
```
