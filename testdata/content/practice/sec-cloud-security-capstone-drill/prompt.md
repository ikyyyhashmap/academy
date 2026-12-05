# Landing Zone Guardrail Policy Evaluation

A cloud landing zone enforces guardrails as policies evaluated over every account, region and resource in an organisation. A policy is a list of conditions over resource attributes; a resource violates the policy when every condition matches. The central security account collects the inventory and evaluates the preventive guardrails (policy-as-code) before the detective ones (finding generation) run.

## Task

Read `P` policies `name|severity|effect|conditions` where effect is `deny` or `audit`, and conditions is a `;`-separated list of `key op value`. Ops:

- `eq`: attribute equals value.
- `ne`: attribute differs from value.
- `in`: attribute is one of the comma-separated values.
- `gt` / `lt`: integer attribute comparison; if the attribute is missing or not an integer, the condition fails.
- `exists`: attribute is present (value field is ignored, write `-`).

Line `P+1`: `R`, then `R` resources `id|account|attr=value|attr=value...`. Missing attributes make `eq`/`ne`/`in` fail (for `ne`, a missing attribute fails as well).

For each resource, evaluate all policies in input order. Print `Finding` lines: `FINDING resource policy severity effect`.

Then print per account, sorted by account name: `ACCOUNT account deny n audit m`, and finally `BLOCK-DEPLOY account` for every account with at least one `deny` finding, sorted by account name (deduplicated). If no account has a deny finding print `BLOCK-DEPLOY none`.

## Input

Line 1: `P`.
Next `P` lines: policies.
Line `P+1`: `R`.
Next `R` lines: resources.

```text
1
no-public-buckets|high|deny|type eq s3;public eq yes
2
b1|prod|type=s3|public=yes
b2|prod|type=s3|public=no
```

Constraints: `1 <= P <= 50`, `1 <= R <= 2000`. Ids, accounts and keys are single words. Values contain no `|`, `;` or `=`.

## Output

Lines as described. Single spaces.

## Sample
Input:
```text
1
no-public-buckets|high|deny|type eq s3;public eq yes
2
b1|prod|type=s3|public=yes
b2|prod|type=s3|public=no
```

Output:
```text
FINDING b1 no-public-buckets high deny
ACCOUNT prod deny 1 audit 0
BLOCK-DEPLOY prod
```
