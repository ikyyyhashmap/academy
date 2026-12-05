
import sys
from fnmatch import fnmatchcase


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    NOW = None
    policies, exceptions, resources = [], {}, []
    for l in lines:
        p = l.split()
        if p[0] == 'now':
            NOW = p[1]
        elif p[0] == 'policy':
            kv = dict(x.split('=', 1) for x in p[2:])
            policies.append((p[1], kv.get('kind', '*'), kv.get('ns', '*'),
                             [k for k in kv.get('require-label', '').split(',') if k],
                             [k for k in kv.get('forbid-label', '').split(',') if k]))
        elif p[0] == 'exception':
            exceptions[(p[1], p[2])] = p[3]
        elif p[0] == 'resource':
            kv = dict(x.split('=', 1) for x in p[3:])
            labels = {}
            for pair in kv.get('labels', '').split(','):
                if '=' in pair:
                    k, v = pair.split('=', 1)
                    labels[k] = v
            resources.append((p[1], p[2], labels))
    out = []
    for pol, kind, ns, req, forb in sorted(policies):
        for r_kind, r_ns, labels in resources:
            if kind != '*' and kind != r_kind:
                continue
            if ns != '*' and not fnmatchcase(r_ns, ns):
                continue
            exp = exceptions.get((pol, r_ns))
            if exp is not None and exp >= NOW:
                continue
            for k in req:
                if k not in labels:
                    out.append(f'DENY {pol} {r_ns} missing label {k}')
            for k in forb:
                if k in labels:
                    out.append(f'DENY {pol} {r_ns} forbidden label {k}={labels[k]}')
    out.append(f'RESULT {len(out)} denied')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
