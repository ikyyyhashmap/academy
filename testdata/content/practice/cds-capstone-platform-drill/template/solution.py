#!/usr/bin/env python3
import sys


def main():
    data = sys.stdin.read().split()
    pos = 0

    def nxt():
        nonlocal pos
        v = data[pos]
        pos += 1
        return v

    q = int(nxt())
    quota = {}
    for _ in range(q):
        t = nxt()
        quota[t] = [int(nxt()), int(nxt()), int(nxt()), 0, 0, 0]
    s = int(nxt())
    secrets = {}
    for _ in range(s):
        name = nxt()
        secrets[name] = nxt()
    w = int(nxt())
    out = []
    for _ in range(w):
        name = nxt()
        tenant = nxt()
        cpu = int(nxt())
        mem = int(nxt())
        reps = int(nxt())
        image = nxt()
        secret = nxt()
        hostnet = int(nxt())
        priv = int(nxt())

        reasons = []
        # TODO policy 1: image-tag (explicit tag, not latest)
        # TODO policy 2: resources (cpu > 0 and mem > 0)
        # TODO policy 3: host-network
        # TODO policy 4: privileged
        # TODO policy 5/6: secret-missing / secret-scope
        # TODO policy 7: tenant-unknown
        if reasons:
            out.append(f"{name} DENY {','.join(reasons)}")
        else:
            # TODO quota check (quota-cpu, quota-memory, quota-pods) and update totals
            out.append(f"{name} ALLOW")

    for t in sorted(quota):
        c, m, p, uc, um, up = quota[t]
        out.append(f"tenant {t} cpu={uc}/{c} mem={um}/{m} pods={up}/{p}")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
