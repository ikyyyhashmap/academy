import sys

def main():
    d = sys.stdin.read().split('\n')
    r, maxlag, e = map(int, d[0].split())
    lag = list(map(int, d[1].split()))
    alive = [True] * r
    gap = 0
    down = False
    out = []
    i = 2
    for _ in range(e):
        parts = d[i].split(); i += 1
        ev = parts[0]
        if ev == 'lag':
            lag[int(parts[1]) - 1] = int(parts[2])
        elif ev == 'failover':
            best = None
            for k in range(r):
                if alive[k] and lag[k] <= maxlag:
                    key = (lag[k], k)
                    if best is None or key < best:
                        best = key
            if best is None:
                down = True
                cands = [lag[k] for k in range(r) if alive[k]]
                gap = max(cands) if cands else 0
                out.append('DOWN RPO %d' % gap)
            else:
                k = best[1]
                gap = lag[k]
                alive[k] = False
                lag[k] = 0
                out.append('PROMOTED %d RPO %d' % (k + 1, gap))
        elif ev == 'restore':
            gap = 0
            down = False
        else:
            out.append('REPORT %d' % gap)
    ids = [str(k + 1) for k in range(r) if alive[k] and lag[k] > maxlag]
    out.append('LAGGING ' + (' '.join(ids) if ids else '-'))
    print('\n'.join(out))

if __name__ == '__main__':
    main()
