# Service Control Policy Guardrail Evaluator

AWS Organizations Service Control Policies (SCP) and Azure Policy act as **guardrails** that filter the maximum permissions available to principals in an account. An SCP never *grants* anything: a request is allowed only when **every** SCP applied to the account (the organization root, each OU on the path, and the account itself) allows it. SCPs use the same statement grammar as IAM policies (`Effect`, `Action`, `Resource`, optional `Condition`, optional `NotAction`/`NotResource`), and the organisation's effective policy is the intersection of all levels. A request that passes IAM but fails an SCP is silently denied, which is why landing zones validate every request against the full policy chain before deployment.

## Task

Evaluate `Q` requests against the policy chain of one account. Print `ALLOW` or `DENY` for each.

**Statement semantics** (IAM-style, for the chain):

- A request **matches** a statement when: `Action` pattern matches (exact, or `*` wildcard anywhere; `s3:*` matches every `s3` action), `Resource` pattern matches the ARN (same wildcard rule), and `Condition` (if present) holds. `NotAction` means "matches when the action does **not** match any listed pattern"; `NotResource` is the same for resources.
- A matching statement with `Effect: Allow` contributes an allow; `Deny` contributes a deny. A level that has statements but produces no matching Allow is a **deny** (a deny-only SCP blocks every action — the classic landing-zone mistake).
- At each policy level, the request is allowed when there is at least one matching Allow and **no** matching Deny. A policy with no statements at that level allows everything.
- The chain result is **ALLOW** only when every level allows. The root level is implicit: if the root SCP is not provided, treat it as allow-all.

**Condition** supports `StringEquals`, `StringLike` (wildcard) and `IpAddress` (CIDR containment, `aws:SourceIp`) on a context key, with an `aws:MultiFactorAuthPresent` boolean key compared as the strings `true`/`false`. All keys in one condition block must hold (AND).

## Input

Line 1: `L` — number of policy levels (`1 <= L <= 5`). For each level:
  - a line `level <name>` (`root`, `ou-<x>`, or `account-<id>`);
  - a line `S` — statement count (`0 <= S <= 20`), then `S` lines:
    `effect actionSpec resourceSpec [condition ...]`
    - `actionSpec` is `a:<pat>,<pat>` or `na:<pat>,...` (NotAction);
    - `resourceSpec` is `r:<pat>` or `nr:<pat>`;
    - `condition` is optional: `c:<Key>=<Op>:<v1>,<v2>` e.g. `c:aws:RequestedRegion=StringEquals:us-east-1,eu-west-1`.

Line `L...`: `C` — number of context pairs (`0 <= C <= 10`), then `C` lines `key value` (request context, fixed for all requests).

Line next: `Q` — number of requests (`1 <= Q <= 200`). Each: `action resource`.

## Output

`Q` lines: `ALLOW` or `DENY`.

## Sample
Input:
```text
3
level root
2
Deny a:* r:* c:aws:RequestedRegion=StringEquals:cn-north-1
Allow a:* r:*
level ou-prod
2
Allow a:* r:*
Deny a:ec2:* r:* c:aws:MultiFactorAuthPresent=StringEquals:false
level account-1
2
Allow a:s3:*,dynamodb:* r:*
Allow a:ec2:* r:arn:aws:ec2:us-east-1:1:instance/*
2
aws:RequestedRegion us-east-1
aws:MultiFactorAuthPresent false
6
s3:GetObject arn:aws:s3:::prod-bucket/a
ec2:StartInstances arn:aws:ec2:us-east-1:1:instance/i-1
dynamodb:GetItem arn:aws:dynamodb:us-east-1:1:table/t
iam:CreateUser arn:aws:iam::1:user/u
s3:GetObject arn:aws:s3:::other-bucket/a
ec2:DescribeInstances arn:aws:ec2:us-east-1:1:instance/i-1
```

Output:
```text
ALLOW
DENY
ALLOW
DENY
ALLOW
DENY
```

## Notes

- Evaluate each policy independently and AND the results; an empty policy (no statements) is allow-all at that level.
- Match semantics: a pattern with `*` is a glob (`fnmatch` without character classes — translate `*` to regex `.*` and anchor it). `NotAction`/`NotResource` invert the match.
- Condition values are comma-separated and OR-ed within one key; multiple condition keys are AND-ed. O(L x S x Q).
