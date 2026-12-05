import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    i = 0
    n = int(lines[i]); i += 1
    detected = set()
    for _ in range(n):
        rule, status, techs = lines[i].split('|'); i += 1
        if status == 'enabled':
            detected.update(t for t in techs.split(',') if t)
    m = int(lines[i]); i += 1
    data = set()
    for _ in range(m):
        source, techs = lines[i].split('|'); i += 1
        data.update(t for t in techs.split(',') if t)
    k = int(lines[i]); i += 1
    counts = {'DETECTED': 0, 'HUNT': 0, 'BLIND': 0}
    for _ in range(k):
        t = lines[i]; i += 1
        verdict = 'DETECTED' if t in detected else ('HUNT' if t in data else 'BLIND')
        counts[verdict] += 1
        print(f'{t} {verdict}')
    print(f"SUMMARY detected {counts['DETECTED']} hunt {counts['HUNT']} blind {counts['BLIND']}")


if __name__ == "__main__":
    main()
