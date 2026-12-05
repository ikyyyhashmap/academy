import sys


def solve(lines):
    p, ver, ihl, opts, mtu = map(int, lines[0].split())
    ip_h = 40 if ver == 6 else ihl * 4
    tcp_h = 20 + opts
    mss = mtu - ip_h - tcp_h
    if mss <= 0:
        return 'error mtu-too-small'
    segs = (p + mss - 1) // mss
    last = p - (segs - 1) * mss
    wire = segs * (14 + ip_h + tcp_h + 4) + p
    return '\n'.join([
        f'segments {segs}',
        f'mss {mss}',
        f'last-bytes {last}',
        f'wire-bytes {wire}',
        f'overhead {wire - p}',
    ])


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
