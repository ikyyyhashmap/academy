# Distributed Raft Consensus, Leader Election & Split-Brain

## Overview
Consensus protocols like **Raft** allow a cluster of nodes to agree on a replicated log even when nodes crash or networks partition. Understanding **terms**, **randomized election timeouts**, **quorum** ($\lfloor N/2 \rfloor + 1$), and **log matching** is critical for operatingetcd, Consul, CockroachDB, and Nomad. In this lab, you will inspect a 5-node Raft cluster experiencing election storms and stale reads, diagnose the partition/timeout misconfiguration, and recover the committed state.

## Learning Objectives
- Explain Raft roles (**Leader**, **Follower**, **Candidate**) and monotonic **term** numbers.
- Calculate **quorum** requirements for $N$-node clusters and explain why even-numbered clusters (e.g., 4 nodes) do not improve fault tolerance over $N-1$.
- Diagnose **split-vote** election storms caused by identical or overly tight election timeouts.
- Verify **log commitment** (`commitIndex` vs. `lastApplied`) and prevent stale reads.

## Lab Scenario
A 5-node Raft key-value cluster (`node1`–`node5`) is stuck in a continuous leader election loop, causing all writes to fail with `ErrNoLeader`. Your task is to:
1. Query each node's `/raft/status` endpoint to inspect `term`, `state`, `votedFor`, and `commitIndex`.
2. Identify the misconfigured election timeout / network partition preventing a majority quorum from stabilizing.
3. Restore quorum, commit the pending log entry, and retrieve the flag from the replicated state machine.

## Key Commands & Concepts

### 1. Inspecting Cluster Quorum & Terms
```bash
# Check status across all 5 Raft nodes
for port in 8001 8002 8003 8004 8005; do
  echo "=== Node :$port ==="
  curl -s http://127.0.0.1:$port/raft/status | jq '{node, state, term, leader, commitIndex}'
done
```
In a 5-node cluster, **quorum = 3**. If a partition isolates 2 nodes from 3 nodes, only the 3-node side can elect a leader and commit entries.

### 2. Election Timeouts & Heartbeats
- **Heartbeat interval** ($T_{hb}$): Typically 50–100 ms.
- **Election timeout** ($T_{el}$): Must be randomized (e.g., 150–300 ms) and satisfy $T_{hb} \ll T_{el} \ll \text{MTBF}$.
- If all nodes share a fixed `election_timeout` or `T_el <= T_hb`, candidates repeatedly time out and split votes without ever reaching quorum.

### 3. Log Replication & Safety
A leader only commits a log entry from its **current term** once it is replicated on a majority of nodes. A candidate cannot win an election unless its log is at least as up-to-date as a majority of voters (`lastLogTerm`, then `lastLogIndex`).

## Verification Checklist
- [ ] Identified the root cause of the election storm across `node1`–`node5`.
- [ ] Verified a stable leader with `commitIndex` advancing on a majority quorum.
- [ ] Read the committed flag from the cluster state machine.
