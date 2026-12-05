# Golden Path Template Rendering and Escape Hatch Lint

A golden path is an opinionated service template with defaults baked in. Rendering it should
never produce a half-substituted file: every placeholder must be filled from the declared inputs, and
any deviation from the path (an escape hatch) must be declared so the platform team can see how many
teams are off the paved road.

## Task

Line 1: a header line (ignored). Then template lines until a line that is exactly `---`. Then an
integer M, then M records of three lines each: a service `name`, a space-separated list of
`key=value` inputs, and an escape-hatch marker (`none` or any other token).
Render the template replacing every `{{ key }}` (braces with optional surrounding whitespace, key
is [a-z_]+) with the input value. For each record print:
- `<name> ERROR <sorted unique list of undefined keys as undefined:key>` if any placeholder key has
  no input; do not print the rendered body in that case.
- otherwise `<name> RENDERED escape-hatch=<marker> waiver=REQUIRED` if the marker is not `none`,
  else `<name> RENDERED`; followed by the rendered template, each line prefixed with two spaces.

## Input

Template: 1..100 lines, at most 200 chars, at most 50 placeholders. 1 <= M <= 200. Inputs are
key=value tokens without spaces; values are [A-Za-z0-9.-_]. Keys are [a-z_]+.

## Output

The lines above in record order. No blank lines, single final newline.

## Sample

Input:
```text
service: {{ name }}
owner: {{ owner }}
repo: services/{{ name }}
---
2
checkout
name=checkout owner=team-pay
none
banner
name=banner owner=team-growth
oncall-override
```

Output:
```text
checkout RENDERED
  owner: team-pay
  repo: services/checkout
banner RENDERED escape-hatch=oncall-override waiver=REQUIRED
  owner: team-growth
  repo: services/banner
```

## Notes

The same undefined key reported in several lines is printed once.
Leave `{{ key }}` text untouched only in the error case (the body is not printed anyway).
