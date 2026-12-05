# Active Directory Attack Path Scoring from ACL and Trust Edges

BloodHound-style collection produces graph edges between Active Directory objects: `GenericAll`, `WriteSPN`, `AddMember`, `Kerberoastable`, `HasServiceAccount` and so on. Each edge type has a cost reflecting the effort and noise of abusing it. An attacker who compromises one user looks for the cheapest path to Domain Admins; defenders cut the cheapest paths first.

## Task

Read `N` objects and `M` edges `from to type`. Edge costs:

| type | cost |
|---|---|
| MemberOf | 0 |
| Kerberoastable | 2 |
| WriteSPN | 3 |
| AddMember | 4 |
| GenericWrite | 5 |
| GenericAll | 7 |
| Owns | 1 |
| UnconstrainedDelegation | 3 |

Line `M+2`: `start` and `goal` object names. Line `M+3`: `B`, the budget (maximum total cost of a path).

1. Print the minimum total cost from `start` to `goal` as `COST c`, or `COST unreachable`.
2. Print the path achieving it, with ties broken by the lexicographically smallest sequence of object names, as `PATH a b c`.
3. Print `HOPS h`, the number of objects on the path.
4. Print `WITHIN-BUDGET yes` if `c <= B`, else `WITHIN-BUDGET no` (print `no` if unreachable).

## Input

As described. Object names are single words.

```text
6 6
alice svc-web Kerberoastable
alice bob GenericWrite
bob admins AddMember
admins da MemberOf
svc-web admins GenericAll
da admins MemberOf
alice da
4
```

Constraints: `1 <= N <= 300`, `0 <= M <= 5000`, `0 <= B <= 10^6`.

## Output

Four lines as described.

## Notes

- Run Dijkstra on costs; store for each node the best `(cost, path-tuple)` and relax when `(cost, path)` is smaller lexicographically. Since every path is at most `N` long, comparing tuples is fine. O(M * N) worst case is acceptable at these sizes.

## Sample
Input:
```text
6 6
alice svc-web Kerberoastable
alice bob GenericWrite
bob admins AddMember
admins da MemberOf
svc-web admins GenericAll
da admins MemberOf
alice da
4
```

Output:
```text
COST 9
PATH alice bob admins da
HOPS 4
WITHIN-BUDGET no
```
