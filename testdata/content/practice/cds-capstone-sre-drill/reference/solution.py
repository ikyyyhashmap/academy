#!/usr/bin/env python3
import sys


def round_half_up(num, den, places):
    """Round num/den (non-negative integers) to `places` decimals, half up, as a string."""
    if num < 0:
        raise ValueError("negative")
    scale = 10 ** places
    scaled = (num * 2 * scale + den) // (2 * den)
    whole, frac = divmod(scaled, scale)
    return f"{whole}.{str(frac).rjust(places, '0')}"


def main():
    data = sys.stdin.buffer.read().split()
    it = iter(data)
    W = int(next(it)); slo = int(next(it))
    rto = int(next(it)); rpo = int(next(it)); n = int(next(it))
    events = []
    for _ in range(n):
        m = int(next(it)); kind = next(it).decode()
        events.append((m, kind))

    budget_units = W * (10000 - slo)
    intervals = []
    start = None
    for m, kind in events:
        if kind == "DOWN" and start is None:
            start = m
        elif kind == "UP" and start is not None:
            intervals.append((start, m))
            start = None
    if start is not None:
        intervals.append((start, W))

    downtime = sum(e - s for s, e in intervals)
    exhausted_at = None
    cum = 0
    for s, e in intervals:
        d = e - s
        # cumulative downtime after minute (s + k) is cum + k + 1; exhausted when
        # (cum + k + 1) * 10000 >= budget_units
        need = (budget_units + 9999) // 10000  # minutes of downtime needed to reach budget
        if exhausted_at is None and cum + d >= need:
            exhausted_at = s + (need - cum) - 1
        cum += d

    if downtime * 10000 >= budget_units:
        remaining = "over"
    else:
        remaining = round_half_up(budget_units - downtime * 10000, 10000, 1)
    mttr = round_half_up(downtime, len(intervals), 2) if intervals else "0.00"

    out = [f"budget={round_half_up(budget_units, 10000, 1)}",
           f"downtime={downtime}",
           f"exhausted_at={exhausted_at if exhausted_at is not None else 'none'}",
           f"remaining={remaining}",
           f"mttr={mttr}"]
    for i, (s, e) in enumerate(intervals, 1):
        out.append(f"incident {i} start={s} end={e} dur={e - s}")
    ok = downtime <= rpo and all(e - s <= rto for s, e in intervals)
    out.append("dr=pass" if ok else "dr=fail")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
