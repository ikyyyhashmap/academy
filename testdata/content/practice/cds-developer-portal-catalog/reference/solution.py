
import sys
sys.setrecursionlimit(10000)


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    svcs = {}
    for l in lines[1:1 + n]:
        p = l.split()
        name, owner, tier, deps, extras = p[0], p[1], p[2], p[3], p[4:]
        svcs[name] = dict(owner=owner, tier=tier, deps=[d for d in deps.split(',') if d != '-'],
                          runbook='runbook' in extras, oncall='oncall' in extras, slo='slo' in extras)
    memo = {}

    def calc(s):
        if s in memo:
            return memo[s]
        ds = svcs[s]['deps']
        depth = 0
        bad = False
        for d in ds:
            if d not in svcs:
                bad = True
                continue
            dd, db = calc(d)
            depth = max(depth, 1 + dd)
            bad = bad or db
        memo[s] = (depth, bad)
        return memo[s]

    out = []
    for name in sorted(svcs):
        s = svcs[name]
        depth, bad = calc(name)
        score = 100
        checks = []
        if not s['owner'].startswith('team-'):
            score -= 25; checks.append('owner')
        if not s['runbook']:
            score -= 20; checks.append('runbook')
        if not s['oncall']:
            score -= 20; checks.append('oncall')
        if s['tier'] == 'critical' and not s['slo']:
            score -= 25; checks.append('slo')
        if bad:
            score -= 10; checks.append('deps')
        out.append(f'{name} score={max(score, 0)} tier={s["tier"]} depth={depth} missing={",".join(checks) if checks else "none"}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
