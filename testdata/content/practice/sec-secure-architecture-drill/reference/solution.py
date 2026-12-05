import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    zone_t = {'internet': 0, 'dmz': 1, 'internal': 2, 'restricted': 3, 'management': 4}
    cls_t = {'public': 0, 'internal': 1, 'confidential': 2, 'restricted': 3}
    comp = {}
    for line in lines[1:1 + n]:
        name, zone, maxc = line.split('|')
        comp[name] = (zone_t[zone], cls_t[maxc])
    ok = bad = 0
    for line in lines[n + 1:n + 1 + m]:
        src, dst, cls, gw = line.split()
        c = cls_t[cls]
        rules = []
        if comp[src][0] < comp[dst][0] and gw == 'no':
            rules.append('crosses-trust')
        if c > comp[dst][1]:
            rules.append('over-class')
        if c > comp[src][1]:
            rules.append('store-escalation')
        if rules:
            bad += 1
            print(f'VIOLATION {src} {dst} {",".join(rules)}')
        else:
            ok += 1
            print(f'OK {src} {dst}')
    print(f'TOTAL ok {ok} violated {bad}')


if __name__ == "__main__":
    main()
