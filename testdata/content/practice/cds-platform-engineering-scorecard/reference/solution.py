
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    t, c = map(int, lines[0].split())
    caps = {}
    for l in lines[1:1 + c]:
        p = l.split()
        caps[p[0]] = (int(p[1]), int(p[2]))  # hours saved per team per week, maintenance cost per week
    rows = []
    total_toil_before = 0
    total_toil_after = 0
    for l in lines[1 + c:1 + c + t]:
        p = l.split()
        name, eng, toil, used = p[0], int(p[1]), int(p[2]), [x for x in p[3].split(',') if x != '-']
        rows.append((name, eng, toil, used))
        total_toil_before += toil
        total_toil_after += max(toil - sum(caps[u][0] for u in used), 0)
    out = []
    for cn in sorted(caps):
        users = [r for r in rows if cn in r[3]]
        saved = sum(min(r[2], caps[cn][0]) for r in users)
        net = saved - caps[cn][1]
        out.append(f'{cn} teams={len(users)}/{t} adoption={len(users) * 100 // t if t else 0}% net_hours={net}')
    out.append(f'toil_before {total_toil_before} toil_after {total_toil_after} reduction {total_toil_before - total_toil_after}')
    for name, eng, toil, used in sorted(rows):
        saved = sum(min(toil, caps[u][0]) for u in used)
        after = toil - saved
        load = after / eng if eng else 0.0
        tier = 'LOW' if after <= eng * 4 else 'HIGH'
        out.append(f'{name} engineers={eng} toil_before={toil} toil_after={after} load={tier}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
