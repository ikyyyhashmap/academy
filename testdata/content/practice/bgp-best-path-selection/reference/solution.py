import sys

ORIGIN_RANK = {"igp": 0, "egp": 1, "incomplete": 2}


def ip_key(addr: str) -> tuple[int, int, int, int]:
    return tuple(int(part) for part in addr.split("."))


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return
    count = int(data[0])
    best_key = None
    best_index = -1
    idx = 1
    for i in range(count):
        weight = int(data[idx])
        local_pref = int(data[idx + 1])
        as_path_len = int(data[idx + 2])
        origin = data[idx + 3].decode().lower()
        med = int(data[idx + 4])
        ebgp = int(data[idx + 5])
        router_id = data[idx + 6].decode()
        neighbor_ip = data[idx + 7].decode()
        idx += 8

        key = (
            -weight,
            -local_pref,
            as_path_len,
            ORIGIN_RANK[origin],
            med,
            -ebgp,
            ip_key(router_id),
            ip_key(neighbor_ip),
            i,
        )
        if best_key is None or key < best_key:
            best_key = key
            best_index = i

    print(best_index)


if __name__ == "__main__":
    solve()
