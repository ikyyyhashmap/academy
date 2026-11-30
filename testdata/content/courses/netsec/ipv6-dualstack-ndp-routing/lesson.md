# IPv6 Dual-Stack, NDP & Static/OSPFv3 Routing

## Overview
Modern enterprise and ISP networks run dual-stack IPv4 and IPv6. Unlike IPv4's ARP, IPv6 relies on **Neighbor Discovery Protocol (NDP)** over ICMPv6 multicast (`ff02::1:ff00:0/104`) for address resolution, Router Advertisements (RA), and Duplicate Address Detection (DAD). Blocking ICMPv6 or misconfiguring link-local next-hops breaks IPv6 connectivity even when addresses look correct.

## Learning Objectives
- Configure dual-stack IPv4 + IPv6 interfaces on Linux and FRRouting (`vtysh`).
- Inspect IPv6 Neighbor Discovery cache (`ip -6 neigh show`) and link-local addresses (`fe80::/10`).
- Enable IPv6 forwarding (`net.ipv6.conf.all.forwarding=1`) and configure OSPFv3 (`router ospf6`) or static IPv6 routes.
- Verify end-to-end IPv6 reachability with `ping -6` and `traceroute6`.

## Topology
- **R1-Edge** ↔ **R2-Core** ↔ **SRV1-DualStack**
- Transit link `R1`–`R2`: `2001:db8:12::/64` (and `172.30.12.0/30`).
- Server LAN `R2`–`SRV1`: `2001:db8:20::/64` (and `10.20.0.0/24`).

## Key Commands

### 1. Inspecting IPv6 Addressing & NDP
```bash
# Show IPv6 addresses and scopes (global vs. link)
ip -6 addr show

# Show IPv6 Neighbor Discovery table (equivalent to ARP)
ip -6 neigh show

# Show IPv6 routing table
ip -6 route show
```

### 2. Configuring OSPFv3 in FRR (`vtysh`)
```text
interface eth1
 ipv6 ospf6 area 0.0.0.0
!
router ospf6
 ospf6 router-id 1.1.1.1
```
Verify OSPFv3 neighbors:
```text
show ipv6 ospf6 neighbor
show ipv6 route ospf6
```

## Verification Checklist
- [ ] `ip -6 neigh show` shows `REACHABLE` or `STALE` NDP entries across transit links.
- [ ] `R1-Edge` and `R2-Core` form an OSPFv3 `Full` adjacency.
- [ ] `R1-Edge` can `ping -6` `SRV1-DualStack` (`2001:db8:20::10`) while IPv4 connectivity remains intact.
- [ ] Click **Check Results** to run `grade.sh` and verify all objectives.
