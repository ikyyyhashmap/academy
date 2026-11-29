# O(1) LRU Cache Engine

Design and implement a Least Recently Used (LRU) cache supporting `O(1)` average time complexity for both `GET` and `PUT` operations.

## Input Format
- Line 1: Two integers `C Q` (`1 <= C <= 10000`, `1 <= Q <= 100000`)
  - `C`: cache capacity
  - `Q`: number of operations
- Next `Q` lines, each one of:
  - `GET <key>` — output the integer value if `<key>` exists (and mark it most recently used), otherwise output `-1`.
  - `PUT <key> <val>` — insert or update `<key>` with `<val>` and mark it most recently used. If inserting exceeds capacity `C`, evict the least recently used key.

## Output Format
For every `GET` operation, print its result on a new line.

## Example
**Input**
```
2 6
PUT 1 10
PUT 2 20
GET 1
PUT 3 30
GET 2
GET 3
```
**Output**
```
10
-1
30
```
