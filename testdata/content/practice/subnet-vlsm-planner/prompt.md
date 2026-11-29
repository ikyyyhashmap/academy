# VLSM Subnet Planner

Given a base IPv4 CIDR block and a list of subnet host requirements, allocate minimal non-overlapping Variable Length Subnet Mask (VLSM) blocks.

## Input Format
- Line 1: Base CIDR block (e.g. `192.168.10.0/24`)
- Line 2: Integer `N` (`1 <= N <= 64`)
- Next `N` lines: `<name> <required_hosts>` (`1 <= required_hosts <= 1000000`)

## Allocation Rules
1. Each subnet requiring `H` usable hosts needs `H + 2` total IPv4 addresses (including network and broadcast). Choose the smallest power-of-two block `2^(32 - p) >= H + 2` with prefix `p <= 30`.
2. Allocate subnets in **descending order of `required_hosts`** (tie-break by original input order).
3. Assign the lowest available aligned CIDR block within the base network.
4. If any subnet cannot fit within the base CIDR, output a single line: `INSUFFICIENT`.

## Output Format
If all subnets fit, output `N` lines in the **original input order**, each formatted as:
`<name> <network_ip>/<prefix>`

## Example
**Input**
```
192.168.10.0/24
3
eng 50
sales 25
mgmt 10
```
**Output**
```
eng 192.168.10.0/26
sales 192.168.10.64/27
mgmt 192.168.10.96/28
```
