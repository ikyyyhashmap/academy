
import sys


def lower_median(xs):
    return sorted(xs)[(len(xs) - 1) // 2]


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n, m = map(int, lines[0].split())
    deps = [l.split() for l in lines[1:1 + n]]
    incs = [l.split() for l in lines[1 + n:1 + n + m]]
    deploys = {d[0]: (int(d[1]), int(d[2])) for d in deps}
    times = sorted(t[1] for t in deploys.values())
    span = times[-1] - times[0]
    if span == 0:
        span = 43200
    freq_tenths = (n * 43200 * 10 * 2 + span) // (span * 2)
    lead = lower_median([d - c for c, d in deploys.values()])
    failed = len({i[0] for i in incs if i[0] in deploys})
    pct = (failed * 100 * 2 + n) // (n * 2)
    if incs:
        mttr = lower_median([int(i[2]) - int(i[1]) for i in incs])
    else:
        mttr = 0
    if lead <= 60:
        cls = 'under-1-hour'
    elif lead <= 1440:
        cls = 'under-1-day'
    elif lead <= 10080:
        cls = 'under-1-week'
    else:
        cls = 'over-1-week'
    out = [f'deployment_frequency {freq_tenths // 10}.{freq_tenths % 10}/month',
           f'lead_time_median {lead}min',
           f'change_failure_rate {pct}%',
           f'mttr_median {mttr}min',
           f'lead_time_class {cls}']
    print('\n'.join(out))


if __name__ == "__main__":
    main()
