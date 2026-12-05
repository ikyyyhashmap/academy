# Enterprise DNS & DHCP Services (dnsmasq / BIND9)

## Overview
DNS and DHCP are the foundational control-plane services of every enterprise network. When DHCP scope exhaustion, rogue options, or split-horizon DNS misconfigurations occur, clients fail to obtain IP leases or resolve internal hostnames. In this lab, you will configure `dnsmasq` on `svc-core` to serve DHCP leases (`10.20.30.100–150`) and authoritative internal DNS records (`*.corp.lan`) for `client-a` and `client-b`.

## Learning Objectives
- Configure a DHCPv4 pool with gateway (`option:router`), DNS server (`option:dns-server`), and lease duration.
- Configure authoritative local DNS `A`, `PTR`, and `CNAME` records for an internal domain (`corp.lan`).
- Verify the **DORA** (Discover, Offer, Request, Acknowledge) handshake and lease assignment on Linux clients.
- Troubleshoot DNS resolution using `dig` and `nslookup`.

## Topology
| Node | Role | Interface | IP Address | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `svc` | Core-DNS-DHCP | `lo` | `10.20.30.10/32` | DNS identity; A record target for `portal.corp.lan` |
| `svc` | Core-DNS-DHCP | `eth1` | `172.30.30.1/30` | to client-a |
| `svc` | Core-DNS-DHCP | `eth2` | `172.30.31.1/30` | to client-b |
| `ca` | Client-A | `eth1` | DHCP (`172.30.30.100` pool) | `udhcpc -i eth1 -n -q` |
| `cb` | Client-B | `eth1` | DHCP (`172.30.31.100` pool) | `udhcpc -i eth1 -n -q` |

> Note: a /30 link cannot carry `.100`, so the dynamic pool is moved to a second
> address on each client link: configure `eth1` with a /24 mask **on the server
> only** so the pool `172.30.30.100-172.30.30.149` is on-link for `udhcpc`. The
> server's own `eth1` address stays `172.30.30.1`. (dnsmasq serves the pool as a
> /24 lease mask; the kernel /30 is sufficient because the client and server
> share the link and the router option points at the server.)

## Key Commands & Concepts

### 1. `dnsmasq` DHCP + DNS Configuration
```ini
interface=eth1
interface=eth2
bind-interfaces
domain=corp.lan
expand-hosts
dhcp-range=eth1,172.30.30.100,172.30.30.149,255.255.255.0,12h
dhcp-range=eth2,172.30.31.100,172.30.31.149,255.255.255.0,12h
dhcp-option=option:router,172.30.30.1
dhcp-option=option:dns-server,172.30.30.1
address=/portal.corp.lan/10.20.30.10
ptr-record=10.20.30.10,portal.corp.lan
```
The `ip addr add 10.20.30.10/32 dev lo` on `svc` is the A-record target; `dig @172.30.30.1 portal.corp.lan` returns it.

### 2. Verifying Leases & DNS Resolution
```bash
# On client-a: request a DHCP lease
udhcpc -i eth1 -n -q

# Query internal DNS record (server link address)
dig @172.30.30.1 portal.corp.lan +short
dig @172.30.30.1 -x 10.20.30.10 +short
```

## Verification Checklist
- [ ] `client-a` and `client-b` obtain valid IPv4 leases in their link pool (`172.30.30.100-149`, `172.30.31.100-149`) with default route via the server link address.
- [ ] `portal.corp.lan` resolves to `10.20.30.10` from both clients (A and PTR).

## Common Failure Modes
- `dhcp-range` without an interface on a two-interface dnsmasq: leases are offered on both links from one pool and the second client gets a wrong-subnet address.
- `bind-interfaces` missing on a multi-homed server: dnsmasq binds the wildcard and `dig @172.30.30.1` from `client-b` fails.
- Forgetting `udhcpc` on `client-b`: the grader checks both clients.
