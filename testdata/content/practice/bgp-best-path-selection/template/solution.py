import sys


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return

    path_count = int(data[0])
    idx = 1
    for _ in range(path_count):
        # TODO: parse weight, local_pref, as_path_len, origin, med, ebgp,
        # router_id, and neighbor_ip, then keep the best path index.
        idx += 8

    # TODO: print the zero-based index of the winning path
    print(-1)


if __name__ == "__main__":
    solve()
