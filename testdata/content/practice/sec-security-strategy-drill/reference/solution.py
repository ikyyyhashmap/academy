import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    names, cost, risk, dep = [], [], [], []
    for line in lines[1:1 + n]:
        name, c, r, d = line.split('|')
        names.append(name)
        cost.append(int(c))
        risk.append(int(r))
        dep.append(None if d == '-' else d)
    budget = int(lines[n + 1])
    idx = {nm: i for i, nm in enumerate(names)}
    depmask = [0 if d is None else (1 << idx[d]) for d in dep]
    best = None
    for mask in range(1 << n):
        tc = tr = 0
        ok = True
        for i in range(n):
            if mask >> i & 1:
                if depmask[i] and not (mask & depmask[i]):
                    ok = False
                    break
                tc += cost[i]
                tr += risk[i]
        if not ok or tc > budget:
            continue
        chosen = tuple(sorted(names[i] for i in range(n) if mask >> i & 1))
        key = (-tr, tc, chosen)
        if best is None or key < best:
            best = key
    ntr, tc, chosen = best
    for nm in chosen:
        print(nm)
    print(f'RISK {-ntr}')
    print(f'COST {tc}')


if __name__ == "__main__":
    main()
