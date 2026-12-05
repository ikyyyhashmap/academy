import sys
from itertools import product


def solve(lines):
    n, k, m = map(int, lines[0].split())
    edges = [tuple(map(int, l.split())) for l in lines[1:1 + m]]
    by_node = [[] for _ in range(n)]
    for u, v, w in edges:
        hi = max(u, v)
        by_node[hi].append((min(u, v), w))
    best_cost = None
    best_assign = None
    assign = [0] * n

    def dfs(i, cost):
        nonlocal best_cost, best_assign
        if best_cost is not None and cost >= best_cost:
            return
        if i == n:
            best_cost = cost
            best_assign = assign[:]
            return
        for c in range(k):
            add = 0
            for j, w in by_node[i]:
                d = abs(c - assign[j])
                if d == 0:
                    add += w
                elif d == 1:
                    add += 2 * w
            assign[i] = c
            dfs(i + 1, cost + add)
        assign[i] = 0

    dfs(0, 0)
    return f'cost {best_cost}\nchannels ' + ' '.join(map(str, best_assign))


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
