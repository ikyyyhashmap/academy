---
slug: nftables-lab-egress-isolation
title: "Best Practices: Isolating Untrusted CTF Containers with nftables"
kind: guide
author: Cluster Ops
published_at: "2026-11-18"
read_minutes: 6
tags: [nftables, podman, security]
summary: How runnerd enforces RFC1918 and Tailscale CGNAT egress blocks inside a dedicated inet table.
---
# Isolating Untrusted Lab Egress with nftables

Never run `nft flush ruleset` on a shared host. Create an isolated `table inet academy_labs`.
