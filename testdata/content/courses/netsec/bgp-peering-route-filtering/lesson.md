# BGP Peering & Route Filtering (FRR)

## Overview
Border Gateway Protocol (BGP) is the routing backbone of the Internet and multi-ASN datacenter fabrics. Unlike IGPs (OSPF/IS-IS), BGP relies on explicit policy—**prefix-lists**, **AS-path filters**, and **route-maps**—to control which prefixes are advertised and accepted between Autonomous Systems.

## Learning Objectives
- Establish eBGP peering between three autonomous systems (`AS 65001`, `AS 65002`, `AS 65003`) using FRRouting (`vtysh`).
- Diagnose common eBGP session failures: ASN mismatch, wrong `neighbor` IP, or missing `update-source`.
- Implement inbound and outbound `ip prefix-list` + `route-map` policies to prevent transit leaks and filter bogon/unauthorized prefixes.
- Verify BGP `Established` state and RIB/FIB installation (`show bgp summary`, `show ip route bgp`).

## Topology
- **R1-Customer (`AS 65001`)** ↔ **R2-ISP (`AS 65002`)** ↔ **R3-Peer (`AS 65003`)**
- `R1-Customer` originates `10.100.1.0/24` and must **not** become a transit AS.
- `R3-Peer` originates `10.300.0.0/24` (invalid/unauthorized) and `198.51.100.0/24` (valid).

## Key Commands (`vtysh`)

### 1. Checking BGP Session State
```text
show bgp summary
show bgp neighbors 172.30.12.2
```
Look for `State/PfxRcd` showing a numeric prefix count (e.g., `1`) rather than `Idle`, `Connect`, or `Active`.

### 2. Configuring Prefix-Lists & Route-Maps
```text
ip prefix-list ALLOW-R1-OUT seq 10 permit 10.100.1.0/24
!
route-map RM-R1-OUT permit 10
 match ip address prefix-list ALLOW-R1-OUT
!
router bgp 65001
 neighbor 172.30.12.2 route-map RM-R1-OUT out
```
After updating a BGP policy, trigger a soft reconfiguration:
```text
clear bgp * soft
```

## Verification Checklist
- [ ] `R1-Customer` ↔ `R2-ISP` and `R2-ISP` ↔ `R3-Peer` eBGP sessions are `Established`.
- [ ] `R1-Customer` advertises `10.100.1.0/24` and receives `198.51.100.0/24`.
- [ ] Unauthorized/bogon prefixes are filtered at `R2-ISP` inbound.
- [ ] Click **Check Results** to run `grade.sh` and verify all objectives.
