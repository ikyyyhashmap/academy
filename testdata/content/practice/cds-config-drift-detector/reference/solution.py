
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    ignore = set(x for x in lines[0].split()[1:] if x)
    desired, actual = {}, {}
    for l in lines[1:]:
        kind, name, typ, kv = l.split(' ', 3)
        attrs = {}
        for p in kv.split(','):
            if p.strip():
                k, v = p.split('=', 1)
                attrs[k] = v
        (desired if kind == 'D' else actual)[name] = (typ, attrs)
    add = sorted(n for n in desired if n not in actual)
    rem = sorted(n for n in actual if n not in desired)
    chg = []
    for n in sorted(desired):
        if n in actual:
            dt, da = desired[n]
            at, aa = actual[n]
            diffs = []
            if dt != at:
                diffs.append(('type', at, dt))
            for k in sorted(set(da) | set(aa)):
                if k in ignore:
                    continue
                if da.get(k) != aa.get(k):
                    diffs.append((k, aa.get(k, 'null'), da.get(k, 'null')))
            if diffs:
                chg.append((n, dt, diffs))
    out = []
    for n in add:
        out.append(f'+ {n} (type={desired[n][0]})')
        for k in sorted(desired[n][1]):
            out.append(f'  {k} = {desired[n][1][k]}')
    for n, dt, diffs in chg:
        out.append(f'~ {n}')
        for k, a, d in diffs:
            out.append(f'  {k}: {a} -> {d}')
    for n in rem:
        out.append(f'- {n} (type={actual[n][0]})')
    out.append(f'Plan: {len(add)} to add, {len(chg)} to change, {len(rem)} to destroy.')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
