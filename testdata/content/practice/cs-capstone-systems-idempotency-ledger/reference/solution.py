import sys
from collections import OrderedDict


def main():
    data = sys.stdin.read().split("\n")
    n, m = map(int, data[0].split())
    # m: max keys remembered (LRU capacity of the idempotency store)
    seen = OrderedDict()
    applied = []   # sequence of (key, op, amount) actually applied
    for i in range(1, n + 1):
        key, op, amt = data[i].split()
        amt = int(amt)
        if key in seen:
            seen.move_to_end(key)
            continue  # duplicate delivery: suppressed, cached response replayed
        seen[key] = True
        if len(seen) > m:
            seen.popitem(last=False)
        applied.append((key, op, amt))
    # process applied ops: credit adds, debit subtracts; debit rejected if balance insufficient
    bal = 0
    rejected = 0
    for key, op, amt in applied:
        if op == "credit":
            bal += amt
        else:
            if amt <= bal:
                bal -= amt
            else:
                rejected += 1
    print(f"APPLIED {len(applied)}")
    print(f"SUPPRESSED {n - len(applied)}")
    print(f"REJECTED {rejected}")
    print(f"BALANCE {bal}")
    print(f"KEYS {len(seen)}")


if __name__ == "__main__":
    main()
