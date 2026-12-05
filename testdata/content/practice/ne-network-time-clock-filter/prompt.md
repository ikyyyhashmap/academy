# NTPv4 Clock Filter & Source Selection

A host polling an NTP server receives up to eight samples (offset, delay, dispersion). The clock filter
algorithm keeps the samples with the lowest synchronisation distance and discards outliers; the selection
algorithm then picks the source with the best (lowest) root distance / stratum so the clock converges on a
true-time source instead of a misbehaving one. Reimplementing this in a few dozen lines is a standard way
to learn why `ntpq -p` shows what it shows.

## Task
Given S sources, each with a stratum and up to 8 samples `offset delay disp` (all in milliseconds), do:
1. For each source compute `sync distance` = (delay/2) + disp + (offset < 0 ? -offset : 0) for every sample
   and keep the 8 samples with the lowest sync distance (all of them here — inputs give <= 8).
2. Source `precision` (root distance) = delay/2 + disp of the sample with the lowest sync distance.
3. Selection: among sources with stratum 1..15 (stratum 0 = unspecified, 16 = unsynchronised — both are
   DISCARDED), pick the one with the lowest (root distance, stratum, index). If all sources are discarded
   print `no-source`.
4. Print the chosen source's index, stratum, offset and delay of its lowest-sync-distance sample, and the
   number of surviving sources.

## Input
First line `S` (1 <= S <= 50). For each source: a line `stratum n` then n lines `offset delay disp`.
0 <= stratum <= 16, 1 <= n <= 8, values are integers with |offset| <= 10^6, 0 <= delay, disp <= 10^6.

## Output
`chosen <index> <stratum>`, `offset <o>`, `delay <d>`, `rootdist <r>`, `survivors <k>` — o, d, r are
integers or values ending in `.5` (they are halves of ms). Print halves exactly (e.g. `0.5`, `3.0` as `3`).
No trailing spaces; single newline at end of each line. If no source survives, print only `no-source`.

## Sample
Input:
```text
3
1 2
10 20 5
12 30 8
2 2
8 10 2
9 40 20
16 1
1 1 1
```
Output:
```text
chosen 1 2
offset 8
delay 10
rootdist 7
survivors 2
```

## Notes
Work in half-milliseconds (integers) to avoid floats; print x/2 as an integer when x is even, else `k.5`.
Sync distance uses |offset| (not signed). Sorting with a tuple key (rootdist, stratum, index) handles the
tie-break. O(S * n log n).
