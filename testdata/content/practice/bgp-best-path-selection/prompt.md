# BGP Best-Path Selection

A BGP speaker may receive the same prefix from many neighbors. It installs exactly one path, chosen by the decision process. Implement the core of that process.

For each candidate path, apply these comparisons in order and stop at the first difference:

1. Highest `weight`
2. Highest `local_pref`
3. Shortest `as_path_len`
4. Lowest origin preference: `igp` < `egp` < `incomplete`
5. Lowest `med`
6. Prefer eBGP (`ebgp = 1`) over iBGP (`ebgp = 0`)
7. Lowest `router_id` (compare as an IPv4 address)
8. Lowest `neighbor_ip` (compare as an IPv4 address)
9. Lowest input index

## Input

```text
P
<weight> <local_pref> <as_path_len> <origin> <med> <ebgp> <router_id> <neighbor_ip>
... (P path lines)
```

- `1 <= P <= 100000`
- `origin` is `igp`, `egp`, or `incomplete`
- `ebgp` is `1` or `0`
- `router_id` and `neighbor_ip` are dotted-quad IPv4 addresses

## Output

Print the zero-based index of the winning path.

## Sample

Input:

```text
4
0 100 3 igp 0 1 10.0.0.2 192.0.2.2
0 200 5 igp 0 0 10.0.0.1 192.0.2.1
0 200 4 igp 100 1 10.0.0.3 192.0.2.3
0 200 4 igp 50 1 10.0.0.4 192.0.2.4
```

Output:

```text
3
```

Paths 1, 2, and 3 tie on local preference. Paths 2 and 3 win on AS-path length, then path 3 wins on MED.
