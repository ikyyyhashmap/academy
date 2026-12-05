# Edge NAT & Stateful Firewalling with nftables

## Overview
Linux `nftables` replaces legacy `iptables`/`ip6tables`/`ebtables` with a unified, atomic, high-performance packet-filtering and NAT framework. In this lab, you will configure an edge router (`fw-edge`) to perform **Source NAT (masquerade)** for an internal LAN (`10.20.30.0/30`), enforce a **stateful** forward policy (`ct state established,related accept`), and allow only explicit ingress/egress services.

## Learning Objectives
- Configure `ip_forward` (`net.ipv4.ip_forward=1`) on a Linux edge router.
- Write an atomic `nftables` ruleset with `inet` filter chains (`input`, `forward`) and `ip` NAT chains (`postrouting`).
- Enforce default-deny `forward` policy while permitting `ct state established,related` return traffic.
- Verify NAT translation and stateful filtering from LAN (`lan-host`) to WAN (`wan-srv`).

## Topology
- `lan-host` / node `lan` (`eth1`: `10.20.30.2/30`) — Internal client behind `fw-edge`.
- `fw-edge` / node `fw` (`eth1`: `10.20.30.1/30`, `eth2`: `172.30.113.1/30`) — Edge router/firewall.
- `wan-srv` / node `wan` (`eth1`: `172.30.113.2/30`) — External server on the simulated WAN.

| Node | Role | Interface | IP Address | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `lan` | LAN-Host | `eth1` | `10.20.30.2/30` | default via `10.20.30.1` |
| `fw` | FW-Edge | `eth1` | `10.20.30.1/30` | LAN side |
| `fw` | FW-Edge | `eth2` | `172.30.113.1/30` | WAN side, masquerade source |
| `wan` | WAN-Server | `eth1` | `172.30.113.2/30` | default via `172.30.113.1` (so replies to the NAT address return) |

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
- [ ] `wan-srv` (`tcpdump -ni eth1 icmp`) sees traffic sourced from `fw-edge` (`172.30.113.1`), not `10.20.30.2`.
- [ ] Unsolicited inbound traffic from `wan-srv` to `lan-host` is dropped by `fw-edge`.

## Common Failure Modes
- `net.ipv4.ip_forward=0` on `fw-edge`: pings die at the firewall although the NAT rule is correct.
- `policy accept` on the `forward` chain: the WAN server can ping the LAN host and the stateful-drop objective fails.
- No `ct state established,related accept`: echo requests leave (NAT works) but replies never return; `tcpdump` on `wan` shows requests with the firewall source but the LAN ping reports 100% loss.
