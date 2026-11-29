# MPLS Label Stack Trace

An MPLS packet is forwarded by looking up the incoming label at each Label Switch Router (LSR). A `swap` operation replaces the label and forwards to the next LSR; a `pop` operation removes the label and delivers the payload (penultimate hop popping, or PHP).

Simulate a labeled packet walking the path and print every forwarding decision.

## Input

```text
N
<lsr> <in_label> <op> <out_label> <next_hop>
... (N forwarding entries)
<start_lsr> <start_label>
```

- `1 <= N <= 100000`
- `op` is `swap` or `pop`
- For `swap`, `out_label` is the new label and `next_hop` is the next LSR.
- For `pop`, `out_label` is `-` and `next_hop` is the delivery next hop (for example a CE router).
- Each `(lsr, in_label)` pair is unique.

## Trace rules

At the current LSR, find the entry matching the current label.

- **swap**: print `<lsr> swap <in>-><out> next <next_hop>`, then continue at `next_hop` with `out_label`.
- **pop**: print `<lsr> pop <in> deliver <next_hop>`, then stop.
- **missing entry**: print `<lsr> no-route <label>`, then stop.
- **loop**: if the same `(lsr, label)` pair repeats, print `<lsr> loop <label>`, then stop.

## Sample

Input:

```text
4
PE1 100 swap 200 P1
P1 200 swap 300 P2
P2 300 pop - CE1
PE2 400 pop - CE2
PE1 100
```

Output:

```text
PE1 swap 100->200 next P1
P1 swap 200->300 next P2
P2 pop 300 deliver CE1
```
