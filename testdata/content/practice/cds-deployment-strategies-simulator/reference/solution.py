
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    steps = [int(x) for x in lines[0].split(',')]
    max_err, max_p99, min_req = map(int, lines[1].split())
    cur = 0
    passed = False
    out = []
    rolled = False
    for l in lines[2:]:
        p = l.split()
        if p[0] == 'report':
            err, p99, req = int(p[1]), int(p[2]), int(p[3])
            if req < min_req:
                out.append('HOLD')
            elif err > max_err or p99 > max_p99:
                out.append(f'ROLLED BACK at {steps[cur]}%')
                rolled = True
                break
            else:
                out.append(f'PASS at {steps[cur]}%')
                passed = True
        elif p[0] == 'shift':
            if not passed:
                out.append('BLOCKED no passing report')
            elif cur == len(steps) - 1:
                out.append('BLOCKED at final step')
            else:
                out.append(f'SHIFT {steps[cur]}->{steps[cur + 1]}')
                cur += 1
                passed = False
    if rolled:
        out.append('FINAL weight=0 state=ROLLED_BACK')
    elif cur == len(steps) - 1 and passed:
        out.append(f'FINAL weight={steps[cur]} state=COMPLETE')
    else:
        out.append(f'FINAL weight={steps[cur]} state=CANARY')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
