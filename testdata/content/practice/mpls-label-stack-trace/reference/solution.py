import sys


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return
    n = int(data[0])
    table = {}
    idx = 1
    for _ in range(n):
        lsr = data[idx].decode()
        in_label = int(data[idx + 1])
        op = data[idx + 2].decode()
        out_label = data[idx + 3].decode()
        next_hop = data[idx + 4].decode()
        idx += 5
        table[(lsr, in_label)] = (op, out_label, next_hop)

    lsr = data[idx].decode()
    label = int(data[idx + 1])

    seen = set()
    out = []
    while True:
        if (lsr, label) in seen:
            out.append(f"{lsr} loop {label}")
            break
        seen.add((lsr, label))

        entry = table.get((lsr, label))
        if entry is None:
            out.append(f"{lsr} no-route {label}")
            break

        op, out_label, next_hop = entry
        if op == "pop":
            out.append(f"{lsr} pop {label} deliver {next_hop}")
            break

        out.append(f"{lsr} swap {label}->{out_label} next {next_hop}")
        lsr = next_hop
        label = int(out_label)

    sys.stdout.write("\n".join(out) + ("\n" if out else ""))


if __name__ == "__main__":
    solve()
