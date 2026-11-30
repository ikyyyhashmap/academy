---
slug: nftables-edge-firewall-guide
title: "Building a Stateful Edge Firewall & NAT Gateway with nftables"
kind: guide
author: Academy Network Team
published_at: 2026-11-30
read_minutes: 7
tags: [networking, nftables, firewall, nat, guide]
linked_unit_slug: nat-firewall-nftables-edge
summary: Practical guide to structuring inet filter and ip nat tables in nftables for clean perimeter security and masquerading.
---

# Building a Stateful Edge Firewall & NAT Gateway with nftables

`nftables` unifies IPv4, IPv6, and ARP packet filtering under a single atomic ruleset. For edge routers, separating stateful forwarding policy from source NAT keeps rulesets readable and safe to reload.

## 1. Stateful Filter Table (`inet`)

Always accept `ct state established,related` first, drop `invalid` packets, and apply explicit ingress/forward allow rules before the default-drop policy.

```nft
table inet edge_filter {
    chain forward {
        type filter hook forward priority filter; policy drop;
        ct state established,related accept
        ct state invalid drop
        iifname "eth1" oifname "eth0" accept
    }
}
```

## 2. Source NAT (`ip nat`)

Attach `masquerade` to `postrouting` on the WAN interface (`eth0`) so internal RFC1918 subnets can reach upstream networks without leaking private addresses.
