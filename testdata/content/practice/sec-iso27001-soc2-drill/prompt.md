# ISMS Statement of Applicability and SOC 2 Coverage

An organisation runs one control set that serves two frameworks: ISO/IEC 27001 Annex A (controls are either applicable or not, and applicable ones must be implemented) and SOC 2 Trust Services Criteria (each control can support one or more criteria such as CC6 or CC7). Before an audit, the compliance team derives two artefacts from the control register: the gaps in the Statement of Applicability, and the Trust Services Criteria that no implemented control supports.

## Task

Read `N` controls `id|iso|soc2|status`:

- `iso` is `yes` (applicable) or `no`.
- `soc2` is a comma-separated list of criteria (e.g. `CC6,CC7`) or `-` for none.
- `status` is `implemented`, `partial` or `missing`.

Print:

1. For every control with `iso=yes` and `status` not `implemented`: `SOA-GAP id status`, sorted by id.
2. For every criterion that appears on at least one control but has no control with `status=implemented` listing it: `TSC-GAP criterion`, sorted by criterion name.
3. `ISO-COVERAGE p%` where `p = implemented_iso * 100 // applicable_iso` (floor). If no control is ISO applicable print `ISO-COVERAGE 100%`.
4. `SOC2-COVERAGE p%` where `p = implemented_soc2_controls * 100 // soc2_controls`. Controls are counted, not criteria. If no control lists a criterion print `SOC2-COVERAGE 100%`.

## Input

Line 1: `N`.
Next `N` lines: one control each.

```text
3
A.5.1|yes|CC1|implemented
A.5.15|yes|CC6,CC7|partial
OPS-7|no|CC6|implemented
```

Constraints: `1 <= N <= 500`. Criteria names are `CC1`..`CC9`. Ids are unique.

## Output

Lines as described in the order above, no blank lines.

## Sample
Input:
```text
3
A.5.1|yes|CC1|implemented
A.5.15|yes|CC6,CC7|partial
OPS-7|no|CC6|implemented
```

Output:
```text
SOA-GAP A.5.15 partial
TSC-GAP CC7
ISO-COVERAGE 50%
SOC2-COVERAGE 66%
```
