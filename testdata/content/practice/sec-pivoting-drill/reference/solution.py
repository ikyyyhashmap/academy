import sys
import heapq


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    edges = []
    for line in lines[1:1 + m]:
        a, b, lat, bw = line.split()
        edges.append((a, b, int(lat), int(bw)))
    s, t, b = lines[m + 1].split()
    b = int(b)
    adj = {}
    for a, bb, lat, bw in edges:
        if bw >= b and a != bb:
            adj.setdefault(a, []).append((bb, lat, bw))
    best = {s: (0, (s,), 10 ** 9)}
    heap = [(0, (s,), s)]
    while heap:
        lat, path, node = heapq.heappop(heap)
        if best.get(node, (None,))[0] != lat or best[node][1] != path:
            continue
        for nxt, w, bw in adj.get(node, []):
            cand = (lat + w, path + (nxt,), min(best[node][2], bw))
            cur = best.get(nxt)
            if cur is None or (cand[0], cand[1]) < (cur[0], cur[1]):
                best[nxt] = cand
                heapq.heappush(heap, (cand[0], cand[1], nxt))
    if t not in best:
        print('LATENCY unreachable')
        print('PATH -')
        print('BOTTLENECK -')
        print('HOPS 0')
        return
    lat, path, bw = best[t]
    print(f'LATENCY {lat}')
    print('PATH ' + ' '.join(path))
    print(f'BOTTLENECK {bw}')
    print(f'HOPS {len(path) - 1}')


if __name__ == "__main__":
    main()
