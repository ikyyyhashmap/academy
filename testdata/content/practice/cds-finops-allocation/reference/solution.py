
import sys
from collections import defaultdict


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    b_n = int(lines[0])
    budgets = {}
    order = []
    for l in lines[1:1 + b_n]:
        p = l.split()
        budgets[p[0]] = int(p[1])
        order.append(p[0])
    m = int(lines[1 + b_n])
    by_svc = defaultdict(int)
    untagged = 0
    for l in lines[2 + b_n:2 + b_n + m]:
        p = l.split()
        team, svc, amount = p[0], p[1], int(p[2])
        if team not in budgets:
            untagged += amount
            continue
        by_svc[(team, svc)] += amount
    requests = int(lines[2 + b_n + m])
    out = []
    grand = 0
    for team in order:
        spent = sum(v for (t, s), v in by_svc.items() if t == team)
        grand += spent
        b = budgets[team]
        pct = spent * 100 // b if b else 0
        status = 'OVER' if spent > b else 'ALERT' if pct >= 80 else 'OK'
        out.append(f'{team} spent={spent} budget={b} pct={pct} status={status}')
        for (t, s), v in sorted(by_svc.items()):
            if t == team:
                out.append(f'  {s} {v} share={v * 100 // spent if spent else 0}%')
    out.append(f'untagged {untagged}')
    out.append(f'grand_total {grand}')
    out.append(f'unit_cost {grand * 1000000 // requests if requests else 0} micro-cents/request')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
