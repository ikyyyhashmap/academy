import bisect
import sys


def main():
    data = sys.stdin.read().split("\n")
    n = int(data[0])
    ops = []
    for i in range(1, n + 1):
        cid, kind, start, end, val = data[i].split()
        ops.append((cid, kind, int(start), int(end), int(val)))
    writes = sorted((o for o in ops if o[1] == "write"), key=lambda o: o[2])
    reads = [o for o in ops if o[1] == "read"]
    # Writes are non-overlapping, so they have a total real-time order.
    # Register starts at 0.
    starts = [w[2] for w in writes]
    ends = [w[3] for w in writes]
    vals = [w[4] for w in writes]
    # prefix value: after the i-th write completes the value is vals[i]
    illegal = []
    for cid, _, rs, re_, v in reads:
        # k = number of writes completed before the read started
        k = bisect.bisect_right(ends, rs)   # writes[0:k] ended <= rs
        legal = False
        if k > 0 and vals[k - 1] == v:
            legal = True
        elif k == 0 and v == 0:
            legal = True
        else:
            # any write overlapping the read interval: started < re_ and ended > rs
            lo = bisect.bisect_left(starts, rs)
            hi = bisect.bisect_left(starts, re_)
            if vals[lo:hi] and v in vals[lo:hi]:
                legal = True
        if not legal:
            illegal.append(cid)
    print(f"WRITES {len(writes)}")
    print(f"READS {len(reads)}")
    print(f"ILLEGAL {len(illegal)}")
    print("CLIENTS " + " ".join(illegal) if illegal else "CLIENTS -")


if __name__ == "__main__":
    main()
