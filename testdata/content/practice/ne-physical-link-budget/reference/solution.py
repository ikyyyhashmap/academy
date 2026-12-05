import sys
from decimal import Decimal, ROUND_HALF_UP


def cents(s):
    return int((Decimal(s) * 100).to_integral_value(rounding=ROUND_HALF_UP))


def fmt(c):
    return f'{c // 100}.{c % 100:02d}'


def solve(lines):
    a = lines[0].split()
    tx, rx, km, con, spl = cents(a[0]), cents(a[1]), cents(a[2]), int(a[3]), int(a[4])
    fiber = a[5]
    budget = tx - rx
    att = 35 if fiber == 'smf' else 300  # dB/km in hundredths
    # km (hundredths) * att (hundredths) -> hundredths of dB: /100
    # km (hundredths) * dB/km (hundredths) = dB in ten-thousandths; round half up to hundredths
    loss = (km * att + 50) // 100 + con * 75 + spl * 30
    margin = budget - loss
    if margin >= 300:
        verdict = 'ok'
    elif margin >= 0:
        verdict = 'marginal'
    else:
        verdict = 'fail'
    b = lines[1].split()
    psu = cents(b[0])
    cls = [0, 1540, 400, 700, 1540, 3000]
    used = sum(cls[int(c)] for c in b[2:])
    head = psu - used
    out = [
        f'budget {fmt(budget)}',
        f'loss {fmt(loss)}',
        f'margin {fmt(margin)}',
        f'verdict {verdict}',
        f'poe headroom {fmt(head)}',
        f'poe {"ok" if head >= 0 else "overload"}',
    ]
    return '\n'.join(out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
