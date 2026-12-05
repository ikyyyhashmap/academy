import sys

def main():
    d = sys.stdin.read().split('\n')
    n, p, eg, pm = map(int, d[0].split())
    native = []; run = []; prop = []
    for i in range(n):
        a, b, c = map(int, d[1 + i].split())
        native.append(a); run.append(b); prop.append(c)
    e = int(d[n + 1])
    edges = []
    for i in range(e):
        u, v, gb = map(int, d[n + 2 + i].split())
        edges.append((u, v, gb))
    def cost(placed):
        total = 0
        for i in range(n):
            if placed[i] != native[i] and prop[i]:
                total += run[i] * pm
            else:
                total += run[i]
        for u, v, gb in edges:
            if placed[u] != placed[v]:
                total += eg * gb
        return total
    # DFS over components in id order with a lower bound = run cost so far + an
    # optimistic 0 for egress on unresolved edges. Edges are charged the moment
    # their second endpoint is placed, so partial costs are exact for resolved edges.
    adj = [[] for _ in range(n)]
    for u, v, gb in edges:
        adj[u].append((v, gb)); adj[v].append((u, gb))
    best = [None]
    placed = [0] * n
    def run_cost(i, prov):
        return run[i] * pm if (prov != native[i] and prop[i]) else run[i]
    def dfs(i, acc, moved):
        if best[0] is not None and acc > best[0][0]:
            return
        if i == n:
            key = (acc, moved, tuple(placed))
            if best[0] is None or key < best[0]:
                best[0] = key
            return
        for prov in range(p):
            placed[i] = prov
            add = run_cost(i, prov)
            for j, gb in adj[i]:
                if j < i and placed[j] != prov:
                    add += eg * gb
            dfs(i + 1, acc + add, moved + (prov != native[i]))
        placed[i] = 0
    dfs(0, 0, 0)
    portable = cost(native)
    print('OPTIMAL %d' % best[0][0])
    print('PORTABLE %d' % portable)
    moved_ids = sorted(i for i in range(n) if best[0][2][i] != native[i])
    print('MOVED %s' % (' '.join(map(str, moved_ids)) if moved_ids else '-'))

if __name__ == '__main__':
    main()
