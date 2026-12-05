# Encapsulation Walk: TCP Segmentation & Wire Overhead

Walking an HTTP request down the stack, the application payload is split into TCP segments that each fit the
path MTU, then wrapped in an IP header, an Ethernet header and a frame check sequence. Capacity planning and
latency estimates need the exact number of segments and the bytes actually put on the wire.

## Task
Given an application `payload` of P bytes sent over TCP/IPv4 or IPv6 on Ethernet, compute:
1. `mss` = MTU - IP header length - TCP header length. IP header length is `ihl * 4` for IPv4 and 40 for IPv6
   (ignore extension headers). TCP header length is 20 + `tcp_options` (0..40, a multiple of 4).
2. `segments` = number of TCP segments needed (ceil(P / mss)). If mss <= 0 print `error mtu-too-small` as the
   only line and stop.
3. `last-bytes` = payload bytes in the final segment (P - (segments-1)*mss; equals mss when P is a multiple of mss).
4. `wire-bytes` = total bytes of all frames on the wire, each frame being 14 (Ethernet header) + IP header +
   TCP header + segment payload + 4 (FCS). Ignore padding of short frames.
5. `overhead` = wire-bytes - P.

## Input
One line: `payload ip_version ihl tcp_options mtu`. 1 <= payload <= 10^9; ip_version is 4 or 6; for IPv4 ihl is
5..15 (ignored for IPv6 — read it anyway, it will be 0); 0 <= tcp_options <= 40; 576 <= mtu <= 9000. It is
guaranteed that the TCP header plus IP header fit in the MTU or MSS is <= 0 exactly when the headers exceed the MTU.

## Output
Lines in this order: `segments`, `mss`, `last-bytes`, `wire-bytes`, `overhead`, each as `key value`, integers
only. No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
500000 4 5 12 1500
```
Output:
```text
segments 346
mss 1448
last-bytes 440
wire-bytes 524220
overhead 24220
```

## Notes
Integer arithmetic only; ceil-divide without floats: `(P + mss - 1) // mss`. Do the whole computation in
integers — 10^9 bytes times per-segment overhead fits easily in 64 bits. O(1).
