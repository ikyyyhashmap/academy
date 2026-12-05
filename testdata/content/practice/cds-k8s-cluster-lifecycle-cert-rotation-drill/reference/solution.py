import sys

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    c = int(d[i]); i += 1
    cert = {}
    order = []
    for _ in range(c):
        name, nb, na, kind = d[i].split(); i += 1
        cert[name] = dict(nb=int(nb), na=int(na), ca=(kind == 'ca'))
        order.append(name)
    renew_day = {}
    e = int(d[i]); i += 1
    out = []
    def issuer(name):
        if name == 'ca' or name == 'etcd-ca':
            return None
        if name.startswith('etcd-') and 'etcd-ca' in cert:
            return 'etcd-ca'
        return 'ca'
    for _ in range(e):
        parts = d[i].split(); i += 1
        if parts[0] == 'rotate':
            day = int(parts[1])
            for name in order:
                x = cert[name]
                if not x['ca'] and x['na'] > day:
                    x['nb'] = day
                    x['na'] = day + 365
        elif parts[0] == 'renewca':
            day = int(parts[1])
            for name in order:
                x = cert[name]
                if x['ca'] and x['na'] > day:
                    x['na'] = day + 3650
                    renew_day[name] = day
        else:
            day = int(parts[1]); name = parts[2]
            if name not in cert:
                out.append('MISSING')
                continue
            x = cert[name]
            if day >= x['na']:
                out.append('EXPIRED')
                continue
            iss = issuer(name)
            if iss and renew_day.get(iss, -1) > x['nb']:
                out.append('STALE')
                continue
            out.append('VALID %d' % (x['na'] - day))
    print('\n'.join(out))

if __name__ == '__main__':
    main()
