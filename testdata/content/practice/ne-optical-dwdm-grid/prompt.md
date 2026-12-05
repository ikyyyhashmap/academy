# DWDM Flexi-Grid Channel Allocator

A DWDM system carries many wavelengths on one fiber pair; each channel occupies a slice of spectrum. With a
fixed 50 GHz grid, a 100G channel wastes capacity; a flexi-grid (ITU-T G.694.1) allocates slots of 12.5 GHz
with a guard band between clients. Planning a new wavelength means finding the lowest free slot range that
fits the requested width without colliding with existing lightpaths.

## Task
1. The C-band spectrum is modelled as S slots of 12.5 GHz, numbered 0..S-1. Each existing lightpath occupies
   the half-open slot range `[start, end)` (end exclusive).
2. A new lightpath requests `n` slots plus `g` guard slots on each side (total `n + 2g`). Guard slots may
   overlap the guard slots of neighbours but never the payload of another lightpath.
3. Find the lowest start s such that `[s, s + n + 2g)` is inside the spectrum and contains no slot used by
   an existing lightpath's payload. Print `start s` and `end s + n + 2g`.
4. If no such s exists print `blocked` as the only line.

## Input
First line `S n g m` (1 <= S <= 4000, 1 <= n, 0 <= g <= 4, 0 <= m <= 500). Then m lines `start end`
(0 <= start < end <= S). Existing ranges do not overlap each other.

## Output
`start <s>` and `end <e>` on separate lines, or the single line `blocked`. No trailing spaces.

## Sample
Input:
```text
32 4 1 2
0 4
8 3
```
Output:
```text
start 4
end 10
```

## Notes
Mark used slots in a boolean array of length S, then slide a window of length n+2g and look for the first
position with zero used slots — O(S * window) is fine for S = 4000, or use prefix sums for O(S). The
guard slots are part of the window, so "contains no used slot" already enforces the payload rule.
