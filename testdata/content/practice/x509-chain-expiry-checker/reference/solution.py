import sys

def solve():
    lines = [line.strip() for line in sys.stdin if line.strip()]
    if not lines:
        return
    idx = 0
    now = int(lines[idx]); idx += 1
    t = int(lines[idx]); idx += 1
    roots = set(lines[idx:idx + t]); idx += t
    c = int(lines[idx]); idx += 1
    certs = []
    for _ in range(c):
        subj, issuer, nb, na = lines[idx].split(); idx += 1
        certs.append((subj, issuer, int(nb), int(na)))
    if c == 0:
        print("INVALID")
        return
    for subj, issuer, nb, na in certs:
        if not (nb <= now <= na):
            print("INVALID")
            return
    for i in range(c - 1):
        if certs[i][1] != certs[i + 1][0]:
            print("INVALID")
            return
    if certs[-1][1] not in roots:
        print("INVALID")
        return
    print("VALID")

if __name__ == "__main__":
    solve()
