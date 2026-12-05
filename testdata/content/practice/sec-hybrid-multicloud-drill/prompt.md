# Multi-Cloud Baseline Control Consistency Report

An organisation runs workloads on-premises and on three cloud providers. Each provider names its logging, encryption and MFA services differently, so the security team normalises them into one baseline control set and checks every account against it. An account is compliant only when every baseline control is present.

## Task

Line 1 gives the required controls as `baseline=logging,encryption,mfa`.

Each of the `N` account lines is `account|provider|control=status|...`. Only the controls listed on the line are considered; a baseline control absent from the line is treated as `no`. `status` is `yes` or `no`.

Print, for each baseline control in the order given: `control percent%` where `percent` is `accounts_with_yes * 100 // N` (integer floor).

Then print each non-compliant account, sorted by account name, as `account provider missing`, where `missing` is the failed controls in baseline order joined by commas.

Finally print `COMPLIANT n` with the number of accounts where every baseline control is `yes`.

## Input

Line 1: the baseline line.
Line 2: `N`.
Next `N` lines: one account per line.

```text
baseline=logging,encryption
2
prod-a|aws|logging=yes|encryption=yes
prod-b|gcp|logging=yes
```

Constraints: `1 <= N <= 2000`, 1 to 8 baseline controls, account names unique, no spaces.

## Output

Lines as described. No trailing spaces.

## Sample
Input:
```text
baseline=logging,encryption
2
prod-a|aws|logging=yes|encryption=yes
prod-b|gcp|logging=yes
```

Output:
```text
logging 100%
encryption 50%
prod-b gcp encryption
COMPLIANT 1
```
