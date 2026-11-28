---
slug: ojm-2026-kuis-routing-pbr
title: "Ringkasan Kuis OJM 2026: Static, Recursive Failover, ECMP & PBR"
kind: guide
author: Rizky Setyamukti
published_at: 2026-11-28
read_minutes: 6
tags: [mikrotik, routing, pbr, ecmp]
linked_unit_slug: routeros-static-recursive-routing
summary: Intisari 50 soal kuis dasar jaringan, static routing, recursive gateway, ECMP, dan mangle PBR pada RouterOS v6.
---

# Ringkasan Kuis OJM 2026: Static, Recursive Failover, ECMP & PBR

## 1. Dasar IP, NAT & Firewall Input
- `masquerade` dipakai untuk akses internet dengan IP publik dinamis; `allow-remote-requests=yes` wajib agar router bisa jadi DNS resolver LAN.
- `chain=input connection-state=established,related action=accept` diletakkan di urutan awal agar paket balasan tidak terkena rule drop.

## 2. Recursive Gateway & ECMP
- **Illusion of connectivity:** Link fisik *up* dan gateway lokal *reachable*, tapi internet mati.
- **Solusi:** Host-route probe ke IP publik (mis. `8.8.8.8`) dengan `scope=10` + default route `gateway=8.8.8.8 target-scope=30`.
- **Failover** = `distance` berbeda; **Load balancing (ECMP)** = `distance` sama dengan beberapa gateway.

## 3. PBR (Policy-Based Routing)
Alur PBR RouterOS v6: **`mangle mark-routing` → `/ip route` dengan `routing-mark` → `/ip route rule`**.
