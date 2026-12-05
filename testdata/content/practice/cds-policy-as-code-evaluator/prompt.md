# Policy-as-Code Evaluator with Expiring Exceptions

Guardrails are written as policies and evaluated in CI before anything is applied. Each policy
matches a resource kind and namespace pattern, requires or forbids labels, and can be waived for a
single resource by an exception that carries an expiry date. An exception that silently never expires
is how policy as code rots, so the evaluator must honour the date.

## Task

Lines are one of:
- `now YYYY-MM-DD` — evaluation date (exactly one line).
- `policy <name> kind=<K|*> ns=<pattern|*> require-label=<k,...> forbid-label=<k,...>` — a key may be
  omitted. `ns` patterns use shell globbing (`*`, `?`, `[seq]`).
- `exception <policy> <ns>/<name> <YYYY-MM-DD>` — the policy is waived for that resource while
  `now <= expiry`.
- `resource <Kind> <ns>/<name> labels=k=v,k=v` — `labels=` may be empty.
For every policy (sorted by name) and every resource (in input order) the policy matches, unless a
valid exception exists, print one `DENY <policy> <ns>/<name> missing label <k>` per required label
absent (in the order listed) and one `DENY <policy> <ns>/<name> forbidden label <k>=<v>` per
forbidden label present (in the order listed). Missing lines come before forbidden lines for the
same (policy, resource) pair. Finally print `RESULT <n> denied`.

## Input

1..300 lines as described. Names are [a-z0-9-]. At most 50 policies and 200 resources.
All dates are valid ISO dates between 2020 and 2100.

## Output

One line per violation, then the RESULT line. Strings compare lexically, so ISO dates sort
chronologically; compare them as strings. Single final newline.

## Sample

Input:
```text
now 2026-03-10
policy require-owner kind=Deployment ns=team-* require-label=owner
policy no-latest kind=Deployment ns=team-* forbid-label=latest
exception require-owner team-a/jobs 2026-03-31
exception no-latest team-a/jobs 2026-03-01
resource Deployment team-a/jobs labels=app=jobs,latest
resource Deployment team-a/api labels=owner=payments
resource Deployment platform/ingress labels=owner=net
resource Deployment team-b/worker labels=latest
```

Output:
```text
DENY require-owner team-b/worker missing label owner
RESULT 1 denied
```

## Notes

Match the kind with exact string or `*`; match namespaces with fnmatch semantics.
An expired exception is simply absent.
