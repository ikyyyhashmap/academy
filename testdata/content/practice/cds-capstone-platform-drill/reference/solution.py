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
        tag = image.rsplit(":", 1)[1] if ":" in image else ""
        if tag == "" or tag == "latest":
            reasons.append("image-tag")
        if cpu <= 0 or mem <= 0:
            reasons.append("resources")
        if hostnet != 0:
            reasons.append("host-network")
        if priv != 0:
            reasons.append("privileged")
        if secret != "-":
            if secret not in secrets:
                reasons.append("secret-missing")
            else:
                sc = secrets[secret]
                if sc != "shared" and sc != tenant:
                    reasons.append("secret-scope")
        if tenant not in quota:
            reasons.append("tenant-unknown")

        if reasons:
            out.append(f"{name} DENY {','.join(reasons)}")
            continue

        qt = quota[tenant]
        dc, dm, dp = cpu * reps, mem * reps, reps
        if qt[3] + dc > qt[0]:
            out.append(f"{name} DENY quota-cpu")
        elif qt[4] + dm > qt[1]:
            out.append(f"{name} DENY quota-memory")
        elif qt[5] + dp > qt[2]:
            out.append(f"{name} DENY quota-pods")
        else:
            qt[3] += dc
            qt[4] += dm
            qt[5] += dp
            out.append(f"{name} ALLOW")

    for t in sorted(quota):
        c, m, p, uc, um, up = quota[t]
        out.append(f"tenant {t} cpu={uc}/{c} mem={um}/{m} pods={up}/{p}")
    sys.stdout.write("\n".join(out) + "\n")


if __name__ == "__main__":
    main()
