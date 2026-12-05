# Capstone Platform: Admission, Secrets and Quota Evaluator

An internal platform exposes a self-service onboarding path: teams submit workloads into a
tenant (namespace) and the platform's admission layer decides whether the workload may run.
In production this decision is spread across validating admissions, secret injection and
ResourceQuota admission plugins. Here you build the single deterministic decision function
that all of those must agree on, so the answer can be unit-tested and audited.

## Task

Read the platform's quota table, its secret catalogue and a batch of workloads submitted in
order. For each workload decide `ALLOW` or `DENY` applying the policies below in the listed
order. A workload is admitted only if no policy denies it.

1. `image-tag`: the image must carry an explicit tag and the tag must not be `latest`.
   The tag is the text after the last `:` in the image string. No `:` or an empty tag fails.
2. `resources`: `cpu` (millicores) must be > 0 and `mem` (MiB) must be > 0.
3. `host-network`: `hostnet` must be 0.
4. `privileged`: `priv` must be 0.
5. `secret-missing`: if `secret` is not `-`, a secret with that name must exist in the catalogue.
6. `secret-scope`: if the secret exists, its scope must be `shared` or exactly the workload's
   tenant. A secret scoped to another tenant is not injectable.
7. `tenant-unknown`: the tenant must have an entry in the quota table.

All of policies 1–7 are evaluated; every violated policy contributes its reason, comma-joined
in policy order. If the tenant is unknown, stop there (no quota check). Otherwise apply the
quota check to workloads that passed 1–7: add `cpu * replicas`, `mem * replicas` and
`replicas` to the tenant's running totals; if any total would exceed its maximum the workload
is `DENY` with exactly one reason: `quota-cpu`, `quota-memory` or `quota-pods` (first exceeded
in that order) and the totals are left unchanged.

After the batch, print one usage line per known tenant.

## Input

```text
Q
<tenant> <cpu_max> <mem_max> <pods_max>          (Q lines)
S
<name> <scope>                                   (S lines, scope is shared or a tenant name)
W
<name> <tenant> <cpu> <mem> <replicas> <image> <secret> <hostnet> <priv>   (W lines)
```

Constraints: `1 <= Q <= 200`, `0 <= S <= 500`, `1 <= W <= 2000`. All integers are `>= 0` and
`<= 10^6`. Tenant, secret and workload names are `[a-z0-9-]{1,32}` and unique per table.
`hostnet` and `priv` are `0` or `1`. Images contain no whitespace.

## Output

For each workload, in input order, one line:

```text
<name> ALLOW
<name> DENY <reason>[,<reason>...]
```

Then for each known tenant sorted by name:

```text
tenant <name> cpu=<used>/<max> mem=<used>/<max> pods=<used>/<max>
```

No trailing spaces, single newline at the end of every line.

## Sample

Input:
```text
2
billing 2000 4096 10
shop 500 1024 4
2
db-pass billing
tls-shared shared
5
web shop 100 128 2 registry.internal/team/web:v1.2.0 tls-shared 0 0
worker billing 256 512 3 registry.internal/w:latest - 0 0
api shop 200 256 3 registry.internal/api:v3 db-pass 0 0
cron billing 0 64 1 registry.internal/cron:v2 tls-shared 0 1
batch billing 700 1024 3 registry.internal/batch:v2 - 0 0
```

Output:
```text
web ALLOW
worker DENY image-tag
api DENY secret-scope
cron DENY resources,privileged
batch DENY quota-cpu
tenant billing cpu=0/2000 mem=0/4096 pods=0/10
tenant shop cpu=200/500 mem=256/1024 pods=2/4
```

## Notes

- Quota is checked against totals that only include previously admitted workloads.
- O(Q + S + W) is expected; a linear scan of the secret catalogue per workload is acceptable
  at these sizes but a dictionary is the natural shape.
