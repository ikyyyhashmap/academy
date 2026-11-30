# Stateless Firewall ACL Evaluator

Implement a first-match stateless firewall ACL evaluator for IPv4 packets.

## Input Format
- Line 1: `R` (number of ACL rules).
- Next `R` lines: `ACTION SRC_CIDR DST_PORT`
  - `ACTION`: `ALLOW` or `DENY`
  - `SRC_CIDR`: IPv4 CIDR (e.g. `10.0.0.0/8` or `0.0.0.0/0`)
  - `DST_PORT`: `*` (matches any port) or an integer port `1..65535`
- Next line: `P` (number of packets).
- Next `P` lines: `SRC_IP DST_PORT`

## Rules
Evaluate each packet against the rules in order. Output the `ACTION` of the first matching rule. If no rule matches, output `DENY` (implicit deny).

## Output Format
Print `P` lines, each `ALLOW` or `DENY`.
