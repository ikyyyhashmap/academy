import sys

def parse_taints(s):
    if s == '-':
        return []
    return s.split(',')

def parse_tol(s):
    if s == '-':
        return []
    return s.split(',')

def tolerates(tols, taint):
    # taint key=value:Effect
    kv, effect = taint.rsplit(':', 1)
    if '=' in kv:
        key, val = kv.split('=', 1)
    else:
        key, val = kv, None
    for t in tols:
        if ':' in t:
            tkv, te = t.rsplit(':', 1)
            if te != effect:
                continue
            if '=' in tkv:
                k, v = tkv.split('=', 1)
                if k == key and v == val:
                    return True
            else:
                if tkv == key:
                    return True
        else:
            if t == key:
                return True
    return False

def main():
    d = sys.stdin.read().split('\n')
    n = int(d[0])
    nodes = []
    for i in range(1, n + 1):
        name, cpu, mem, t = d[i].split()
        nodes.append(dict(name=name, cpu=int(cpu), mem=int(mem), taints=parse_taints(t)))
    p = int(d[n + 1])
    placed = {}   # node -> set of anti labels
    for x in nodes:
        placed[x['name']] = set()
    out = []
    for i in range(n + 2, n + 2 + p):
        name, cpu, mem, tol, anti = d[i].split()
        cpu = int(cpu); mem = int(mem)
        tols = parse_tol(tol)
        best = None
        for x in nodes:
            if x['cpu'] < cpu or x['mem'] < mem:
                continue
            if any(not tolerates(tols, t) for t in x['taints']):
                continue
            if anti != '-' and anti in placed[x['name']]:
                continue
            s = ((1 - cpu / x['cpu']) + (1 - mem / x['mem'])) / 2 * 100
            key = (s, [-ord(c) for c in x['name']])
            if best is None or key > best[0]:
                best = (key, x)
        if best is None:
            out.append(name + ' PENDING')
        else:
            x = best[1]
            x['cpu'] -= cpu
            x['mem'] -= mem
            if anti != '-':
                placed[x['name']].add(anti)
            out.append(name + ' ' + x['name'])
    print('\n'.join(out))

if __name__ == '__main__':
    main()
