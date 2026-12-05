import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    tpts = {'ip': 10, 'domain': 20, 'hash': 30}
    cpts = {'low': 0, 'medium': 10, 'high': 25, 'critical': 40}
    auto = appr = 0
    for line in lines[1:1 + n]:
        cid, typ, _val, crit, hits = line.split('|')
        score = tpts[typ] + cpts[crit] + int(hits) * 10
        if score >= 80:
            action = 'ISOLATE'
            mode = 'NEEDS-APPROVAL' if crit == 'critical' else 'AUTO'
        elif score >= 40:
            action = 'BLOCK-IOC'
            mode = 'AUTO'
        else:
            action = 'CLOSE'
            mode = 'AUTO'
        if typ == 'hash':
            mode = 'NEEDS-APPROVAL'
        if mode == 'AUTO':
            auto += 1
        else:
            appr += 1
        print(f'{cid} {score} {action} {mode}')
    print(f'AUTO {auto}')
    print(f'NEEDS-APPROVAL {appr}')


if __name__ == "__main__":
    main()
