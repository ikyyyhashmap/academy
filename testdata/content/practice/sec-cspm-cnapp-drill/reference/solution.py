import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    exc = set(lines[0].split('=', 1)[1].split(',')) - {'none', ''}
    base = {'critical': 50, 'high': 30, 'medium': 15, 'low': 5}
    cls = {'public': 0, 'internal': 5, 'confidential': 10, 'restricted': 20}
    rows = []
    excluded = 0
    for line in lines[2:]:
        fid, res, sev, exposed, priv, klass = line.split('|')
        if fid in exc:
            excluded += 1
            continue
        score = base[sev]
        if exposed == 'yes':
            score += 25
        if priv == 'yes':
            score += 20
        score += cls[klass]
        rows.append((-score, fid, res))
    rows.sort()
    for neg, fid, res in rows:
        print(f'{fid} {res} {-neg}')
    print(f'EXCLUDED {excluded}')
    print(f'OVER60 {sum(1 for r in rows if -r[0] >= 60)}')


if __name__ == "__main__":
    main()
