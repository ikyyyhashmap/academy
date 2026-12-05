
import sys


def tm(s):
    h, m = s.split(':')
    return int(h) * 60 + int(m)


def fm(x):
    return f'{x // 60:02d}:{x % 60:02d}'


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    ev = []
    for l in lines[1:1 + n]:
        t, src, msg = l.split(' ', 2)
        ev.append((tm(t), t, src, msg))
    k = int(lines[1 + n])
    actions = [l.split() for l in lines[2 + n:2 + n + k]]
    ev.sort(key=lambda e: e[0])
    def is_(e, w):
        return e[3].lower().startswith(w)
    alerts = [e for e in ev if is_(e, 'alert')]
    mitig = [e for e in ev if is_(e, 'mitigat')]
    changes = [e for e in ev if is_(e, 'change')]
    out = []
    if alerts:
        fa = alerts[0][0]
        contrib = [c for c in changes if 0 <= fa - c[0] <= 60]
        end = mitig[0][0] if mitig else ev[-1][0]
        out.append(f'detected_at {fm(fa)}')
        out.append(f'mitigated_at {fm(mitig[0][0]) if mitig else "never"}')
        out.append(f'impact_minutes {max(end - fa, 0)}')
        out.append(f'changes_before_alert {len(contrib)}')
        for c in contrib:
            out.append(f'SUSPECT {c[1]} {c[2]} {c[3].split(" ", 1)[1] if " " in c[3] else ""}'.rstrip())
    else:
        out += ['detected_at never', 'mitigated_at never', 'impact_minutes 0', 'changes_before_alert 0']
    open_items = [a for a in actions if a[3] != 'done']
    unowned = [a for a in actions if a[1] == '-']
    undated = [a for a in actions if a[2] == '-']
    blame = [a for a in actions if any(w in ' '.join(a[4:]).lower() for w in ('should have', 'careless', 'forgot'))]
    out.append(f'actions {len(actions)} open {len(open_items)} unowned {len(unowned)} undated {len(undated)}')
    out.append(f'blamey_action_items {len(blame)}')
    for a in blame:
        out.append(f'BLAME {a[0]}')
    print('\n'.join(out))


if __name__ == "__main__":
    main()
