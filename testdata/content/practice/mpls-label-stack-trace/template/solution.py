import sys


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return

    entry_count = int(data[0])
    idx = 1
    for _ in range(entry_count):
        # TODO: parse lsr, in_label, op, out_label, next_hop into a table
        idx += 5

    # TODO: walk from start_lsr/start_label, print each swap or pop decision,
    # and stop on pop, no-route, or loop.
    lsr = data[idx].decode()
    label = int(data[idx + 1])
    print(f"{lsr} no-route {label}")


if __name__ == "__main__":
    solve()
