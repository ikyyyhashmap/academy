# CIDR Longest Prefix Match

A forwarding table maps CIDR prefixes to next hops. For each destination address, select the route with the **longest matching prefix** (the highest prefix length). If two routes have the same prefix length, choose the lexicographically smallest next hop. If nothing matches, the packet is dropped.

An address matches `network/len` when the first `len` bits are identical:

```text
(address >> (32 - len)) == (network >> (32 - len))
```

The default route `0.0.0.0/0` matches every address.

## Input

```text
R Q
<network>/<prefix_len> <next_hop>
... (R route lines)
<destination_ip>
... (Q query lines)
```

- `1 <= R <= 100000`
- `1 <= Q <= 100000`
- `0 <= prefix_len <= 32`

## Output

For each destination, print the selected next hop, or `DROP` if no route matches.

## Sample

Input:

```text
3 2
0.0.0.0/0 gw-isp
10.20.0.0/16 gw-core
10.20.4.0/24 gw-lab
10.20.4.19
192.0.2.10
```

Output:

```text
gw-lab
gw-isp
```
