
import sys, heapq


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    mods = {}
    for l in lines[1:1 + n]:
        name, ins, outs = [p.strip() for p in l.split('|')]
        inputs = [x.strip() for x in ins.split(',') if x.strip() and x.strip() != '-']
        outputs = set(x.strip() for x in outs.split(',') if x.strip() and x.strip() != '-')
        mods[name] = (inputs, outputs)
    graph = {m: set() for m in mods}
    indeg = {m: 0 for m in mods}
    unresolved = []
    for m, (inputs, outputs) in mods.items():
        for i in inputs:
            if '.' not in i:
                continue
            src, out = i.split('.', 1)
            if src not in mods or out not in mods[src][1]:
                unresolved.append(f'{m}.{i}')
            elif m not in graph[src]:
                graph[src].add(m)
                indeg[m] += 1
    heap = [m for m in mods if indeg[m] == 0]
    heapq.heapify(heap)
    order = []
    while heap:
        m = heapq.heappop(heap)
        order.append(m)
        for d in sorted(graph[m]):
            indeg[d] -= 1
            if indeg[d] == 0:
                heapq.heappush(heap, d)
    res = []
    if len(order) < len(mods):
        cyc = sorted(m for m in mods if m not in set(order))
        res.append('CYCLE ' + ' '.join(cyc))
    else:
        res.append('ORDER ' + ' '.join(order))
    res += ['UNRESOLVED ' + u for u in sorted(unresolved)]
    res.append(f'modules={len(mods)} outputs={sum(len(o) for _, o in mods.values())}')
    print('\n'.join(res))


if __name__ == "__main__":
    main()
