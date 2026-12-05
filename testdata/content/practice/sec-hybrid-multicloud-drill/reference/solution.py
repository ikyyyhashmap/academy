import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    controls = lines[0].split('=', 1)[1].split(',')
    n = int(lines[1])
    accounts = []
    for line in lines[2:2 + n]:
        parts = line.split('|')
        name, provider = parts[0], parts[1]
        status = {}
        for kv in parts[2:]:
            k, v = kv.split('=')
            status[k] = v
        accounts.append((name, provider, status))
    for c in controls:
        ok = sum(1 for a in accounts if a[2].get(c) == 'yes')
        print(f'{c} {ok * 100 // n}%')
    compliant = 0
    for name, provider, status in sorted(accounts):
        missing = [c for c in controls if status.get(c) != 'yes']
        if missing:
            print(f'{name} {provider} {",".join(missing)}')
        else:
            compliant += 1
    print(f'COMPLIANT {compliant}')


if __name__ == "__main__":
    main()
