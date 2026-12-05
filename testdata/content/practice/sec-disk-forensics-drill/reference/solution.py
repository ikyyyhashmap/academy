import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    zero = '1601-01-01 00:00:00'
    rank = {'C': 0, 'M': 1, 'E': 2, 'A': 3}
    events = []
    for line in lines[1:1 + n]:
        path, m, e, a, c = line.split('|')
        for typ, ts in (('M', m), ('E', e), ('A', a), ('C', c)):
            if ts != zero:
                events.append((ts, rank[typ], path, typ))
    events.sort()
    for ts, _, path, typ in events:
        print(f'{ts} {typ} {path}')
    print(f'FIRST {events[0][2]}')
    print(f'LAST {events[-1][2]}')


if __name__ == "__main__":
    main()
