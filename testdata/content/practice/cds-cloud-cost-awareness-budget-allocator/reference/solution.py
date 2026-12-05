import sys

def tags(s):
    if s == '-':
        return {}
    out = {}
    for kv in s.split(','):
        k, v = kv.split('=')
        out[k] = v
    return out

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    D, dim = map(int, d[0].split())
    r = int(d[1]); i = 2
    rules = []
    for _ in range(r):
        cc, svc, sel = d[i].split(); i += 1
        rules.append((cc, svc, tags(sel)))
    b = int(d[i]); i += 1
    budgets = []
    order = []
    for _ in range(b):
        cc, amt, thr = d[i].split(); i += 1
        budgets.append((cc, int(amt), sorted(int(x) for x in thr.split(','))))
        order.append(cc)
    n = int(d[i]); i += 1
    actual = {}
    untagged = 0
    for _ in range(n):
        parts = d[i].split(); i += 1
        day, res, svc, amt = parts[0], parts[1], parts[2], int(parts[3])
        lt = tags(parts[4]) if len(parts) > 4 else {}
        cc = None
        for rc, rs, sel in rules:
            if rs != '*' and rs != svc:
                continue
            if all(lt.get(k) == v for k, v in sel.items()):
                cc = rc
                break
        if cc is None:
            untagged += amt
        else:
            actual[cc] = actual.get(cc, 0) + amt
    out = []
    for cc, amt, thr in budgets:
        a = actual.get(cc, 0)
        avg = a // D
        fc = a + avg * (dim - D)
        fire = [str(p) for p in thr if fc >= amt * p // 100]
        out.append('%s ACTUAL %d FORECAST %d ALERTS %s' % (cc, a, fc, ' '.join(fire) if fire else 'none'))
    out.append('UNTAGGED %d' % untagged)
    print('\n'.join(out))

if __name__ == '__main__':
    main()
