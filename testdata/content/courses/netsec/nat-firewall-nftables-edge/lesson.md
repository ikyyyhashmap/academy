# Edge NAT & Stateful Firewalling with nftables

## Overview
Linux `nftables` replaces legacy `iptables`/`ip6tables`/`ebtables` with a unified, atomic, high-performance packet-filtering and NAT framework. In this lab, you will configure an edge router (`fw-edge`) to perform **Source NAT (masquerade)** for an internal LAN (`10.10.20.0/24`), enforce a **stateful** forward policy (`ct state established,related accept`), and allow only explicit ingress/egress services.

## Learning Objectives
- Configure `ip_forward` (`net.ipv4.ip_forward=1`) on a Linux edge router.
- Write an atomic `nftables` ruleset with `inet` filter chains (`input`, `forward`) and `ip` NAT chains (`postrouting`).
- Enforce default-deny `forward` policy while permitting `ct state established,related` return traffic.
- Verify NAT translation and stateful filtering from LAN (`lan-host`) to WAN (`wan-srv`).

## Topology
- `lan-host` (`10.10.20.10/24`) — Internal client behind `fw-edge`.
- `fw-edge` (`eth1`: `10.10.20.1/24`, `eth2`: `203.0.113.1/30`) — Edge router/firewall.
- `wan-srv` (`203.0.113.2/30`) — External server on the simulated WAN.

## Key Commands & Concepts

### 1. Enable IPv4 Forwarding
```bash
sysctl -w net.ipv4.ip_forward=1
```

### 2. Minimal Stateful `nftables` Ruleset
```nft
flush ruleset

table inet filter {
  chain forward {
    type filter hook forward priority 0; policy drop;
    ct state established,related accept
    iifname "eth1" oifname "eth2" tcp dport { 80, 443 } accept
    iifname "eth1" oifname "eth2" icmp type echo-request accept
  }
}

table ip nat {
  chain postrouting {
    type nat hook postrouting priority 100; policy accept;
    oifname "eth2" masquerade
  }
}
```
Apply atomically with `nft -f /etc/nftables.conf` and inspect with `nft list ruleset`.

## Verification Checklist
- [ ] `lan-host` can reach `wan-srv` over ICMP and HTTP/HTTPS.
- [ ] `wan-srv` sees traffic sourced from `fw-edge` (`203.0.113.1`), not `10.10.20.10`.
- [ ] Unsolicited inbound traffic from `wan-srv` to `lan-host` is dropped by `fw-edge`.
