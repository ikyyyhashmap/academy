
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    c_n = int(lines[0])
    controls = []
    for l in lines[1:1 + c_n]:
        p = l.split()
        cid, check, arg = p[0], p[1], p[2]
        controls.append(dict(id=cid, check=check, arg=arg, evidence=[]))
    retention = None
    for l in lines[1 + c_n:]:
        p = l.split()
        if p[0] == 'retention':
            retention = int(p[1])
        if p[0] == 'event':
            # event <day> <actor> <verb> <resource>
            day, actor, verb, res = int(p[1]), p[2], p[3], p[4]
            for c in controls:
                if c['check'] == 'verb' and verb == c['arg']:
                    c['evidence'].append(day)
                elif c['check'] == 'actor' and actor == c['arg']:
                    c['evidence'].append(day)
                elif c['check'] == 'resource' and res == c['arg']:
                    c['evidence'].append(day)
        elif p[0] == 'setting':
            # setting <key> <value> <day>
            key, value, day = p[1], p[2], int(p[3])
            for c in controls:
                if c['check'] == 'setting' and key == c['arg'] and value == 'enabled':
                    c['evidence'].append(day)
        elif p[0] == 'today':
            today = int(p[1])
    out = []
    for c in controls:
        fresh = [d for d in c['evidence'] if today - d <= retention] if retention is not None else c['evidence']
        if not fresh:
            status = 'FAIL'
        elif len(fresh) >= 2 or c['check'] == 'setting':
            status = 'PASS'
        else:
            status = 'WEAK'
        out.append(f'{c["id"]} {status} evidence={len(fresh)}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
