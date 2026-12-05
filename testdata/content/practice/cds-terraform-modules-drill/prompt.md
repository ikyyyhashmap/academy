# Terraform Module Composition: Wiring And Cycle Check

A platform team composes root modules out of child modules. Each child module declares inputs and
outputs; a root module is only valid when every input is wired to an output the source module actually
exports and when the module graph has no cycle. Doing this by hand on a 40-module tree is error prone,
so you write a checker.

## Task

Each module line is `name | inputs | outputs`. Inputs are comma separated `source.output` references
(`-` means none); outputs are comma separated names (`-` means none).
1. Print `CYCLE` followed by the names of every module that is part of, or depends on, a cycle
   (sorted, space separated), if the module graph is not a DAG.
2. Otherwise print `ORDER` followed by a valid build order: modules with no unresolved dependencies
   first, ties broken by name (lexicographic, use a min-heap).
3. Then one line per input whose source module does not exist or does not export that output:
   `UNRESOLVED <module>.<input>`, sorted by module name then input name. Inputs without a dot are
   local variables and are ignored.
4. Finally `modules=<n> outputs=<total declared outputs>`.

## Input

First line: integer N (1 <= N <= 10^4). Then N lines `name | inputs | outputs`.
Names are [a-z0-9_], at most 32 chars. At most 20 inputs/outputs per module.

## Output

Print the lines described in the task, in order, each followed by a newline.

## Sample

Input:
```text
4
app | network.vpc_id, db.endpoint | url
network | - | vpc_id
db | network.vpc_id | endpoint, password
monitor | app.url, app.health | dashboard
```

Output:
```text
ORDER network db app monitor
UNRESOLVED monitor.app.health
modules=4 outputs=5
```

## Notes

An input whose source module exists but lacks the output must NOT create an edge.
O(N log N + E) is expected.
