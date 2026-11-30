# Consistent Hashing Ring with Virtual Nodes

Implement a consistent hashing ring using 32-bit FNV-1a hashing and virtual nodes.

## Hash Function
Use 32-bit FNV-1a:
- `offset_basis = 2166136261`
- `fnv_prime = 16777619`
- For each byte `b` in UTF-8 string: `h = ((h ^ b) * fnv_prime) & 0xFFFFFFFF`

## Input Format
- Line 1: `V` (number of virtual nodes per physical node).
- Line 2: `Q` (number of operations).
- Next `Q` lines, each one of:
  - `ADD <node_id>`: Add virtual nodes `<node_id>#0`, `<node_id>#1`, ..., `<node_id>#(V-1)`.
  - `REMOVE <node_id>`: Remove all virtual nodes belonging to `<node_id>`.
  - `GET <key>`: Hash `<key>` and find the first virtual node clockwise (`vnode_hash >= key_hash`, wrapping around to the smallest `vnode_hash`). Print its `<node_id>`, or `NONE` if the ring is empty.

If two virtual nodes have the exact same hash, break ties by lexicographically smaller `<node_id>`.

## Output Format
For each `GET` operation, print one line with the target `<node_id>` or `NONE`.
