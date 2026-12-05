import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    injects = []
    for line in lines[1:1 + n]:
        t, iid, cat, dec = line.split('|')
        injects.append((int(t), iid, cat, dec))
    k = int(lines[n + 1])
    gaps = {}
    for line in lines[n + 2:n + 2 + k]:
        iid, gtype, owner = line.split('|')
        gaps[iid] = (gtype, owner)
    for t, iid, cat, dec in sorted(injects):
        print(f'[{t}] {iid} {cat} {dec}')
    missed = sorted(i for _, i, _, d in injects if d == 'missed')
    print(f'MISSED {len(missed)}')
    for iid in missed:
        gtype, owner = gaps.get(iid, ('unassigned', '-'))
        print(f'GAP {iid} {gtype} {owner}')
    for cat in ('legal', 'comms', 'eng', 'exec'):
        cnt = sum(1 for _, _, c, d in injects if c == cat and d == 'missed')
        print(f'CATEGORY {cat} {cnt}')


if __name__ == "__main__":
    main()
