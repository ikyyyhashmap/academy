# Portfolio README & Evidence Validator

A credible public portfolio is a set of project READMEs that a hiring manager can verify: each one states
the problem, the topology, the commands, a verification artefact (capture, `show` output, test log) and a
design decision with its trade-off. Reviewing READMEs for these sections by hand is tedious; a lint that
scores a README against the expected structure is a small, real automation that also teaches what the
structure should be. Build the validator.

## Task
A README is split into sections by level-2 headings (`## Name`). For each section the body is the lines
until the next `## `. Evaluate:
1. `## Problem` must exist with >= 2 non-empty body lines.
2. `## Topology` must exist and contain a fenced code block (a line starting with ```` ``` ```` and a later
   closing ```` ``` ````) OR a markdown table (a line containing `|---`). Print `topology <code|table|none>`.
3. `## Verification` must exist and contain at least one inline command: a line starting with `$ ` or a
   fenced block containing a line starting with `$ `. Count them; need >= 1.
4. `## Design Decisions` must exist and have >= 1 bullet line starting with `- ` that contains the word
   `because` (case-insensitive).
5. `## References` is optional; if present, every bullet must contain a URL (`http://` or `https://`);
   otherwise the README fails references.
Section names are compared case-insensitively; extra sections are ignored. Scoring: start at 0, +25 for each
of Problem, Topology, Verification, Design Decisions satisfied; cap 100.

## Input
The README text, 1..400 lines, each <= 300 chars. Headings are exactly `## <Name>` (one space, no trailing
spaces). The first line may or may not be a heading (a preamble is ignored).

## Output
If any required section fails: `FAIL <section-lowercased>` for the FIRST failing section in the order
Problem, Topology, Verification, Design Decisions, References. Then `score <n>` (cap 100).
If all pass: `PASS`, `topology <code|table|none>` (code wins over table if both exist), `commands <c>`
(inline command count in Verification), `score 100`.

## Sample
Input:
```text
# BGP homelab

## Problem
Two upstream ISPs with different prefixes.
Failover must be automatic without human intervention.

## Topology
| Node | ASN |
|---|---|
| r1 | 65001 |

## Verification
```
$ ping -c 3 10.20.0.2
```

## Design Decisions
- Use iBGP between edge routers because the core is a single L3 domain.
```
Output:
```text
PASS
topology table
commands 1
score 100
```

## Notes
Split with a single pass: when a line starts with `## `, start a new section. Then test each section's
body with simple string predicates. Do not use a full markdown parser. O(lines).
