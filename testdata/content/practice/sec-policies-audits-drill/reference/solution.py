import sys
from datetime import date


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    today = date.fromisoformat(lines[0].split('=', 1)[1])
    n = int(lines[1])
    rank = {'critical': 0, 'high': 1, 'medium': 2, 'low': 3}
    late = []
    counts = {'CLOSED-LATE': 0, 'CLOSED-ONTIME': 0, 'EXCEPTION': 0, 'OPEN': 0}
    for line in lines[2:2 + n]:
        fid, sev, opened, due, closed, exc = line.split('|')
        due_d = date.fromisoformat(due)
        if closed != '-':
            closed_d = date.fromisoformat(closed)
            counts['CLOSED-LATE' if closed_d > due_d else 'CLOSED-ONTIME'] += 1
            continue
        if exc != '-' and date.fromisoformat(exc) >= today:
            counts['EXCEPTION'] += 1
            continue
        if due_d < today:
            days = (today - due_d).days
            late.append((rank[sev], -days, fid, sev, days))
        else:
            counts['OPEN'] += 1
    for r, _, fid, sev, days in sorted(late):
        print(f'{fid} {sev} {days}')
    for k in ('CLOSED-LATE', 'CLOSED-ONTIME', 'EXCEPTION', 'OPEN'):
        print(f'{k} {counts[k]}')


if __name__ == "__main__":
    main()
