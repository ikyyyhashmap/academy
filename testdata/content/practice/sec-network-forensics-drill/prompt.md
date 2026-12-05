# PCAP Flow Reassembly and Beacon Detection

A packet capture from the border is exported as one line per packet. Investigators reassemble the packets into bidirectional flows, count bytes in each direction, and look for beaconing: a flow with many small packets at a near-constant interval is the classic signature of a command-and-control channel calling home.

## Task

Read `N` packets `time|src|dst|bytes` where `time` is a non-negative integer in milliseconds, non-decreasing through the file.

A flow is the unordered pair `{src, dst}`. For each flow track: the number of packets, total bytes, and the gaps between consecutive packet times (in that flow, regardless of direction).

Print one line per flow as `a b packets bytes JITTER` where `a` is the lexicographically smaller endpoint, packets is the packet count, bytes is the total bytes, and `JITTER` is a measure of interval regularity:

- Let the gaps be `g1..g(k-1)` for `k` packets. If `k < 3`, print `JITTER -`.
- Otherwise compute the mean `mu` and the mean absolute deviation `d = sum(|gi - mu|) / (k - 1)`. Print `JITTER` as `d * 1000 // mu` (integer floor), i.e. the deviation as an integer per-mille of the mean. If `mu` is 0 print `JITTER -`.

Flows are sorted by `a`, then `b`. After the flow lines print `BEACON a b` for every flow with `k >= 3`, every packet `<= 200` bytes, and `JITTER` value `<= 50` (i.e. deviation at most 5% of the mean), sorted the same way. If there is none print `BEACON none`.

## Input

Line 1: `N`.
Next `N` lines: one packet each.

```text
5
0|10.0.0.5|1.2.3.4|120
1000|1.2.3.4|10.0.0.5|60
2000|10.0.0.5|1.2.3.4|120
3000|10.0.0.5|1.2.3.4|120
10|10.0.0.5|10.0.0.9|1500
```

Constraints: `1 <= N <= 2 * 10^5`, `0 <= time <= 10^9`, `1 <= bytes <= 65535`.

## Output

One line per flow, then the `BEACON` lines as described. Single spaces.

## Notes

- Group by a canonical key `(min(src,dst), max(src,dst))`; one pass over the input is enough. O(N log N) is expected.

## Sample
Input:
```text
5
0|10.0.0.5|1.2.3.4|120
1000|1.2.3.4|10.0.0.5|60
2000|10.0.0.5|1.2.3.4|120
3000|10.0.0.5|1.2.3.4|120
10|10.0.0.5|10.0.0.9|1500
```

Output:
```text
1.2.3.4 10.0.0.5 4 420 JITTER 0
10.0.0.5 10.0.0.9 1 1500 JITTER -
BEACON 1.2.3.4 10.0.0.5
```
