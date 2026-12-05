import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    flows = {}
    for line in lines[1:1 + n]:
        t, src, dst, b = line.split('|')
        key = (src, dst) if src < dst else (dst, src)
        f = flows.setdefault(key, [0, 0, 0, []])
        f[0] += 1
        f[1] += int(b)
        f[2] = max(f[2], int(b))
        f[3].append(int(t))
    beacons = []
    for key in sorted(flows):
        count, total, maxb, times = flows[key]
        jitter = None
        if count >= 3:
            gaps = [t2 - t1 for t1, t2 in zip(times, times[1:])]
            mu = sum(gaps) / len(gaps)
            if mu > 0:
                d = sum(abs(g - mu) for g in gaps) / len(gaps)
                jitter = int(d * 1000 // mu)
        jstr = '-' if jitter is None else str(jitter)
        print(f'{key[0]} {key[1]} {count} {total} JITTER {jstr}')
        if jitter is not None and jitter <= 50 and maxb <= 200:
            beacons.append(key)
    if beacons:
        for a, b in beacons:
            print(f'BEACON {a} {b}')
    else:
        print('BEACON none')


if __name__ == "__main__":
    main()
