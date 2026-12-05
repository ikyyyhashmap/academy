# TCP Receiver Window Simulator

A TCP receiver keeps `rcv_nxt` (the next byte it expects), buffers out-of-order segments, and advertises a
window (`rwnd`) so the sender cannot overrun its buffer. Repeats in captures — dup ACKs, dropped segments,
zero-window stalls — are explained by this state machine. Simulating it is the fastest way to understand
flow control and retransmission behaviour.

## Task
Process events in order. State: `rcv_nxt = 0`, an empty buffer set of segments, `rwnd = W` (first input line).
- `data seq len` — a segment with `len >= 1` bytes starting at sequence number `seq` (absolute, 64-bit range).
  * If `seq + len <= rcv_nxt`: old duplicate; count it as `dup`; reply line `ACK rcv_nxt rwnd-out`.
  * Else if `seq >= rcv_nxt + rwnd`: outside the window — count `drop`; reply `ACK rcv_nxt rwnd-out`.
  * Else: accept it; if `seq == rcv_nxt` advance `rcv_nxt` by `len` and then repeatedly absorb any buffered
    segment whose start equals `rcv_nxt` (advance again), else buffer it (count `oOO`). Then reply
    `ACK rcv_nxt rwnd-out`.
  `rwnd-out` = rwnd - (total bytes currently buffered out-of-order), i.e. the window the receiver advertises.
- `win w` — the application drained data; set `rwnd = w`; reply `WINDOW w`.
At end print `delivered rcv_nxt`, `duplicates d`, `drops n`, `out-of-order o` (o counts buffered-accepted segments).

## Input
First line `W E` (1 <= W <= 10^6, 1 <= E <= 10^5). Next E lines as described; `0 <= seq < 2^60`, 1 <= len <= 10^6,
0 <= w <= 10^6. Buffered bytes never exceed W (guaranteed).

## Output
One line per event, then the four summary lines, in the order `delivered`, `duplicates`, `drops`, `out-of-order`.
No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
100 7
data 0 100
data 200 50
data 100 50
data 0 100
win 50
data 300 100
win 1000
data 250 10
```
Output:
```text
ACK 100 100
ACK 100 100
ACK 150 100
ACK 150 100
WINDOW 50
ACK 150 50
WINDOW 1000
delivered 150
duplicates 1
drops 2
out-of-order 0
```

## Notes
Keep buffered segments in a dict keyed by start sequence. `rwnd-out` is rwnd minus the sum of buffered
lengths. A segment can be both ahead of rcv_nxt and overlapping a buffered one; overlapping input is
guaranteed not to occur. O(E) expected with dict lookups.
