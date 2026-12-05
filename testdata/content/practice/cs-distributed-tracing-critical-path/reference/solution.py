import sys


def main():
    data = sys.stdin.read().split()
    n = int(data[0])
    spans = {}
    children = {}
    order = []
    p = 1
    for _ in range(n):
        sid, pid, svc, start, dur = data[p:p + 5]
        p += 5
        start = int(start)
        dur = int(dur)
        spans[sid] = (pid, svc, start, dur)
        children.setdefault(pid, []).append(sid)
        order.append(sid)
    roots = [s for s in order if spans[s][0] == "0"]
    root = roots[0]

    self_time = {}
    path = []
    cur = root
    while True:
        pid, svc, start, dur = spans[cur]
        kids = children.get(cur, [])
        child_total = sum(spans[k][3] for k in kids)
        self_time[svc] = self_time.get(svc, 0) + (dur - child_total)
        path.append(cur)
        if not kids:
            break
        cur = max(kids, key=lambda k: (spans[k][2] + spans[k][3], -order.index(k)))
    print("CRITICAL " + " ".join(path))
    for svc in sorted(self_time):
        print(f"{svc} {self_time[svc]}")


if __name__ == "__main__":
    main()
