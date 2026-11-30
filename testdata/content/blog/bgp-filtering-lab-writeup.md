---
slug: bgp-filtering-lab-writeup
title: "BGP Peering & Route Filtering Lab Writeup"
kind: writeup
author: Academy Network Team
published_at: 2026-11-30
read_minutes: 6
tags: [networking, bgp, frr, writeup]
linked_unit_slug: bgp-peering-route-filtering
summary: How to configure prefix-lists and route-maps in FRRouting to prevent route leaks and enforce clean eBGP peering policies.
---

# BGP Peering & Route Filtering Lab Writeup

Unfiltered eBGP sessions are a leading cause of internet-scale route leaks and blackholes. Every external peering session should enforce explicit inbound and outbound prefix policies.

## Applying Prefix-Lists in FRR

```text
ip prefix-list CUSTOMER-IN seq 10 permit 198.51.100.0/24 le 24
ip prefix-list CUSTOMER-IN seq 20 deny any
!
route-map RM-CUSTOMER-IN permit 10
 match ip address prefix-list CUSTOMER-IN
```

Bind the route-map to the neighbor under `address-family ipv4 unicast` and verify with `show bgp ipv4 unicast neighbors <ip> received-routes`.

## Lab Walkthrough

Complete the topology and verify route filtering in [BGP Peering & Route Filtering](/workspace/bgp-peering-route-filtering).
