import sys


def cond_ok(attrs, cond):
    parts = cond.split(' ')
    key, op = parts[0], parts[1]
    val = ' '.join(parts[2:])
    if op == 'exists':
        return key in attrs
    if key not in attrs:
        return False
    a = attrs[key]
    if op == 'eq':
        return a == val
    if op == 'ne':
        return a != val
    if op == 'in':
        return a in val.split(',')
    if op in ('gt', 'lt'):
        try:
            ai, vi = int(a), int(val)
        except ValueError:
            return False
        return ai > vi if op == 'gt' else ai < vi
    return False


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    p = int(lines[0])
    policies = []
    for line in lines[1:1 + p]:
        name, sev, eff, conds = line.split('|')
        policies.append((name, sev, eff, conds.split(';')))
    r = int(lines[p + 1])
    per = {}
    deny_accts = set()
    for line in lines[p + 2:p + 2 + r]:
        parts = line.split('|')
        rid, acct = parts[0], parts[1]
        attrs = dict(kv.split('=', 1) for kv in parts[2:])
        per.setdefault(acct, [0, 0])
        for name, sev, eff, conds in policies:
            if all(cond_ok(attrs, c) for c in conds):
                print(f'FINDING {rid} {name} {sev} {eff}')
                per[acct][0 if eff == 'deny' else 1] += 1
                if eff == 'deny':
                    deny_accts.add(acct)
    for acct in sorted(per):
        d, a = per[acct]
        print(f'ACCOUNT {acct} deny {d} audit {a}')
    if deny_accts:
        for acct in sorted(deny_accts):
            print(f'BLOCK-DEPLOY {acct}')
    else:
        print('BLOCK-DEPLOY none')


if __name__ == "__main__":
    main()
