# Idempotent Retry Ledger Under Duplicated Deliveries

A queue-based payment worker receives at-least-once deliveries: the same request can arrive twice when a client times out and retries, or when a partition heals and unacknowledged messages are redelivered. The worker keeps an idempotency store keyed by a client-supplied key so a retry does not double-charge. The store is bounded, so old keys are evicted — and a retry that arrives after eviction is applied twice. This drill simulates that ledger exactly so you can see both the guarantee and its limit.

## Task

Process `N` requests in arrival order against an idempotency store with LRU capacity `M` (at most `M` keys remembered at any time; a hit refreshes recency).

1. If the request's key is **in the store**: it is a duplicate — suppress it (do not apply) and mark the key as most recently used.
2. Otherwise: insert the key (evicting the least recently used key if the store is full) and **apply** the operation in arrival order.
3. Operations: `credit X` adds `X` to the balance. `debit X` subtracts `X` if the balance is at least `X`; otherwise the debit is **rejected** (balance unchanged). Every applied operation keeps its arrival order — a suppressed duplicate never changes the order.

Report counts and the final state.

## Input

Line 1: `N M`. Then `N` lines:

```text
N M
<key> <op> <amount>
```

Constraints: `1 <= N <= 2*10^5`, `1 <= M <= 10^5`, `1 <= amount <= 10^6`, keys are tokens up to 32 chars `[a-z0-9]`, `op` is `credit` or `debit`.

## Output

Exactly 5 lines:

```text
APPLIED <count of applied operations>
SUPPRESSED <count of suppressed duplicates>
REJECTED <count of debits rejected for insufficient balance>
BALANCE <final balance>
KEYS <number of keys in the store at the end>
```

## Sample

Input:
```text
7 3
k1 credit 100
k2 debit 40
k1 credit 100
k3 debit 40
k4 credit 5
k2 debit 40
k5 debit 100
```

Output:
```text
APPLIED 6
SUPPRESSED 1
REJECTED 2
BALANCE 25
KEYS 3
```

## Notes

- The store is an LRU: use an ordered dictionary (Python `OrderedDict` with `move_to_end`) or a doubly-linked list plus hash map. A plain `set` passes the sample but fails on eviction.
- In the sample, the second `k2 debit 40` is **not** suppressed: after k3, k4, k5 the capacity-3 store evicted k2. That re-application is the real-world failure mode — bound your key retention to the maximum retry window of any client.
- Balance and rejected counters are computed only over **applied** operations, in their original order.
- O(N) expected; an O(N*M) scan for LRU eviction will TLE.
