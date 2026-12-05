# Queue Consumer Retry and DLQ Simulator

An asynchronous worker consumes a queue with **at-least-once** delivery. Each message carries an attempt count; when the consumer fails, the queue applies the **retry policy** before the message reaches the dead-letter queue (DLQ): a maximum number of receives, an optional backoff, and in some providers a "receive count" that increments even on successes when the message was not deleted. Operators size the DLQ alarm from the fraction of messages that exhaust retries, and must understand which failure patterns are **transient** (fixable by retry) versus **permanent** (poison messages that should go to the DLQ immediately instead of burning retries).

## Task

Simulate `W` workers pulling messages from a FIFO queue for `T` time steps, each worker processing one message at a time.

- Message `i` has a service time `s_i` (steps) and a failure pattern: a list of attempt numbers on which it fails. An attempt that is not in the failure list succeeds.
- **Worker loop:** take the head of the queue; run the attempt for `s_i` steps; on success delete the message; on failure increment its attempt counter and re-enqueue it at the **tail** (if `attempts >= maxReceives` send it to the DLQ instead, no re-enqueue).
- If a worker picks up a message and the queue is empty, it idles for one step.
- Messages are processed in FIFO order; a failed message goes to the back, so it is retried only after every other queued message has had a turn.
- Attempts are non-preemptive. A step is processed in this order: (a) every busy worker advances its attempt by one step and a finishing attempt is resolved (delete, re-enqueue, or DLQ); (b) every idle worker takes the head of the queue (if any) and will advance it starting in the **next** step. A worker is **busy** in a step if it advanced an attempt in phase (a).

## Input

Line 1: `N W T maxReceives` (`1 <= N <= 200`, `1 <= W <= 20`, `1 <= T <= 2000`, `1 <= maxReceives <= 10`).

Next `N` lines: `s k f_1 ... f_k` — service time, number of failing attempts, then the attempt numbers (`1-based`) that fail (`1 <= s <= 50`, `0 <= k <= 10`, attempts strictly increasing, all `>= 1`).

## Output

Line 1: `DONE <count> DLQ <count> LEFT <count>` — how many messages finished successfully, went to the DLQ, and were still unfinished at step `T`.

Line 2: `STEPS <total busy steps>` — the sum over workers of steps spent processing attempts (not idle).

## Sample
Input:
```text
3 1 10 3
2 1 1
1 0
3 2 1 2
```

Output:
```text
DONE 2 DLQ 0 LEFT 1
STEPS 9
```

## Notes

- Decrement the in-flight attempt first, then hand freed workers new work, in the same step; this keeps the busy-step accounting consistent with the sample.
- A message's attempt counter is incremented when its attempt **completes**; compare against `maxReceives` at that moment to decide DLQ vs re-enqueue.
- O(T x W); the queue is a deque because failed messages go to the tail.
