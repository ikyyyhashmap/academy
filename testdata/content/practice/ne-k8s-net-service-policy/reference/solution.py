import sys
import ipaddress


def parse_kv(tokens):
    d = {}
    for t in tokens:
        k, v = t.split('=', 1)
        d[k] = v
    return d


def solve(lines):
    it = iter(lines)
    pods, ns_labels, svcs, pols = {}, {}, {}, []
    conns = []
    while True:
        try:
            head = next(it)
        except StopIteration:
            break
        if not head.strip():
            continue
        parts = head.split()
        kind, cnt = parts[0], int(parts[1])
        if kind == 'PODS':
            for _ in range(cnt):
                p = next(it).split()
                pods[p[0]] = {'ns': p[1], 'ip': p[2], 'labels': parse_kv(p[3:])}
        elif kind == 'NS':
            for _ in range(cnt):
                p = next(it).split()
                ns_labels[p[0]] = parse_kv(p[1:])
        elif kind == 'SVC':
            for _ in range(cnt):
                p = next(it).split()
                i = 3
                sel = {}
                if p[2] != 'sel:0':
                    k = int(p[2].split(':')[1])
                    sel = parse_kv(p[i:i + k]); i += k
                ends = []
                if p[i] != 'end:0':
                    e = int(p[i].split(':')[1]); i += 1
                    ends = p[i:i + e]
                svcs[(p[0], p[1])] = {'sel': sel, 'end': ends}
        elif kind == 'POL':
            for _ in range(cnt):
                p = next(it).split()
                k = int(p[0].split(':')[1])
                sel = parse_kv(p[1:1 + k]); i = 1 + k
                nt = int(p[i].split(':')[1]); i += 1
                types = set(p[i:i + nt]); i += nt
                nr = int(p[i].split(':')[1]); i += 1
                rules = []
                for _ in range(nr):
                    r = next(it).split()
                    d = r[0]
                    np_ = int(r[1])
                    j = 2
                    peers = []
                    for _ in range(np_):
                        kind, kk = r[j].split(':'); j += 1
                        kk = int(kk)
                        if kind == 'pod':
                            terms = parse_kv(r[j:j + kk]); j += kk
                            nsel = {}
                            if r[j].startswith('ns:') and r[j] != 'ns:0':
                                kn = int(r[j].split(':')[1]); j += 1
                                nsel = parse_kv(r[j:j + kn]); j += kn
                            elif r[j] == 'ns:0':
                                j += 1
                            peers.append(('pod', terms, nsel))
                        elif kind == 'ip':
                            cidr = ipaddress.ip_network(r[j]); j += 1
                            exc = []
                            if j < len(r) and r[j].startswith('except:'):
                                ke = int(r[j].split(':')[1]); j += 1
                                exc = [ipaddress.ip_network(x) for x in r[j:j + ke]]; j += ke
                            peers.append(('ip', cidr, exc))
                    ports = []
                    if j < len(r) and r[j].startswith('ports:'):
                        npt = int(r[j].split(':')[1]); j += 1
                        for pp in r[j:j + npt]:
                            a, b = pp.split('/')
                            ports.append((int(a), b))
                    rules.append({'dir': d, 'peers': peers, 'ports': ports})
                pols.append({'sel': sel, 'types': types, 'rules': rules})
        elif kind == 'CONN':
            for _ in range(cnt):
                conns.append(next(it).split())

    def sel_match(sel, labels):
        return all(labels.get(k) == v for k, v in sel.items())

    def pod_peer_match(pod, peer):
        _, terms, nsel = peer
        if not all(pod['labels'].get(k) == v for k, v in terms.items()):
            return False
        return all(ns_labels.get(pod['ns'], {}).get(k) == v for k, v in nsel.items())

    def ip_peer_match(pod, peer):
        _, cidr, exc = peer
        ip = ipaddress.ip_address(pod['ip'])
        return ip in cidr and not any(ip in x for x in exc)

    def port_match(rule, port, proto):
        return not rule['ports'] or (port, proto) in rule['ports']

    def allowed(pod, direction, other, port, proto):
        relevant = [p for p in pols if direction in p['types'] and sel_match(p['sel'], pod['labels'])]
        if not relevant:
            return True
        for p in relevant:
            for r in p['rules']:
                if {'from': 'Ingress', 'to': 'Egress'}.get(r['dir']) != direction or not port_match(r, port, proto):
                    continue
                for peer in r['peers']:
                    if peer[0] == 'pod' and other is not None and pod_peer_match(other, peer):
                        return True
                    if peer[0] == 'ip' and other is not None and ip_peer_match(other, peer):
                        return True
        return False

    out = []
    for src, dst, port, proto in conns:
        port = int(port)
        s = pods[src]
        if (dst, s['ns']) in svcs:
            sv = svcs[(dst, s['ns'])]
            if not sv['end']:
                out.append(f'{dst} no-endpoint')
                continue
            dst = sv['end'][0]
        elif dst not in pods:
            out.append(f'{dst} no-endpoint')
            continue
        d = pods[dst]
        ing = allowed(d, 'Ingress', s, port, proto)
        eg = allowed(s, 'Egress', d, port, proto)
        if ing and eg:
            out.append(f'{dst} allow')
        elif not ing:
            out.append(f'{dst} deny (ingress)')
        else:
            out.append(f'{dst} deny (egress)')
    return '\n'.join(out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
