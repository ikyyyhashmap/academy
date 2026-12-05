import sys
import heapq


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    cost = {'MemberOf': 0, 'Kerberoastable': 2, 'WriteSPN': 3, 'AddMember': 4,
            'GenericWrite': 5, 'GenericAll': 7, 'Owns': 1, 'UnconstrainedDelegation': 3}
    adj = {}
    for line in lines[1:1 + m]:
        a, b, typ = line.split()
        adj.setdefault(a, []).append((b, cost[typ]))
        adj.setdefault(b, [])
    start, goal = lines[m + 1].split()
    budget = int(lines[m + 2])
    best = {start: (0, (start,))}
    heap = [(0, (start,), start)]
    while heap:
        c, path, node = heapq.heappop(heap)
        if best.get(node) != (c, path):
            continue
        for nxt, w in adj.get(node, []):
            cand = (c + w, path + (nxt,))
            if cand < best.get(nxt, (float('inf'), ())):
                best[nxt] = cand
                heapq.heappush(heap, (cand[0], cand[1], nxt))
    if goal not in best:
        print('COST unreachable')
        print('PATH -')
        print('HOPS 0')
        print('WITHIN-BUDGET no')
        return
    c, path = best[goal]
    print(f'COST {c}')
    print('PATH ' + ' '.join(path))
    print(f'HOPS {len(path)}')
    print('WITHIN-BUDGET ' + ('yes' if c <= budget else 'no'))


if __name__ == "__main__":
    main()
