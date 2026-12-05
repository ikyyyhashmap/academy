import sys
from collections import Counter
from fractions import Fraction


def main():
    data = sys.stdin.read().split("\n")
    n, k = map(int, data[0].split())
    rows = []
    for i in range(1, n + 1):
        parts = data[i].split()
        rid = int(parts[0])
        rows.append((rid, tuple(parts[1:-1]), parts[-1]))
    train = [r for r in rows if r[0] % k != 0]
    ev = [r for r in rows if r[0] % k == 0]
    counts = Counter(l for _, _, l in train)
    majority = min(counts, key=lambda l: (-counts[l], l))
    correct = sum(1 for _, _, l in ev if l == majority)
    acc = Fraction(correct, len(ev)) if ev else Fraction(0)
    seen = set(f for _, f, _ in train)
    leak = sum(1 for _, f, _ in ev if f in seen)
    ev_counts = Counter(l for _, _, l in ev)
    out = [
        f"MAJORITY {majority}",
        f"TRAIN {len(train)} EVAL {len(ev)}",
        f"ACC {acc.numerator}/{acc.denominator}",
        f"LEAK {leak}",
    ]
    for l in sorted(set(counts) | set(ev_counts)):
        out.append(f"CLASS {l} {counts[l]} {ev_counts[l]}")
    print("\n".join(out))


if __name__ == "__main__":
    main()
