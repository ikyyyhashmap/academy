
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    q = {}
    for tok in lines[0].split():
        k, v = tok.split('=')
        q[k] = int(v)
    now = int(lines[1])
    n = int(lines[2])
    claims = []
    for l in lines[3:3 + n]:
        p = l.split()
        cid, team, kind, cost, ttl, created = p[0], p[1], p[2], int(p[3]), int(p[4]), int(p[5])
        claims.append((cid, team, kind, cost, ttl, created))
    # budget accounting: claims alive at `now` count against quota; expired TTL frees quota
    used = {}
    out = []
    for cid, team, kind, cost, ttl, created in claims:
        alive = created + ttl > now
        if not alive:
            out.append(f'{cid} EXPIRED')
            continue
        key = f'{team}:{kind}'
        cur = used.get(key, 0) + cost
        if cur > q.get(kind, 0):
            out.append(f'{cid} DENIED quota {kind} limit {q.get(kind, 0)} used {used.get(key, 0)}')
            continue
        used[key] = cur
        out.append(f'{cid} PROVISIONED expires_at {created + ttl}')
    for key in sorted(used):
        team, kind = key.split(':')
        out.append(f'USAGE {team} {kind} {used[key]}/{q.get(kind, 0)}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
