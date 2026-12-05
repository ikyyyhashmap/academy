
import sys
from collections import defaultdict


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    ns = {}
    for l in lines[1:1 + n]:
        p = l.split()
        # name tenant quota_cpu
        ns[p[0]] = dict(tenant=p[1], quota=int(p[2]), used=0)
    pols = defaultdict(set)
    for l in lines[1 + n:1 + n + m]:
        a, b = l.split()
        pols[a].add(b)  # a -> b allowed
    q = int(lines[1 + n + m])
    out = []
    for l in lines[2 + n + m:2 + n + m + q]:
        p = l.split()
        kind = p[0]
        if kind == 'pod':
            name, n, cpu = p[1], p[2], int(p[3])
            if n not in ns:
                out.append(f'{name} REJECTED unknown-namespace')
            elif ns[n]['used'] + cpu > ns[n]['quota']:
                out.append(f'{name} REJECTED cpu-quota {ns[n]["used"]}+{cpu}>{ns[n]["quota"]}')
            else:
                ns[n]['used'] += cpu
                out.append(f'{name} ADMITTED tenant={ns[n]["tenant"]}')
        elif kind == 'flow':
            src, dst = p[1], p[2]
            if src not in ns or dst not in ns:
                out.append(f'FLOW {src}->{dst} unknown-namespace')
            elif ns[src]['tenant'] != ns[dst]['tenant'] and dst not in pols[src]:
                out.append(f'FLOW {src}->{dst} DENIED cross-tenant')
            else:
                out.append(f'FLOW {src}->{dst} ALLOWED')
    for name in sorted(ns):
        out.append(f'QUOTA {name} cpu={ns[name]["used"]}/{ns[name]["quota"]}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
