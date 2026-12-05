import sys
from decimal import Decimal, ROUND_HALF_UP


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    inc = []
    for line in lines[1:1 + n]:
        iid, s, d, c, cl, by = line.split('|')
        inc.append((iid, int(s), int(d), int(c), int(cl), by))
    k = int(lines[n + 1])
    vulns = []
    for line in lines[n + 2:n + 2 + k]:
        vid, pub, pat = line.split('|')
        vulns.append((vid, int(pub), int(pat)))

    def mean(vals):
        if not vals:
            return Decimal(0)
        return (Decimal(sum(vals)) / Decimal(len(vals))).quantize(Decimal('0.01'), rounding=ROUND_HALF_UP)

    print(f'MTTD {mean([d - s for _, s, d, _, _, _ in inc])}')
    print(f'MTTR {mean([cl - d for _, _, d, _, cl, _ in inc])}')
    print(f'CONTAINMENT {mean([c - d for _, _, d, c, _, _ in inc])}')
    print(f"EXTERNAL-DETECT {sum(1 for i in inc if i[5] == 'external')}")
    print(f'PATCH-LATENCY {mean([p - pub for _, pub, p in vulns])}')
    print(f'SLA-BREACHES {sum(1 for _, pub, p in vulns if p - pub > 72)}')
    for iid, s, d, c, cl, by in inc:
        if d - s > 24:
            print(f'SLOW {iid} {d - s}')


if __name__ == "__main__":
    main()
