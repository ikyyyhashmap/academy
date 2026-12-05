import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    tests = []
    for line in lines[1:1 + n]:
        name, plat, mins, techs = line.split('|')
        tests.append((name, plat, int(mins), [t for t in techs.split(',') if t]))
    targets = lines[n + 1].split('=', 1)[1].split(',')
    window = int(lines[n + 2])
    totals = {p: set() for p in targets}
    for name, plat, mins, techs in tests:
        if plat in totals:
            totals[plat].update(techs)
    covered = {p: set() for p in targets}
    used = 0
    order = sorted(tests, key=lambda t: (t[2], t[0]))
    for name, plat, mins, techs in order:
        if plat not in covered:
            continue
        new = [t for t in techs if t not in covered[plat]]
        if not new or used + mins > window:
            continue
        used += mins
        covered[plat].update(new)
        print(f'SCHEDULE {name} {plat} {",".join(new)}')
    for p in targets:
        print(f'COVERED {p} {len(covered[p])}/{len(totals[p])}')
    print(f'WINDOW-USED {used}')


if __name__ == "__main__":
    main()
