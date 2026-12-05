import sys

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    b = int(d[i]); i += 1
    bindings = []
    for _ in range(b):
        scope, kind, name = d[i].split(); i += 1
        ns = None
        if scope == 'RoleBinding':
            ns = d[i].split()[1]; i += 1
        subs = d[i].split()[1:]; i += 1
        rules = d[i][6:].split(); i += 1
        parsed = []
        for r in rules:
            parts = r.split(';')
            verbs = parts[0].split(',')
            resources = parts[1].split(',')
            groups = parts[2].split(',')
            names = [] if parts[3] == '-' else parts[3].split(',')
            parsed.append((verbs, resources, groups, names))
        bindings.append((scope, ns, set(subs), parsed))
    q = int(d[i]); i += 1
    out = []
    for _ in range(q):
        user, groups, verb, res, grp, ns, name = d[i].split(); i += 1
        gset = [] if groups == '-' else groups.split('+')
        subs = {'user:' + user} | {'group:' + g for g in gset}
        if user.startswith('sa:'):
            pass
        ok = False
        for scope, bns, bsubs, rules in bindings:
            if not (bsubs & subs):
                continue
            if bns is not None and bns != ns:
                continue
            for verbs, resources, groups_, names in rules:
                if verb not in verbs and '*' not in verbs:
                    continue
                if res not in resources and '*' not in resources:
                    continue
                if grp not in groups_ and '*' not in groups_:
                    continue
                if names and name not in names:
                    continue
                ok = True
        out.append('ALLOW' if ok else 'DENY')
    print('\n'.join(out))

if __name__ == '__main__':
    main()
