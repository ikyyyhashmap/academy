# NetworkPolicy Flow Simulator

NetworkPolicy objects are **additive allow-lists**: when any policy in a namespace selects a pod (for ingress or egress) that direction becomes default-deny for that pod, and only the traffic that *some* selecting policy allows gets through. Policies that do not select a pod have no effect on it. This is the usual source of "my pods can't talk after I applied default-deny" incidents: the policy selector missed the pod, or the `from` block used a label no target carries.

## Task

Given pods with labels, IPs and namespaces, and a list of NetworkPolicies, decide for each connection attempt whether it is **allowed**. A flow from pod `src` to pod `dst` on port `port` is allowed when both:

1. **Egress** from `src` is permitted: either no policy selects `src` with `policyTypes` containing `Egress`, or some selecting egress policy has an `egress` rule permitting the destination on that port.
2. **Ingress** to `dst` is permitted: either no policy selects `dst` with `policyTypes` containing `Ingress`, or some selecting ingress policy has an `ingress` rule permitting the source on that port.

A policy **selects** a pod when its `podSelector` matches (all labels; `{}` matches every pod in the policy's namespace) and the pod's namespace equals the policy namespace.

An **ingress rule** permits the source when its `from` list is empty (any source) or contains an entry matching the source: `ipblock <cidr>` (source IP inside the CIDR, except `except` CIDRs), or `ns/<key=value>[,key=value]` (source pod is in that namespace and has all the labels). A rule's `ports` list, if non-empty, must contain the port; if `ports` is `ANY` the rule covers all ports.

An **egress rule** is identical, applied to the destination.

## Input

Line 1: `N` — number of pods (`1 <= N <= 200`). Each: `name ns ip labels` (labels `k=v,...` or `-`).

Line next: `P` — number of policies (`0 <= P <= 100`). Each:
  - `name ns podSelector types`
  - then one line per rule (at least one, both directions covered): `dir from ports` where `dir` is `in` or `out`; `from` is `ANY`, `ipblock <cidr> [except <cidr>,...]` or `ns/<ns>/<labels>` with labels `k=v,...` or `-` for "any pod in the namespace"; `ports` is a comma list or `ANY`. The rule count is implicit: the next line starting with `in ` or `out ` belongs to this policy.

Line next: `Q` — number of flows (`1 <= Q <= 500`). Each: `src dst port`.

## Output

`Q` lines: `ALLOW` or `DENY`.

## Sample
Input:
```text
4
web default 10.0.0.1 app=web
api default 10.0.0.2 app=api
db default 10.0.0.3 app=db
side other 10.0.0.9 app=web
2
default-deny default app=web Ingress,Egress
in ANY 8080
out ns/default/app=api 53
allow-db default app=db Ingress
in ns/default/app=api 5432
out ANY ANY
4
web api 53
web db 5432
api db 5432
side web 8080
```

Output:
```text
ALLOW
DENY
ALLOW
ALLOW
```

## Notes

- Decide egress and ingress independently; the flow is allowed only if both directions pass. Each direction is "deny unless some selecting policy allows".
- Resolve a policy's rules into two lists (in/out) by reading lines until the next line that does not start with `in ` or `out `.
- An empty `from` is written as `ANY`; `ipblock` needs CIDR containment with `except` handling (ipaddress module is allowed). O(P x Q) is expected.
