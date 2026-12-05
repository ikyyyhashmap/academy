import sys


def main():
    data = sys.stdin.read().split("\n")
    p = 0
    n_old = int(data[p]); p += 1
    old = {}
    for _ in range(n_old):
        method, path, resp = data[p].split(); p += 1
        old[(method, path)] = int(resp)
    n_new = int(data[p]); p += 1
    new = {}
    for _ in range(n_new):
        method, path, resp = data[p].split(); p += 1
        new[(method, path)] = int(resp)
    breaking = 0
    undocumented = 0
    for op in old:
        if op not in new:
            breaking += 1
        elif new[op] != old[op]:
            breaking += 1
    for op in new:
        if op not in old and new[op] not in (200, 201, 204):
            undocumented += 1
    print(f"BREAKING {breaking}")
    print(f"UNDOCUMENTED {undocumented}")
    print(f"ADDED {len(set(new) - set(old))}")
    verdict = "READY" if breaking == 0 and undocumented == 0 else "HOLD"
    print(f"VERDICT {verdict}")


if __name__ == "__main__":
    main()
