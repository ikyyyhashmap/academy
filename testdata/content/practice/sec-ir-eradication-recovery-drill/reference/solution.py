import sys
from itertools import combinations


def topo_order(nodes, edges):
    remaining = set(edges)
    left = sorted(nodes)
    order = []
    while left:
        pick = None
        for v in left:
            if not any(b == v for a, b in remaining):
                pick = v
                break
        if pick is None:
            return None
        order.append(pick)
        left.remove(pick)
        remaining = {(a, b) for a, b in remaining if a != pick}
    return order


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    nodes = [f'm{i}' for i in range(n)]
    edges = []
    for line in lines[1:1 + m]:
        a, b = line.split()
        edges.append((a, b))
    edges.sort()
    best = None
    for k in range(m + 1):
        for cut in combinations(edges, k):
            cutset = set(cut)
            kept = [e for e in edges if e not in cutset]
            order = topo_order(nodes, kept)
            if order is not None:
                best = (k, order)
                break
        if best:
            break
    k, order = best
    if k:
        print(f'CUT {k}')
    print(' '.join(order))


if __name__ == "__main__":
    main()
