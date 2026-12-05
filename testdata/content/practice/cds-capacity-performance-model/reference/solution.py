
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    slo_p99, max_err = map(int, lines[0].split())
    k = int(lines[1])
    steps = [list(map(int, l.split())) for l in lines[2:2 + k]]
    servers, target = map(int, lines[2 + k].split())
    peak, growth, horizon = map(int, lines[3 + k].split())
    sat = 0
    for rps, p99, err in steps:
        if p99 > slo_p99 or err > max_err:
            break
        sat = rps
    out = [f'saturation_rps {sat}']
    if sat == 0:
        out += ['effective_capacity_rps 0', 'headroom_rps 0', 'weeks_to_saturation 0',
                'servers_needed unknown', 'verdict OVER_CAPACITY']
    else:
        eff = sat * target // 100
        out.append(f'effective_capacity_rps {eff}')
        out.append(f'headroom_rps {max(eff - peak, 0)}')
        if peak > eff:
            weeks = 0
        elif growth == 0:
            weeks = -1
        else:
            weeks = (eff - peak + growth - 1) // growth
        if weeks < 0 or weeks > horizon:
            out.append(f'weeks_to_saturation beyond-horizon')
            peak_h = peak + growth * horizon
        else:
            out.append(f'weeks_to_saturation {weeks}')
            peak_h = peak + growth * weeks
        needed = (peak_h * servers * 100 + sat * target - 1) // (sat * target)
        out.append(f'servers_needed {needed}')
        out.append('verdict OVER_CAPACITY' if peak > eff else 'verdict OK')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
