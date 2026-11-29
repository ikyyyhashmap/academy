import sys


def ip_to_int(addr: str) -> int:
    a, b, c, d = (int(part) for part in addr.split("."))
    return (a << 24) | (b << 16) | (c << 8) | d


class TrieNode:
    __slots__ = ("child", "hop")

    def __init__(self) -> None:
        self.child = [None, None]
        self.hop = None


def insert(root: TrieNode, network: int, length: int, next_hop: str) -> None:
    node = root
    for bit_index in range(31, 31 - length, -1):
        bit = (network >> bit_index) & 1
        if node.child[bit] is None:
            node.child[bit] = TrieNode()
        node = node.child[bit]
    if node.hop is None or next_hop < node.hop:
        node.hop = next_hop


def lookup(root: TrieNode, dest: int) -> str | None:
    node = root
    best = root.hop
    for bit_index in range(31, -1, -1):
        bit = (dest >> bit_index) & 1
        node = node.child[bit]
        if node is None:
            break
        if node.hop is not None:
            best = node.hop
    return best


def solve() -> None:
    data = sys.stdin.buffer.read().split()
    if not data:
        return

    route_count = int(data[0])
    query_count = int(data[1])
    root = TrieNode()
    idx = 2
    for _ in range(route_count):
        prefix, length = data[idx].decode().split("/")
        idx += 1
        next_hop = data[idx].decode()
        idx += 1
        insert(root, ip_to_int(prefix), int(length), next_hop)

    out = []
    for _ in range(query_count):
        hop = lookup(root, ip_to_int(data[idx].decode()))
        idx += 1
        out.append(hop if hop is not None else "DROP")

    sys.stdout.write("\n".join(out) + ("\n" if out else ""))


if __name__ == "__main__":
    solve()
