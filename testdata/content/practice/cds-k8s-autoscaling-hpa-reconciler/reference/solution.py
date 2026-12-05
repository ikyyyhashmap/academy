import sys, math

def main():
    d = sys.stdin.read().split('\n')
    t, mn, mx, q, p = map(int, d[0].split())
    cur = int(d[1])
    out = []
    for i in range(t):
        u = list(map(int, d[2 + i].split()))
        if not u:
            want = mn
        else:
            avg = sum(u) / len(u) / q
            want = math.ceil(avg * len(u) / (p / 100))
        want = max(mn, min(mx, want))
        if cur > 0 and abs(want - cur) / cur <= 0.10:
            want = cur
        cur = want
        out.append(str(cur))
    print('\n'.join(out))

if __name__ == '__main__':
    main()
