import sys

def solve():
    data = sys.stdin.read().split()
    if not data:
        return
    it = iter(data)
    capacity = int(next(it))
    refill_rate = int(next(it))
    n = int(next(it))
    tokens = capacity
    last_t = 0
    out = []
    for _ in range(n):
        t = int(next(it))
        req = int(next(it))
        tokens = min(capacity, tokens + (t - last_t) * refill_rate)
        last_t = t
        if tokens >= req:
            tokens -= req
            out.append("ALLOW")
        else:
            out.append("DENY")
    sys.stdout.write("\n".join(out) + "\n")

if __name__ == "__main__":
    solve()
