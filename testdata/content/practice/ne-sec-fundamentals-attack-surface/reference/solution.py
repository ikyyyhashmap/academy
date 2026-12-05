import sys


def solve(lines):
    it = iter(lines)
    z = int(next(it))
    trust = {}
    for _ in range(z):
        a, b = next(it).split()
        trust[a] = int(b)
    a_n = int(next(it))
    assets = {}
    order = []
    for _ in range(a_n):
        p = next(it).split()
        name, zone, k = p[0], p[1], int(p[2])
        assets[name] = {'zone': zone, 'exp': set(p[3:3 + k]), 'risk': 0, 'hits': 0}
        order.append(name)
    f_n = int(next(it))
    flows = set()
    for _ in range(f_n):
        p = next(it).split()
        src, dst, n = p[0], p[1], int(p[2])
        flows.add((src, dst, tuple(sorted(set(p[3:3 + n])))))
    for src, dst, allowed in flows:
        if src == dst:
            continue
        w = 2 if trust[src] < trust[dst] else 1
        for name in order:
            a = assets[name]
            if a['zone'] != dst:
                continue
            hit = len(a['exp'] & set(allowed))
            a['risk'] += w * hit
            a['hits'] += hit
    ranked = sorted(((assets[n]['risk'], n, assets[n]['hits']) for n in order if assets[n]['risk'] > 0),
                    key=lambda t: (-t[0], t[1]))
    return '\n'.join(f'{n} {r} {h}' for r, n, h in ranked)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
