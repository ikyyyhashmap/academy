import sys

def modes(s):
    return set(s.split('+'))

def labels(s):
    if s == '-':
        return {}
    out = {}
    for kv in s.split(','):
        k, v = kv.split('=')
        out[k] = v
    return out

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    v = int(d[i]); i += 1
    pvs = []
    for _ in range(v):
        name, cls, cap, m, lab = d[i].split(); i += 1
        pvs.append(dict(name=name, cls=cls, cap=int(cap), modes=modes(m), labels=labels(lab), mode='Filesystem'))
    c = int(d[i]); i += 1
    classes = {}
    for _ in range(c):
        name, prov, bm = d[i].split(); i += 1
        classes[name] = (prov, bm)
    p = int(d[i]); i += 1
    free = {x['name']: True for x in pvs}
    pvs_sorted = sorted(pvs, key=lambda x: (x['cap'], x['name']))
    out = []
    for _ in range(p):
        name, cls, req, m, vm, sel = d[i].split(); i += 1
        req_i = int(req)
        want = modes(m)
        sel_l = labels(sel)
        chosen = None
        for x in pvs_sorted:
            if not free[x['name']]:
                continue
            if x['cls'] != cls:
                continue
            if x['cap'] < req_i:
                continue
            if not want <= x['modes']:
                continue
            if vm != 'Filesystem':
                continue
            ok = True
            for k, val in sel_l.items():
                if x['labels'].get(k) != val:
                    ok = False
            if not ok:
                continue
            chosen = x['name']
            break
        if chosen:
            free[chosen] = False
            out.append('BOUND ' + chosen)
            continue
        if cls in classes and classes[cls][0] != '-':
            if classes[cls][1] == 'Immediate':
                out.append('BOUND pvc-' + name)
            else:
                out.append('PENDING')
        else:
            out.append('PENDING')
    print('\n'.join(out))

if __name__ == '__main__':
    main()
