# PCI DSS Cardholder Data Environment Scoping

Everything that stores, processes or transmits cardholder data is in the cardholder data environment (CDE) and must meet all twelve PCI DSS requirement families. Systems that do not touch cardholder data are also in scope when they are connected to a CDE system without adequate segmentation, because they could impact the security of the CDE. Assessors scope the environment by propagating "in scope" from PAN-touching systems across unsegmented connections until nothing changes.

## Task

Read `N` assets `name|pan|segmented|peers`:

- `pan` is `touch` or `none`.
- `segmented` is `yes` or `no` and describes the asset's own connections.
- `peers` is a comma-separated list of asset names it is connected to, or `-`.

An asset is in scope if it touches PAN, or if it is connected to an in-scope asset and its `segmented` is `no`. Apply this rule repeatedly until no new asset becomes in scope.

Print each in-scope asset, sorted by name, as `IN-SCOPE name`. Then print `COUNT n`.

## Input

Line 1: `N`.
Next `N` lines: one asset each. Connections are symmetric: if `a` lists `b` then `b` is connected to `a` even if `b` does not list `a`.

```text
3
web|touch|no|app,db
app|none|no|db
db|touch|yes|-
```

Constraints: `1 <= N <= 2000`. Names are unique, no spaces.

## Output

Sorted in-scope lines followed by the `COUNT` line.

## Sample
Input:
```text
3
web|touch|no|app,db
app|none|no|db
db|touch|yes|-
```

Output:
```text
IN-SCOPE app
IN-SCOPE db
IN-SCOPE web
COUNT 3
```
