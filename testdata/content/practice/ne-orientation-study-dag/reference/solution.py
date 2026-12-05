import sys, heapq


def solve(lines):
    it = iter(lines)
    n, m = map(int, next(it).split())
    phase = {}
    for _ in range(n):
        a, b = next(it).split()
        phase[a] = int(b)
    adj = {k: [] for k in phase}
    radj = {k: [] for k in phase}
    indeg = {k: 0 for k in phase}
    for _ in range(m):
        p, q = next(it).split()
        adj[p].append(q)
        radj[q].append(p)
        indeg[q] += 1
    h = [(phase[k], k) for k in phase if indeg[k] == 0]
    heapq.heapify(h)
    topo = []
    while h:
        _, k = heapq.heappop(h)
        topo.append(k)
        for v in adj[k]:
            indeg[v] -= 1
            if indeg[v] == 0:
                heapq.heappush(h, (phase[v], v))
    # longest path DP; ties -> lexicographically smallest sequence of ids
    best = {}
    for k in topo:
        bl, bs = 1, (k,)
        for p in radj[k]:
            l, s = best[p]
            cand = (l + 1, s + (k,))
            if cand[0] > bl or (cand[0] == bl and cand[1] < bs):
                bl, bs = cand
        best[k] = (bl, bs)
    mx = max(v[0] for v in best.values())
    seq = min(v[1] for v in best.values() if v[0] == mx)
    out = []
    for k in topo:
        if not out or phase[k] != phase[out[-1][0]]:
            out.append([k])
        else:
            out[-1].append(k)
    lines_out = [f'Phase {phase[g[0]]}: ' + ' '.join(g) for g in out]
    lines_out.append(f'Critical path: {len(seq)} ' + ' -> '.join(seq))
    return '\n'.join(lines_out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
