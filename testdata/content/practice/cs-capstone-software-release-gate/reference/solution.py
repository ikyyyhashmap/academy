import sys
from fractions import Fraction


def parse_semver(v):
    core = v.split("+")[0]
    core = core.split("-")[0]
    return tuple(int(x) for x in core.split("."))


def main():
    data = sys.stdin.read().split("\n")
    n = int(data[0])
    rings = []
    for i in range(1, n + 1):
        parts = data[i].split()
        name = parts[0]
        traffic = int(parts[1].rstrip("%"))
        reqs = int(parts[2])
        errs = int(parts[3])
        lat_ms = int(parts[4])
        rings.append((name, traffic, reqs, errs, lat_ms))
    last = data[n + 1].split()
    cur, new, err_budget_pct, lat_budget_ms = last[0], last[1], int(last[2]), int(last[3])
    bump = "?"
    a, b = parse_semver(cur), parse_semver(new)
    if b > a:
        if b[0] > a[0]:
            bump = "MAJOR"
        elif b[1] > a[1]:
            bump = "MINOR"
        else:
            bump = "PATCH"
    elif b == a:
        bump = "SAME"
    else:
        bump = "DOWNGRADE"

    deployed = 0
    state = "PROMOTED"
    reason = ""
    for name, traffic, reqs, errs, lat in rings:
        rate = Fraction(errs, reqs) * 100 if reqs else Fraction(0)
        if rate > err_budget_pct or lat > lat_budget_ms:
            state = "ROLLED_BACK"
            reason = name
            break
        deployed = traffic
    print(f"BUMP {bump}")
    if state == "PROMOTED":
        print(f"RESULT PROMOTED {deployed}")
    else:
        print(f"RESULT ROLLED_BACK {deployed} {reason}")
    kept = new if state == "PROMOTED" else cur
    print(f"ACTIVE {kept}")


if __name__ == "__main__":
    main()
