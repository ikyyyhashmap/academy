import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    controls = []
    for line in lines[1:1 + n]:
        cid, iso, soc2, status = line.split('|')
        crits = [] if soc2 == '-' else soc2.split(',')
        controls.append((cid, iso == 'yes', crits, status))
    gaps = sorted((cid, st) for cid, iso, _, st in controls if iso and st != 'implemented')
    for cid, st in gaps:
        print(f'SOA-GAP {cid} {st}')
    all_crits = sorted({c for _, _, crits, _ in controls for c in crits})
    covered = {c for _, _, crits, st in controls if st == 'implemented' for c in crits}
    for c in all_crits:
        if c not in covered:
            print(f'TSC-GAP {c}')
    applicable = [c for c in controls if c[1]]
    impl_iso = sum(1 for c in applicable if c[3] == 'implemented')
    iso_pct = 100 if not applicable else impl_iso * 100 // len(applicable)
    print(f'ISO-COVERAGE {iso_pct}%')
    soc = [c for c in controls if c[2]]
    impl_soc = sum(1 for c in soc if c[3] == 'implemented')
    soc_pct = 100 if not soc else impl_soc * 100 // len(soc)
    print(f'SOC2-COVERAGE {soc_pct}%')


if __name__ == "__main__":
    main()
