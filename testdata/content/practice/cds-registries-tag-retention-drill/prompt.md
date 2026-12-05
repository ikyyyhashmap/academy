# OCI Registry Tag Retention Planner

A platform team runs a private OCI registry that stores every `ci-` build of every service. Storage grows without bound until a retention policy is applied. The policy must never break rollback, so any digest that an **immutable** tag points at is always kept; among the remaining images of each repository only the `K` most recently pushed ones are retained.

## Task

Given the push log of a registry in chronological order and a retention setting `K`, decide which manifests are deleted.

A digest is **kept** when at least one of the following holds:

1. It is referenced by an immutable tag (the line has flag `1`).
2. It is among the `K` most recently pushed manifests of its repository.

Everything else is **deleted**. A digest pushed twice keeps the position of its latest push; an immutable reference keeps it alive even if the digest is old.

## Input

Line 1: `N K` — number of push-log lines and the retention depth (`1 <= N <= 10^5`, `1 <= K <= N`).

Each following line: `repo digest tag immutable` — one push. `repo`, `digest`, `tag` contain no whitespace, `immutable` is `0` or `1`.

The same `repo digest` pair may appear more than once (re-push, or a second tag on the same manifest). The same `repo digest` pair never lists two different tags that are both immutable.

## Output

One line per deleted manifest, `DELETE <digest>` sorted lexicographically by digest, then a final line `KEPT <count>` where `<count>` is the number of distinct `(repo, digest)` manifests that survive. `<count>` includes immutable manifests.

## Sample
Input:
```text
8 2
web sha256:aaa v1 0
web sha256:bbb v2 0
api sha256:ccc v1 0
web sha256:aaa v1 0
web sha256:ddd v3 1
api sha256:eee v2 0
api sha256:fff v3 0
web sha256:bbb latest 0
```

Output:
```text
DELETE sha256:ccc
KEPT 5
```

## Notes

- Reduce the log to one record per `(repo, digest)` first: keep the latest push index and whether any of its references is immutable.
- Within a repository, sort the non-immutable manifests by latest push index; the newest `K` survive.
- O(N log N) is expected; a per-repository linear rescan for every push will be too slow on the largest inputs.
