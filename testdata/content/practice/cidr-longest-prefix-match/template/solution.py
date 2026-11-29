import sys


def ip_to_int(addr: str) -> int:
    a, b, c, d = (int(part) for part in addr.split("."))
    return (a << 24) | (b << 16) | (c << 8) | d


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return

    route_count = int(data[0])
    query_count = int(data[1])
    routes = []
    idx = 2
    for _ in range(route_count):
        # TODO: parse "<network>/<prefix_len> <next_hop>"
        idx += 2

    out = []
    for _ in range(query_count):
        # TODO: longest-prefix match, then print the next hop or DROP
        idx += 1
    sys.stdout.write("\n".join(out) + ("\n" if out else ""))


if __name__ == "__main__":
    solve()
