import sys, json

def merge(base, over, keypaths, path):
    if isinstance(base, dict) and isinstance(over, dict):
        out = dict(base)
        for k, v in over.items():
            if k in base:
                out[k] = merge(base[k], v, keypaths, path + [k])
            else:
                out[k] = v
        return out
    if isinstance(base, list) and isinstance(over, list) and '.'.join(path) in keypaths:
        mk = keypaths['.'.join(path)]
        out = [dict(x) if isinstance(x, dict) else x for x in base]
        for oe in over:
            if not isinstance(oe, dict) or mk not in oe:
                out.append(oe)
                continue
            found = False
            for idx, be in enumerate(out):
                if isinstance(be, dict) and be.get(mk) == oe[mk]:
                    out[idx] = merge(be, oe, keypaths, path + [str(idx)])
                    found = True
                    break
            if not found:
                out.append(oe)
        return out
    return over

def main():
    d = sys.stdin.read().split('\n')
    m = int(d[0])
    keypaths = {}
    for i in range(1, m + 1):
        p, k = d[i].rsplit(':', 1)
        keypaths[p] = k
    base = json.loads(d[m + 1])
    o = int(d[m + 2])
    cur = base
    for i in range(m + 3, m + 3 + o):
        cur = merge(cur, json.loads(d[i]), keypaths, [])
    print(json.dumps(cur, sort_keys=True, separators=(',', ':')))

if __name__ == '__main__':
    main()
