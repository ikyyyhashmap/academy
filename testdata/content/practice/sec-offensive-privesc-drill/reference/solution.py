import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    vectors = []
    types = []
    for line in lines[1:1 + n]:
        parts = line.split('|')
        typ, target = parts[0], parts[1]
        if typ == 'suid':
            rel = 9 if parts[2] == 'yes' else 6
            noise = 2
        else:
            rel, noise = {'capability': (7, 2), 'cron': (6, 4), 'writable-service': (8, 3), 'path-script': (5, 1)}[typ]
        if typ not in types:
            types.append(typ)
        score = rel * 10 - noise
        vectors.append((-score, target, typ, score))
    vectors.sort()
    rank = 0
    for i, (neg, target, typ, score) in enumerate(vectors):
        if i == 0 or score != vectors[i - 1][3]:
            rank = i + 1
        print(f'{rank} {typ} {target} {score}')
    for typ in types:
        print(f'HARDEN {typ}')


if __name__ == "__main__":
    main()
