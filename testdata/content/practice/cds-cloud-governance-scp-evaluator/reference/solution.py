import sys, re, ipaddress

def pat_match(pat, s):
    rx = '^' + re.escape(pat).replace('\\*', '.*') + '$'
    return re.match(rx, s) is not None

def any_pat(pats, s):
    return any(pat_match(p, s) for p in pats)

def cond_ok(cond, ctx):
    # cond: 'c:Key=Op:v1,v2'
    body = cond[2:]
    key, rest = body.split('=', 1)
    op, vals = rest.split(':', 1)
    vals = vals.split(',')
    have = ctx.get(key)
    if op == 'StringEquals':
        return have is not None and have in vals
    if op == 'StringLike':
        return have is not None and any(pat_match(v, have) for v in vals)
    if op == 'IpAddress':
        if have is None:
            return False
        try:
            ip = ipaddress.ip_address(have)
        except ValueError:
            return False
        for v in vals:
            if ip in ipaddress.ip_network(v, strict=False):
                return True
        return False
    return False

def level_allows(stmts, action, resource, ctx):
    if not stmts:
        return True
    allowed = False
    for eff, aspec, rspec, cond in stmts:
        if aspec.startswith('a:'):
            a_ok = any_pat(aspec[2:].split(','), action)
        else:
            a_ok = not any_pat(aspec[3:].split(','), action)
        if rspec.startswith('r:'):
            r_ok = any_pat(rspec[2:].split(','), resource)
        else:
            r_ok = not any_pat(rspec[3:].split(','), resource)
        c_ok = cond_ok(cond, ctx) if cond else True
        if a_ok and r_ok and c_ok:
            if eff == 'Deny':
                return False
            allowed = True
    return allowed

def main():
    d = sys.stdin.read().split('\n')
    i = 0
    L = int(d[i]); i += 1
    levels = []
    for _ in range(L):
        i += 1  # level name (unused)
        s = int(d[i]); i += 1
        stmts = []
        for _ in range(s):
            parts = d[i].split(); i += 1
            eff, aspec, rspec = parts[0], parts[1], parts[2]
            cond = parts[3] if len(parts) > 3 else None
            stmts.append((eff, aspec, rspec, cond))
        levels.append(stmts)
    c = int(d[i]); i += 1
    ctx = {}
    for _ in range(c):
        k, v = d[i].split(); i += 1
        ctx[k] = v
    q = int(d[i]); i += 1
    out = []
    for _ in range(q):
        action, resource = d[i].split(); i += 1
        ok = all(level_allows(st, action, resource, ctx) for st in levels)
        out.append('ALLOW' if ok else 'DENY')
    print('\n'.join(out))

if __name__ == '__main__':
    main()
