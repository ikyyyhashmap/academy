import bisect
import sys

def fnv1a_32(s: str) -> int:
    h = 2166136261
    for b in s.encode("utf-8"):
        h = ((h ^ b) * 16777619) & 0xFFFFFFFF
    return h

def solve():
    lines = [line.strip() for line in sys.stdin if line.strip()]
    if not lines:
        return
    v = int(lines[0])
    q = int(lines[1])
    ring = []  # sorted list of (hash, node_id)
    active_nodes = set()
    out = []
    for line in lines[2:2 + q]:
        parts = line.split(maxsplit=1)
        op = parts[0]
        arg = parts[1]
        if op == "ADD":
            if arg not in active_nodes:
                active_nodes.add(arg)
                for i in range(v):
                    bisect.insort(ring, (fnv1a_32(f"{arg}#{i}"), arg))
        elif op == "REMOVE":
            if arg in active_nodes:
                active_nodes.remove(arg)
                ring = [(h, n) for h, n in ring if n != arg]
        elif op == "GET":
            if not ring:
                out.append("NONE")
            else:
                kh = fnv1a_32(arg)
                idx = bisect.bisect_left(ring, (kh, ""))
                if idx == len(ring):
                    idx = 0
                out.append(ring[idx][1])
    sys.stdout.write("\n".join(out) + "\n")

if __name__ == "__main__":
    solve()
