import sys, heapq


def solve(lines):
    e, target = lines[0].split()
    e = int(e)
    pre = {}
    info = {}
    for i in range(1, e + 1):
        p = lines[i].split()
        xid, cost, valid, hours, k = p[0], int(p[1]), int(p[2]), int(p[3]), int(p[4])
        pre[xid] = p[5:5 + k]
        info[xid] = (cost, valid, hours)
    # closure
    S = set()
    stack = [target]
    while stack:
        x = stack.pop()
        if x in S:
            continue
        S.add(x)
        stack.extend(pre[x])
    indeg = {x: 0 for x in S}
    succ = {x: [] for x in S}
    for x in S:
        for p in pre[x]:
            indeg[x] += 1
            succ[p].append(x)
    h = [x for x in S if indeg[x] == 0]
    heapq.heapify(h)
    order = []
    while h:
        x = heapq.heappop(h)
        order.append(x)
        for y in succ[x]:
            indeg[y] -= 1
            if indeg[y] == 0:
                heapq.heappush(h, y)
    total_cost = sum(info[x][0] for x in order)
    total_hours = sum(info[x][2] for x in order)
    # expiry simulation
    taken = {}
    t = 0
    for x in order:
        dur = -(-info[x][2] // 40)
        taken[x] = t
        t += dur
    stale = [x for x in order if (t - taken[x]) >= info[x][1]]
    out = [f'{x} {info[x][0]} {info[x][2]}' for x in order]
    out.append(f'total-cost {total_cost}')
    out.append(f'total-hours {total_hours}')
    out.append('stale ' + (' '.join(stale) if stale else 'none'))
    return '\n'.join(out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
