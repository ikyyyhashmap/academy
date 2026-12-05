# Back-of-Envelope Capacity Plan for a URL Shortener

The first ten minutes of a system design interview are usually arithmetic: how many writes per second, how much storage per month, how big the cache can be, and how many shards the write path needs. Doing this cleanly and stating the rounding rules is what separates a defensible estimate from a guess.

## Task

Given a product's usage assumptions, compute a capacity plan. All arithmetic is integer; use **ceil division** wherever a division is not exact.

Inputs (one line of integers):

| Field | Meaning |
|---|---|
| `MAU` | monthly active users |
| `U` | new URLs created per user per month |
| `R` | read-to-write ratio (reads per write) |
| `B` | bytes per stored record |
| `C` | cache budget in **MB** (1 MB = 1,000,000 bytes) |
| `S` | number of candidate shard counts that follow |
| `s1..sS` | candidate shard counts (not necessarily sorted) |

Rules (a month is 30 days):

1. `WritesPerMonth = MAU * U`
2. `ReadsPerMonth = WritesPerMonth * R`
3. `WriteQPS = ceil(WritesPerMonth / (30*24*3600))`, `ReadQPS` likewise from `ReadsPerMonth`
4. Peak = 2x average: `PeakWriteQPS = 2*WriteQPS`, `PeakReadQPS = 2*ReadQPS`
5. `StoragePerMonth = WritesPerMonth * B`, formatted as a size (below)
6. `CacheKeys = floor(C * 1,000,000 / B)` — how many records fit in the cache budget
7. `Shards` = the smallest candidate `s` such that `ceil(PeakWriteQPS / s) <= 1000`. If none qualifies, print `-1`.

Size formatting: repeatedly divide by 1000 (integer division) while the value is `>= 1000` and the unit is below PB. Units: `B`, `KB`, `MB`, `GB`, `TB`, `PB`, appended with no space (e.g. `500GB`).

## Input

One line of space-separated integers:

```text
MAU U R B C S s1 ... sS
```

Constraints: `1 <= MAU <= 10^9`, `1 <= U <= 1000`, `0 <= R <= 1000`, `1 <= B <= 10^6`, `1 <= C <= 10^9`, `1 <= S <= 50`, `1 <= s_i <= 10^6`. All intermediate values fit in a 64-bit integer.

## Output

Exactly 9 lines, in this order:

```text
WritesPerMonth <int>
ReadsPerMonth <int>
WriteQPS <int>
ReadQPS <int>
PeakWriteQPS <int>
PeakReadQPS <int>
StoragePerMonth <size>
CacheKeys <int>
Shards <int>
```

## Sample

Input:
```text
100000000 10 100 500 1000 3 4 8 16
```

Output:
```text
WritesPerMonth 1000000000
ReadsPerMonth 100000000000
WriteQPS 386
ReadQPS 38581
PeakWriteQPS 772
PeakReadQPS 77162
StoragePerMonth 500GB
CacheKeys 2000000
Shards 4
```

## Notes

- Use 64-bit integers (Python has them natively; in C++ use `long long`, in Go `int64`).
- Sort the candidates before scanning so "smallest that qualifies" is a single pass.
- In the interview, the point of `CacheKeys` is to compare it with the number of *hot* keys (typically the top 1–10% of URLs); if the hot set fits, a cache-aside design is reasonable.
- O(S log S) time.
