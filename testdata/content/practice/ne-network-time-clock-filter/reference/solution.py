import sys


def half(x):
    # x is in half-units; print integer if even else k.5
    return str(x // 2) if x % 2 == 0 else f'{x // 2}.5'


def solve(lines):
    s = int(lines[0])
    srcs = []
    i = 1
    for idx in range(s):
        st, n = map(int, lines[i].split())
        i += 1
        samples = []
        for _ in range(n):
            o, d, p = map(int, lines[i].split())
            i += 1
            samples.append((o, d, p))
        srcs.append((st, samples))
    survivors = []
    for idx, (st, samples) in enumerate(srcs):
        if not (1 <= st <= 15):
            continue
        best = min(samples, key=lambda t: (t[1] // 2 + t[2] + abs(t[0]), t[0], t[1]))
        # root distance = delay/2 + disp, in half-ms
        root = best[1] + 2 * best[2]
        survivors.append((root, st, idx, best))
    if not survivors:
        return 'no-source'
    survivors.sort(key=lambda t: (t[0], t[1], t[2]))
    root, st, idx, best = survivors[0]
    o, d, p = best
    return '\n'.join([
        f'chosen {idx} {st}',
        f'offset {half(2 * o)}',
        f'delay {half(2 * d)}',
        f'rootdist {half(root)}',
        f'survivors {len(survivors)}',
    ])


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
