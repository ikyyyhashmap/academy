---
slug: ojm-2026-bank-soal-ospf
title: "Ringkasan Bank Soal OJM 2026: OSPF Troubleshooting (80 Soal)"
kind: guide
author: Rizky Setyamukti
published_at: 2026-11-28
read_minutes: 8
tags: [mikrotik, ospf, ojm2026]
linked_unit_slug: ospf-neighbor-troubleshooting
summary: Rangkuman pola kasus tersering dari 80 soal OSPF MikroTik RouterOS v6 untuk persiapan OJM 2026.
---

# Ringkasan Bank Soal OJM 2026: OSPF Troubleshooting

## 1. Neighbor Problem & Adjacency
- **`ExStart` ↔ `Down` terus menerus:** Cek **perbedaan MTU** pada interface peer.
- **Unidirectional (`Init` di satu sisi, kosong di sisi lain):** Sisi yang kosong memblokir **IP protocol 89 (`ospf`)** pada `chain=input` firewall.
- **`mismatch authentication key id`:** Samakan `authentication-key-id` pada `/routing ospf interface`.
- **Broadcast subnet mask berbeda:** Meskipun ICMP ping jalan, OSPF broadcast memvalidasi subnet mask di dalam paket Hello.

## 2. Router-ID, Passive & NBMA
- **Router-ID otomatis:** IP tertinggi pada interface *running* dengan prioritas **bridge/loopback**.
- **`passive=yes`:** Tidak mengirim/menerima Hello, namun subnet tetap masuk **LSA Type 1** sebagai *stub link*.
- **NBMA:** Wajib mendaftarkan IP peer secara manual di `/routing ospf nbma-neighbor`.
