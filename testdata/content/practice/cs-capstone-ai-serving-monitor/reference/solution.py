import sys
from fractions import Fraction


def main():
    data = sys.stdin.read().split()
    p = 0
    n = int(data[p]); p += 1
    bins = int(data[p]); p += 1
    # reference distribution over `bins` confidence bins (counts)
    ref = [int(data[p + i]) for i in range(bins)]; p += bins
    rows = []
    for _ in range(n):
        conf = int(data[p]); label = int(data[p + 1]); correct = int(data[p + 2])
        rows.append((conf, label, correct)); p += 3
    thresholds = [int(x) for x in data[p].split(",")]
    ref_total = sum(ref)
    cur = [0] * bins
    for conf, _, _ in rows:
        b = min(conf * bins // 101, bins - 1)
        cur[b] += 1
    # PSI with reference bins: sum (cur% - ref%) * ln(cur%/ref%) -> we avoid floats: use
    # a rational proxy: sum |cur_frac - ref_frac| (total variation distance) * 100, as a fraction.
    tv = Fraction(0)
    for i in range(bins):
        tv += abs(Fraction(cur[i], n) - Fraction(ref[i], ref_total))
    tv *= 100
    alert = "ALERT" if tv > Fraction(20) else "OK"
    print(f"TV {tv.numerator}/{tv.denominator} {alert}")
    for t in thresholds:
        accepted = [(c, l, k) for c, l, k in rows if c >= t]
        if not accepted:
            print(f"T {t} 0 0/1 0/1")
            continue
        tp = sum(1 for _, _, k in accepted if k == 1)
        prec = Fraction(tp, len(accepted))
        pos_total = sum(1 for _, l, _ in rows if l == 1)
        rec = Fraction(tp, pos_total) if pos_total else Fraction(0)
        print(f"T {t} {len(accepted)} {prec.numerator}/{prec.denominator} {rec.numerator}/{rec.denominator}")


if __name__ == "__main__":
    main()
