# X.509 Certificate Chain & Expiry Checker

Validate a certificate chain's linkage, validity window, and root trust anchor.

## Input Format
- Line 1: `now` (integer Unix timestamp).
- Line 2: `T` (number of trusted root subjects), followed by `T` lines each containing a trusted root subject name.
- Next line: `C` (number of certificates in the chain, ordered leaf -> intermediate -> root).
- Next `C` lines: `subject issuer not_before not_after` (space-separated tokens, `not_before` and `not_after` are integers).

## Validation Rules
Output `VALID` if all of the following hold:
1. `C >= 1`.
2. Every certificate satisfies `not_before <= now <= not_after`.
3. For every `i` from `0` to `C - 2`, `cert[i].issuer == cert[i+1].subject`.
4. `cert[C-1].issuer` is in the trusted root subjects set.

Otherwise, output `INVALID`.
