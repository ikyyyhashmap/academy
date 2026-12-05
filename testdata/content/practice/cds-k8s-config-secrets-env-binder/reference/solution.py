import sys

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    e = int(d[i]); i += 1
    env = {}
    order = []
    for _ in range(e):
        k, v = d[i].split('=', 1); i += 1
        if k not in env:
            order.append(k)
        env[k] = v
    f = int(d[i]); i += 1
    store = {}
    for _ in range(f):
        parts = d[i].split(); i += 1
        name = parts[0]
        prefix = parts[1] if len(parts) > 1 else ''
        m = int(d[i]); i += 1
        kv = {}
        for _ in range(m):
            k, v = d[i].split('=', 1); i += 1
            kv[k] = v
        store[name] = kv
        for k, v in kv.items():
            nk = prefix + k
            if nk not in env:
                env[nk] = v
                order.append(nk)
    r = int(d[i]); i += 1
    refs = []
    for _ in range(r):
        refs.append(d[i]); i += 1
    for ref in refs:
        key, rest = ref.split('<-', 1)
        src, field = rest.split('/', 1)
        if src not in store or field not in store[src]:
            print('INVALID %s' % key)
            return
        if key not in env:
            order.append(key)
        env[key] = store[src][field]
    keys = sorted(env)
    print('\n'.join('%s=%s' % (k, env[k]) for k in keys))
    print('COUNT %d' % len(keys))

if __name__ == '__main__':
    main()
