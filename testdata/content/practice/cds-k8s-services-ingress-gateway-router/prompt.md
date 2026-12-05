# Gateway API HTTPRoute Router Simulator

Ingress controllers and Gateway API implementations route each request by matching `HTTPRoute` rules. Rule precedence is specified, not incidental: the most specific **hostname** match wins first; among rules for that host, the longest matching path prefix wins; ties on prefix length are broken by exact-match beating prefix-match, then by rule order. Getting this wrong sends traffic to the wrong backend during a migration, so a router simulator is the standard way to test a route table before applying it.

## Task

Given a set of hosts and HTTPRoute rules and a list of requests, print the backend each request is sent to, or `NONE` if no rule matches.

**Host matching** (most specific wins):
- `*` matches any host (wildcard).
- `*.example.com` matches `a.example.com` and `a.b.example.com` but not `example.com`.
- `api.example.com` matches only that exact host.
- A request's host is resolved to the single most specific host rule: exact > wildcard-label (`*.x`) > `*`. Longer wildcards beat shorter ones (`*.a.example.com` beats `*.example.com`). If two host patterns have equal specificity the one appearing earlier in the input wins. Only rules of the chosen host pattern are candidates.

**Path matching** within the chosen host: a rule matches when the path equals the rule path exactly, or the path starts with the rule path followed by `/` (or the rule path is `/`). Precedence: exact match first; otherwise the longest matching path; otherwise earliest rule. Rules with the same path on the same host keep input order.

## Input

Line 1: `R` — number of rules (`1 <= R <= 200`).

Next `R` lines: `host path backend` (host, path, backend contain no whitespace; path starts with `/`).

Line `R+2`: `Q` — number of requests (`1 <= Q <= 2000`).

Next `Q` lines: one `host path` per request.

## Output

`Q` lines: backend name or `NONE` for each request, in input order.

## Sample
Input:
```text
5
*.example.com /api api-svc
*.example.com / web-svc
api.example.com /api/v1 api-v1
* / fallback
example.com / root
7
api.example.com /api/v1/users
api.example.com /api
www.example.com /api/x
www.example.com /
a.b.example.com /deep
other.org /
example.com /api
```

Output:
```text
api-v1
NONE
api-svc
web-svc
web-svc
fallback
root
```

## Notes

- Resolve the host once per request, then run path matching only over rules of that host pattern.
- Specificity ordering is exact > longer wildcard > shorter wildcard > `*`; compare wildcards by their suffix length (`*.a.example.com` has a longer suffix than `*.example.com`).
- O(Q x R) is expected; R is small enough that no index is needed.
