---
slug: raft-consensus-failure-modes
title: "Raft Consensus Failure Modes: Split Votes, Stale Leaders & Network Partitions"
kind: article
author: Academy Distributed Systems Team
published_at: 2026-11-30
read_minutes: 8
tags: [distributed-systems, raft, consensus, article]
linked_unit_slug: distributed-raft-consensus
summary: Deep dive into how Raft handles leader elections, log divergence, and asymmetric network partitions without sacrificing linearizability.
---

# Raft Consensus Failure Modes: Split Votes, Stale Leaders & Network Partitions

Raft decomposes consensus into leader election, log replication, and safety invariants. Understanding how these interact under failure is essential for operating etcd, Consul, or Nomad clusters.

## Split Votes & Randomized Election Timeouts

When two followers time out simultaneously and become candidates, neither may secure a majority. Raft resolves this by randomizing election timeouts (typically `150ms–300ms`) so one candidate retries and wins before others.

## Stale Leaders & ReadIndex

A partitioned leader cannot commit new log entries because it lacks a quorum, but it might still serve stale reads if it does not verify leadership. Production Raft implementations use `ReadIndex` or leader leases to guarantee linearizable reads.
