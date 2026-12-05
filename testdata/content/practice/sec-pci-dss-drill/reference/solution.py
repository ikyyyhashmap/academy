import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    touch = {}
    segmented = {}
    adj = {}
    names = []
    for line in lines[1:1 + n]:
        name, pan, seg, peers = line.split('|')
        names.append(name)
        touch[name] = pan == 'touch'
        segmented[name] = seg == 'yes'
        adj.setdefault(name, set())
        if peers != '-':
            for p in peers.split(','):
                adj[name].add(p)
                adj.setdefault(p, set()).add(name)
    scope = {nm for nm in names if touch[nm]}
    changed = True
    while changed:
        changed = False
        for nm in names:
            if nm in scope or segmented[nm]:
                continue
            if any(p in scope for p in adj[nm]):
                scope.add(nm)
                changed = True
    for nm in sorted(scope):
        print(f'IN-SCOPE {nm}')
    print(f'COUNT {len(scope)}')


if __name__ == "__main__":
    main()
