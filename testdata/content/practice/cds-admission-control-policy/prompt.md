# Admission Policy Dry-Run: Audit, Warn and Enforce

A policy that is switched straight to Enforce in production is an outage waiting for the first
workload that violates it. Admission controllers therefore expose the same policy in three modes:
Audit records what would be blocked, Warn tells the submitter but admits the request, Enforce
denies it. This evaluator replays a stream of admission requests against a policy set so the
team can see what each mode would have done before enabling it cluster-wide.

## Task

Line 1: P (0 <= P <= 50). Next P lines: `<name> [kind=<K|*>] [image=<glob,...>] rule=<attr>=<value>[,...]`.
A policy without `kind` matches every kind; without `image` every image. Then events in order:
- `mode <Audit|Warn|Enforce>` — switch the enforcement mode (initial mode is Audit); print
  `MODE <mode>`.
- `<Kind> <name> <image> [attr=value ...]` — an admission request. A policy matches the request if
  the kind matches, the image matches at least one of its glob patterns (fnmatch), and any of the
  policy's `rule` pairs equals the request's attribute of that name. Print:
  - `<name> ALLOWED` if no policy matches.
  - Audit: `<name> AUDIT <policy names, comma separated, in policy order>`.
  - Warn: `<name> WARN <names>` then a second line `<name> ALLOWED`.
  - Enforce: `<name> DENIED <names>`.

## Input

Then 1..2000 events. Kind is a capitalised Kubernetes kind; names and images contain no spaces.
Attributes are key=value tokens. Lines are at most 300 chars.

## Output

One line per event (two for Warn with violations), in event order. No blank lines, single final newline.

## Sample

Input:
```text
2
no-latest kind=Pod image=*,rule=tag=latest
no-priv kind=* image=docker.io/*,rule=privileged=true
mode Audit
Pod web docker.io/library/nginx tag=stable
Pod app docker.io/library/redis tag=latest
mode Warn
Deployment job ghcr.io/acme/worker privileged=true
mode Enforce
Pod app docker.io/library/redis tag=latest
Deployment job ghcr.io/acme/worker privileged=false
```

Output:
```text
MODE Audit
web ALLOWED
app ALLOWED
MODE Warn
job ALLOWED
MODE Enforce
app ALLOWED
job ALLOWED
```

## Notes

`rule=` must be present on every policy and lists what is forbidden.
A request that violates several policies lists all of them.
