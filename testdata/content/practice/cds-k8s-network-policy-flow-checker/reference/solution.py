import sys, ipaddress

def labels(s):
    if s == '-':
        return {}
    out = {}
    for kv in s.split(','):
        k, v = kv.split('=')
        out[k] = v
    return out

def sel_match(sel, pod):
    for k, v in sel.items():
        if pod['labels'].get(k) != v:
            return False
    return True

def peer_match(entry, pod, pods_by_name):
    if entry == 'ANY':
        return True
    if entry.startswith('ipblock '):
        parts = entry.split()
        net = ipaddress.ip_network(parts[1])
        ip = ipaddress.ip_address(pod['ip'])
        if ip not in net:
            return False
        if len(parts) > 2 and parts[2] == 'except':
            for c in parts[3].split(','):
                if ip in ipaddress.ip_network(c):
                    return False
        return True
    # ns/<ns>/<labels>
    _, ns, lab = entry.split('/', 2)
    return pod['ns'] == ns and sel_match(labels(lab), pod)

DIRNAME = {'in': 'Ingress', 'out': 'Egress'}

def allowed_dir(pod, policies, direction, peer, port, pods_by_name):
    selecting = [p for p in policies if p['ns'] == pod['ns'] and sel_match(p['sel'], pod) and DIRNAME[direction] in p['types']]
    if not selecting:
        return True
    for p in selecting:
        for entry, ports in p['rules'][direction]:
            if ports is not None and port not in ports:
                continue
            if peer_match(entry, peer, pods_by_name):
                return True
    return False

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    n = int(d[i]); i += 1
    pods = {}
    for _ in range(n):
        name, ns, ip, lab = d[i].split(); i += 1
        pods[name] = dict(name=name, ns=ns, ip=ip, labels=labels(lab))
    pcount = int(d[i]); i += 1
    policies = []
    for _ in range(pcount):
        name, ns, sel, types = d[i].split(); i += 1
        pol = dict(name=name, ns=ns, sel=labels(sel) if sel != '-' else {}, types=set(types.split(',')), rules={'in': [], 'out': []})
        while i < len(d) and (d[i].startswith('in ') or d[i].startswith('out ')):
            toks = d[i].split()
            direction = 'in' if toks[0] == 'in' else 'out'
            entry = ' '.join(toks[1:-1])
            ports = None if toks[-1] == 'ANY' else set(int(x) for x in toks[-1].split(','))
            pol['rules'][direction].append((entry, ports))
            i += 1
        policies.append(pol)
    q = int(d[i]); i += 1
    out = []
    for _ in range(q):
        s, t, port = d[i].split(); i += 1
        port = int(port)
        src = pods[s]; dst = pods[t]
        e_ok = allowed_dir(src, policies, 'out', dst, port, pods)
        i_ok = allowed_dir(dst, policies, 'in', src, port, pods)
        out.append('ALLOW' if (e_ok and i_ok) else 'DENY')
    print('\n'.join(out))

if __name__ == '__main__':
    main()
