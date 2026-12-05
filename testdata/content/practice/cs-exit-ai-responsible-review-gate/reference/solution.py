import sys
from fractions import Fraction


def fr(x):
    return "n/a" if x is None else f"{x.numerator}/{x.denominator}"


def main():
    data = sys.stdin.read().split("\n")
    n = int(data[0])
    slices = []
    for i in range(1, n + 1):
        name, tp, fp, fn, tn = data[i].split()
        slices.append((name, int(tp), int(fp), int(fn), int(tn)))
    min_support, max_gap_pct, min_recall_num, min_recall_den = map(int, data[n + 1].split())
    min_recall = Fraction(min_recall_num, min_recall_den)
    rows = []
    failures = []
    for name, tp, fp, fn, tn in slices:
        support = tp + fn
        recall = Fraction(tp, support) if support else None
        fpr = Fraction(fp, fp + tn) if (fp + tn) else Fraction(0)
        status = "OK"
        if support < min_support:
            status = "LOW_SUPPORT"
        elif recall is not None and recall < min_recall:
            status = "LOW_RECALL"
        rows.append((name, recall, fpr, status))
        if status != "OK":
            failures.append(name)
    valid = [r[1] for r in rows if r[3] != "LOW_SUPPORT" and r[1] is not None]
    gap = (max(valid) - min(valid)) if len(valid) >= 2 else Fraction(0)
    gap_ok = gap * 100 <= max_gap_pct
    for name, recall, fpr, status in rows:
        print(f"SLICE {name} {fr(recall)} {fr(fpr)} {status}")
    print(f"GAP {fr(gap)}")
    tp_all = sum(s[1] for s in slices)
    fn_all = sum(s[3] for s in slices)
    overall = Fraction(tp_all, tp_all + fn_all) if (tp_all + fn_all) else Fraction(0)
    print(f"OVERALL {fr(overall)}")
    print("VERDICT " + ("SHIP" if not failures and gap_ok else "BLOCK"))


if __name__ == "__main__":
    main()
