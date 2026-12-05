# Configuration Drift Detector: Desired vs Actual Plan

A reconciler refreshes the real infrastructure state and compares it with the state declared in
code. Anything that differs is drift: either someone hot-fixed a console setting, or a change bypassed
the pipeline. The output must look like a plan so the correction routes back through code, and noisy
attributes (tags, checksums) must be excluded from the comparison.

## Task

Line 1: `ignore` followed by zero or more attribute keys to exclude from comparison.
Then lines of two kinds: `D name type k=v,k=v` is the desired resource, `A name type k=v,k=v` is the
actual resource. Produce a plan:
1. `+ name (type=T)` for each desired resource with no actual counterpart, followed by its attributes
   as `  key = value` sorted by key.
2. `~ name` for resources present in both with differences; attribute type mismatch yields a
   `type` diff; then one line per differing attribute sorted by key: `  key: actual -> desired`,
   using `null` when the attribute is missing on a side. Ignored keys never produce a diff.
3. `- name (type=T)` for each actual resource with no desired counterpart.
4. `Plan: X to add, Y to change, Z to destroy.`
Sections are in that order; names sorted within a section.

## Input

Line 1: `ignore` + keys (space separated, may be empty). Then 1..2000 lines, each `D|A name type k=v,...`.
Names, types, keys and values contain no spaces or commas. 1 <= attributes per line <= 30.

## Output

Print the plan exactly as specified. No blank lines, single final newline.

## Sample

Input:
```text
ignore tags checksum
D web aws_instance type=t3.micro,ami=ami-0123,tags=team:pay
D db aws_db_instance class=db.t3.micro,multi_az=false
D logs aws_s3_bucket versioning=Enabled
A web aws_instance type=t3.large,ami=ami-0123,tags=team:pay
A db aws_db_instance class=db.t3.micro,multi_az=true
A old aws_security_group name=temp
```

Output:
```text
+ logs (type=aws_s3_bucket)
  versioning = Enabled
~ db
  multi_az: true -> false
~ web
  type: t3.large -> t3.micro
- old (type=aws_security_group)
Plan: 1 to add, 2 to change, 1 to destroy.
```

## Notes

A resource whose type differs is always "to change", even if all attributes match.
Split key=value pairs on commas, not on spaces.
