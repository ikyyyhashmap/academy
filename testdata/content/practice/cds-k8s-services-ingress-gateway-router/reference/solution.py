import sys

def host_match(pat, host):
    if pat == '*':
        return True
    if pat.startswith('*.'):
        suf = pat[2:]
        return host.endswith('.' + suf)
    return pat == host

def spec(pat):
    if pat == '*':
        return (0, 0)
    if pat.startswith('*.'):
        return (1, len(pat) - 2)
    return (2, 0)

def main():
    d = sys.stdin.read().split('\n')
    r = int(d[0])
    rules = []
    for i in range(1, r + 1):
        h, p, b = d[i].split()
        rules.append((h, p, b))
    q = int(d[r + 1])
    out = []
    for i in range(r + 2, r + 2 + q):
        host, path = d[i].split()
        best = None
        for idx, (h, p, b) in enumerate(rules):
            if not host_match(h, host):
                continue
            s = spec(h)
            if best is None or s > best[0]:
                best = (s, h)
        if best is None:
            out.append('NONE')
            continue
        hp = best[1]
        cand = None
        for idx, (h, p, b) in enumerate(rules):
            if h != hp:
                continue
            exact = (p == path)
            pref = (p == '/' or path.startswith(p + '/') or path == p)
            if not (exact or pref):
                continue
            key = (1 if exact else 0, len(p), -idx)
            if cand is None or key > cand[0]:
                cand = (key, b)
        out.append(cand[1] if cand else 'NONE')
    print('\n'.join(out))

if __name__ == '__main__':
    main()
