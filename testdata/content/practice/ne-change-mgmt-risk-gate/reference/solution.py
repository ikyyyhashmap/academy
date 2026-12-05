import sys
import re


def parse_window(s):
    m = re.fullmatch(r'(Mon|Tue|Wed|Thu|Fri|Sat|Sun) (\d{2}):(\d{2})-(\d{2}):(\d{2})', s.strip())
    if not m:
        return None
    d, h1, m1, h2, m2 = m.groups()
    h1, m1, h2, m2 = int(h1), int(m1), int(h2), int(m2)
    if h1 > 23 or h2 > 23 or m1 > 59 or m2 > 59:
        return None
    s1, s2 = h1 * 60 + m1, h2 * 60 + m2
    if s2 <= s1:
        return None
    return (d, s1, s2)


def solve(lines):
    kv = {}
    for ln in lines:
        if ':' not in ln:
            continue
        k, v = ln.split(':', 1)
        kv[k] = v[1:] if v.startswith(' ') else v
    t = kv.get('title', '')
    if not (10 <= len(t) <= 80):
        return 'REJECT R01 title missing or not 10..80 chars'
    risk = kv.get('risk', '')
    if risk not in ('low', 'medium', 'high', 'critical'):
        return 'REJECT R02 risk must be low|medium|high|critical'
    w = parse_window(kv.get('window', ''))
    if not w:
        return 'REJECT R03 window must be DDD HH:MM-HH:MM with end after start'
    steps = len(re.findall(r'(?:^|\s)\d+\.\s', kv.get('rollback', '')))
    if steps < 2:
        return 'REJECT R04 rollback needs at least 2 numbered steps'
    devs = [x.strip() for x in kv.get('devices', '').split(',') if x.strip()]
    if not devs or not all(re.fullmatch(r'[a-z0-9-]+', d) for d in devs) or len(set(devs)) != len(devs):
        return 'REJECT R05 devices must be unique names'
    red = kv.get('redundancy', '')
    if red not in ('yes', 'no'):
        return 'REJECT R06 redundancy must be yes or no'
    if risk in ('high', 'critical') and red != 'yes':
        return 'REJECT R06 high/critical risk requires redundancy yes'
    appr = [x.strip() for x in kv.get('approval', '').split(',') if x.strip()]
    need = 2 if risk == 'critical' else 1
    if len(appr) < need:
        return f'REJECT R07 risk {risk} requires at least {need} approvers'
    mt = parse_window(kv.get('maintenance', ''))
    if not mt:
        return 'REJECT R08 maintenance window malformed'
    if not (mt[0] == w[0] and w[1] >= mt[1] and w[2] <= mt[2]):
        return 'REJECT R08 change window must fall inside maintenance window'
    return 'APPROVED\ndevices ' + ','.join(sorted(devs))


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
