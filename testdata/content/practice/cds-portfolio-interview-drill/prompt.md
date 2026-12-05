# Portfolio Defense: ADR Ledger Linter and Supersede Graph Audit

A design-review portfolio is only credible if its Architecture Decision Records are
internally consistent: every record has a valid lifecycle status, a decision that has been
replaced is marked `superseded`, the replacement points back at what it replaced, and the
chain of replacements never loops. Reviewers run exactly this audit before an interview, and
in a real repository it is a CI job, not a manual read. You will implement that job.

## Task

You are given `N` ADRs. Each has an `id`, a `status`, an optional `supersedes` list (ids of
decisions this one replaces) and a `reviewed-by` count. Validate them and emit a report.

**Record format.** One line per ADR: `id status ref ref ... ; reviewed-by`. The `supersedes`
list is zero or more ids terminated by `;`.

**Rules.** Evaluate every rule for every record and collect all findings.

- R1 `bad-status`: `status` is not one of `proposed`, `accepted`, `deprecated`,
  `superseded`. A record that fails R1 is skipped for all other rules and excluded
  from the graph and the order.
- R2 `unknown-ref`: a `supersedes` entry is not the `id` of any record in the input.
  (A record that failed R1 is still a known id for this purpose.)
- R3 `not-superseded`: a referenced ADR exists (and did not fail R1) but its status is
  not `superseded`.
- R4 `self-supersede`: a record lists its own id in `supersedes`.
- R5 `missing-backref`: a record with status `superseded` that no valid record lists in
  its `supersedes`.
- R6 `stale-accepted`: a record with status `accepted` and `reviewed-by` equal to `0`.
- Per record, findings print in this order: for each reference in input order, R2 or R3
  (R3 only if the reference is not self), then R4 once if any self-reference, then R5,
  then R6. Records print in input order.

**Graph audit.** Build the directed graph `u -> v` for every reference `v` in `u`'s
`supersedes` that is a valid, non-self reference to a record that did not fail R1. If the
graph has a cycle, every node that lies on some cycle gets `R7 cycle` (printed after all
per-record findings, in input order) and the order line is `order=none`. Otherwise print a
topological order in which a replacement comes BEFORE the decision it replaces, choosing the
lexicographically smallest available id at each step (Kahn's algorithm with a min-heap).
Isolated nodes appear in the order too.

## Input

```text
N
<id> <status> <ref> ... ; <reviewed-by>     (N lines)
```

Constraints: `1 <= N <= 10^5`. Ids are `[a-z0-9-]{1,40}` and unique. Total number of
`supersedes` references `<= 2 * 10^5`. `0 <= reviewed-by <= 1000`.

## Output

One line per finding: `<id> <RULE-NAME>`, with rule names exactly `bad-status`,
`unknown-ref`, `not-superseded`, `self-supersede`, `missing-backref`, `stale-accepted`,
`cycle`. Then a final line `order=<id> <id> ...` or `order=none`. No trailing spaces,
single final newline.

## Sample

Input:
```text
7
adr-001 accepted adr-000 ; 2
adr-002 superseded ; 2
adr-003 accepted adr-002 adr-009 ; 0
adr-004 propozed ; 1
adr-005 accepted adr-005 adr-002 ; 3
adr-006 superseded ; 4
adr-007 accepted ; 1
```

Output:
```text
adr-001 unknown-ref
adr-003 unknown-ref
adr-003 stale-accepted
adr-004 bad-status
adr-005 self-supersede
adr-006 missing-backref
order=adr-001 adr-003 adr-005 adr-002 adr-006 adr-007
```

## Notes

- `adr-006` is `superseded` but nothing lists it (R5); `adr-002` is `superseded` and
  `adr-005` lists it, so no R5. `adr-005`'s self-reference is dropped from the graph, so
  edges are `adr-003 -> adr-002` and `adr-005 -> adr-002`. The heap pops `adr-001`, then
  `adr-003`, then `adr-005`; popping `adr-005` releases `adr-002` (in-degree 0), which sorts
  before `adr-006`, hence `adr-002` is fourth, not last.
- Nodes on a cycle: compute strongly connected components; an SCC of size `> 1` is a cycle,
  and a single node with a self-loop would be too, but self-references are dropped here.
- O(N + E log N) is expected. A DFS that re-walks reachable nodes per record will TLE at
  `N = 10^5`.
