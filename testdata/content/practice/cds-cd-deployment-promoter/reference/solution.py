
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    e = int(lines[0])
    envs = []
    for l in lines[1:1 + e]:
        kv = dict(x.split('=', 1) for x in l.split()[1:])
        tests = [t for t in kv.get('tests', '').split(',') if t]
        appr = [a for a in kv.get('approval', '').split(',') if a]
        envs.append((l.split()[0], tests, appr))
    idx = {n: i for i, (n, _, _) in enumerate(envs)}
    art = {}
    results = []
    for l in lines[1 + e:]:
        p = l.split()
        sha, env, kind = p[0], p[1], p[2]
        what = p[3] if len(p) > 3 else ''
        st = art.setdefault(sha, {'passed': set(), 'approved': set(), 'deployed': [False] * e, 'events': []})
        key = (env, what)
        if kind == 'pass':
            st['passed'].add(key)
        elif kind == 'approved':
            st['approved'].add(key)
        elif kind == 'deploy':
            reasons = []
            i = idx[env]
            if i > 0 and not st['deployed'][i - 1]:
                prev = envs[i - 1][0]
                reasons.append(f'not deployed to {prev}')
            missing = [t for t in envs[i][1] if (env, t) not in st['passed']]
            if missing:
                reasons.append('tests ' + ','.join(missing))
            appr = [a for a in envs[i][2] if (env, a) not in st['approved']]
            if appr:
                reasons.append('approvals ' + ','.join(appr))
            if reasons:
                results.append(f'{sha} {env} REJECTED ' + '; '.join(reasons))
            else:
                st['deployed'][i] = True
                results.append(f'{sha} {env} OK')
    print('\n'.join(results))


if __name__ == "__main__":
    main()
