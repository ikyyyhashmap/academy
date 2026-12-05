#!/usr/bin/env python3
import sys
import heapq


def main():
    data = sys.stdin.buffer.read().split()
    it = iter(data)
    n = int(next(it))
    ids, status, refs, reviewed = [], [], [], []
    for _ in range(n):
        rid = next(it).decode(); st = next(it).decode()
        rl = []
        tok = next(it).decode()
        while not (tok == ";" or tok.endswith(";")):
            rl.append(tok)
            tok = next(it).decode()
        if tok != ";":
            rl.append(tok[:-1])  # token was "ref;" with the terminator glued on
        rv = int(next(it))
        ids.append(rid); status.append(st); refs.append(rl); reviewed.append(rv)

    index = {rid: i for i, rid in enumerate(ids)}
    VALID = {"proposed", "accepted", "deprecated", "superseded"}
    bad = [status[i] not in VALID for i in range(n)]

    # valid, non-self references (target must not have failed R1)
    edges = []  # (u, v): u supersedes v
    replaced = [False] * n
    for i in range(n):
        if bad[i]:
            continue
        for r in refs[i]:
            j = index.get(r)
            if j is not None and j != i and not bad[j]:
                edges.append((i, j))
                replaced[j] = True

    findings = []
    for i in range(n):
        if bad[i]:
            findings.append(f"{ids[i]} bad-status")
            continue
        self_ref = False
        for r in refs[i]:
            if r == ids[i]:
                self_ref = True
            elif r not in index:
                findings.append(f"{ids[i]} unknown-ref")
            else:
                j = index[r]
                if not bad[j] and status[j] != "superseded":
                    findings.append(f"{ids[i]} not-superseded")
        if self_ref:
            findings.append(f"{ids[i]} self-supersede")
        if status[i] == "superseded" and not replaced[i]:
            findings.append(f"{ids[i]} missing-backref")
        if status[i] == "accepted" and reviewed[i] == 0:
            findings.append(f"{ids[i]} stale-accepted")

    adj = [[] for _ in range(n)]
    indeg = [0] * n
    for u, v in edges:
        adj[u].append(v)
        indeg[v] += 1

    # Tarjan SCC (iterative): nodes in an SCC of size > 1 lie on a cycle.
    idx = [0] * n; low = [0] * n; onstk = [False] * n
    path = []; counter = 1
    on_cycle = [False] * n
    for s in range(n):
        if bad[s] or idx[s]:
            continue
        stack = [(s, 0)]
        while stack:
            v, pi = stack.pop()
            if pi == 0:
                idx[v] = low[v] = counter; counter += 1
                path.append(v); onstk[v] = True
            recurse = False
            while pi < len(adj[v]):
                w = adj[v][pi]; pi += 1
                if idx[w] == 0:
                    stack.append((v, pi))
                    stack.append((w, 0))
                    recurse = True
                    break
                if onstk[w]:
                    low[v] = min(low[v], idx[w])
            if recurse:
                continue
            if low[v] == idx[v]:
                members = []
                while True:
                    w = path.pop(); onstk[w] = False
                    members.append(w)
                    if w == v:
                        break
                if len(members) > 1:
                    for w in members:
                        on_cycle[w] = True
            if stack:
                u = stack[-1][0]
                low[u] = min(low[u], low[v])

    if any(on_cycle):
        for i in range(n):
            if on_cycle[i]:
                findings.append(f"{ids[i]} cycle")
        findings.append("order=none")
    else:
        heap = [ids[i] for i in range(n) if not bad[i] and indeg[i] == 0]
        heapq.heapify(heap)
        order = []
        while heap:
            rid = heapq.heappop(heap)
            i = index[rid]
            order.append(rid)
            for j in adj[i]:
                indeg[j] -= 1
                if indeg[j] == 0:
                    heapq.heappush(heap, ids[j])
        findings.append("order=" + " ".join(order))
    sys.stdout.write("\n".join(findings) + "\n")


if __name__ == "__main__":
    main()
