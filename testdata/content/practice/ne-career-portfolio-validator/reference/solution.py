import sys


def solve(lines):
    sections = {}
    order = []
    cur = None
    for ln in lines:
        if ln.startswith('## '):
            cur = ln[3:].strip().lower()
            if cur not in sections:
                sections[cur] = []
                order.append(cur)
            continue
        if cur is not None:
            sections[cur].append(ln)
    score = 0
    fails = []
    body = lambda name: sections.get(name, [])
    # Problem
    if len([l for l in body('problem') if l.strip()]) >= 2:
        score += 25
    else:
        fails.append('problem')
    # Topology
    tb = body('topology')
    has_code = sum(1 for l in tb if l.startswith('```')) >= 2
    has_table = any('|---' in l for l in tb)
    topo_kind = 'code' if has_code else ('table' if has_table else 'none')
    if topo_kind != 'none':
        score += 25
    else:
        fails.append('topology')
    # Verification
    vb = body('verification')
    cmds = sum(1 for l in vb if l.startswith('$ '))
    if cmds >= 1:
        score += 25
    else:
        fails.append('verification')
    # Design decisions
    db = body('design decisions')
    ok = any(l.startswith('- ') and 'because' in l.lower() for l in db)
    if ok:
        score += 25
    else:
        fails.append('design decisions')
    # References (optional)
    rb = body('references')
    if rb:
        bad = [l for l in rb if l.startswith('- ') and not ('http://' in l or 'https://' in l)]
        if bad:
            fails.append('references')
    score = min(score, 100)
    if fails:
        return f'FAIL {fails[0]}\nscore {score}'
    return f'PASS\ntopology {topo_kind}\ncommands {cmds}\nscore 100'


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
