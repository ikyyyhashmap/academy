
import sys
from fnmatch import fnmatchcase


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    p_n = int(lines[0])
    policies = []
    for l in lines[1:1 + p_n]:
        p = l.split()
        kv = dict(x.split('=', 1) for x in p[2:])
        rules = []
        for r in kv.get('rule', '').split(','):
            if '=' in r:
                k, v = r.split('=', 1)
                rules.append((k, v))
        policies.append(dict(name=p[0], kind=kv.get('kind', '*'),
                             images=[x for x in kv.get('image', '').split(',') if x],
                             rules=rules))
    out = []
    mode = 'Audit'
    for l in lines[1 + p_n:]:
        p = l.split()
        if p[0] == 'mode':
            mode = p[1]
            out.append(f'MODE {mode}')
            continue
        kind, name, image = p[0], p[1], p[2]
        attrs = dict(x.split('=', 1) for x in p[3:])
        hits = []
        for pol in policies:
            if pol['kind'] != '*' and pol['kind'] != kind:
                continue
            if pol['images'] and not any(fnmatchcase(image, pat) for pat in pol['images']):
                continue
            violated = any(attrs.get(k) == v for k, v in pol['rules'])
            if violated:
                hits.append(pol['name'])
        if not hits:
            out.append(f'{name} ALLOWED')
            continue
        if mode == 'Audit':
            out.append(f'{name} AUDIT {",".join(hits)}')
        elif mode == 'Warn':
            out.append(f'{name} WARN {",".join(hits)}')
            out.append(f'{name} ALLOWED')
        else:
            out.append(f'{name} DENIED {",".join(hits)}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
