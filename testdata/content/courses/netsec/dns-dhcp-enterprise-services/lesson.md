# Enterprise DNS & DHCP Services (dnsmasq / BIND9)

## Overview
DNS and DHCP are the foundational control-plane services of every enterprise network. When DHCP scope exhaustion, rogue options, or split-horizon DNS misconfigurations occur, clients fail to obtain IP leases or resolve internal hostnames. In this lab, you will configure `dnsmasq` on `svc-core` to serve DHCP leases (`10.20.30.100–150`) and authoritative internal DNS records (`*.corp.lan`) for `client-a` and `client-b`.

## Learning Objectives
- Configure a DHCPv4 pool with gateway (`option:router`), DNS server (`option:dns-server`), and lease duration.
- Configure authoritative local DNS `A`, `PTR`, and `CNAME` records for an internal domain (`corp.lan`).
- Verify the **DORA** (Discover, Offer, Request, Acknowledge) handshake and lease assignment on Linux clients.
- Troubleshoot DNS resolution using `dig` and `nslookup`.

## Topology
- `svc-core` (`10.20.30.10/24`) — Core DNS/DHCP server (`dnsmasq`).
- `client-a` (`eth1` on `10.20.30.0/24`) — DHCP client 1.
- `client-b` (`eth1` on `10.20.30.0/24`) — DHCP client 2.

## Key Commands & Concepts

### 1. `dnsmasq` DHCP + DNS Configuration
```ini
interface=eth1
bind-interfaces
domain=corp.lan
expand-hosts
dhcp-range=10.20.30.100,10.20.30.150,255.255.255.0,12h
dhcp-option=option:router,10.20.30.1
dhcp-option=option:dns-server,10.20.30.10
address=/portal.corp.lan/10.20.30.10
```

### 2. Verifying Leases & DNS Resolution
```bash
# On client-a: request a DHCP lease
udhcpc -i eth1 -n -q

# Query internal DNS record
dig @10.20.30.10 portal.corp.lan +short
```

## Verification Checklist
- [ ] `client-a` and `client-b` obtain valid IPv4 leases in `10.20.30.100–150`.
- [ ] `portal.corp.lan` resolves to `10.20.30.10` from both clients.
