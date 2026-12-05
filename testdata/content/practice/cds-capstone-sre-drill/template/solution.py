#!/usr/bin/env python3
import sys


def round_half_up(num, den, places):
    """Round num/den (non-negative integers) to `places` decimals, half up, as a string."""
    # TODO: implement integer half-up rounding
    return "0." + "0" * places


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
    # TODO: build the list of (start, end) down intervals from DOWN/UP events;
    # an open DOWN runs to W.

    downtime = sum(e - s for s, e in intervals)
    cum = 0
    exhausted_at = None
    # TODO: find the absolute minute at which cumulative downtime first reaches the budget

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
    # TODO: DR verdict (every incident dur <= RTO and downtime <= RPO)
    out.append("dr=fail")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
