
import sys


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    detect, sla, cadence = map(int, lines[0].split())
    ic = None
    ic_time = None
    ops = None
    sev = 0
    sev_declared = False
    mitigated = None
    resolved = None
    updates = []
    viol = []
    for l in lines[1:]:
        p = l.split()
        t = int(p[0])
        kind = p[1]
        if kind == 'ic':
            if ops == p[2]:
                viol.append(f'role_conflict {p[2]} at {t}')
            if ic_time is None:
                ic_time = t
                if t - detect > sla:
                    viol.append('ic_sla_breached')
            ic = p[2]
        elif kind == 'ops':
            if ic == p[2]:
                viol.append(f'role_conflict {p[2]} at {t}')
            ops = p[2]
        elif kind == 'sev':
            sev = max(sev, int(p[2]))
            if mitigated is not None:
                viol.append(f'severity_after_mitigation at {t}')
            sev_declared = True
        elif kind in ('update', 'comms'):
            if ic_time is None:
                viol.append(f'uncoordinated_{kind} at {t}')
            updates.append(t)
        elif kind == 'mitigated':
            if mitigated is None:
                mitigated = t
                if not sev_declared:
                    viol.append('severity_undeclared_at_mitigation')
        elif kind == 'resolved':
            if mitigated is None:
                viol.append('resolved_before_mitigation')
            if resolved is None:
                resolved = t
    end = mitigated if mitigated is not None else (updates[-1] if updates else detect)
    last = detect
    for t in updates:
        if mitigated is not None and t > mitigated:
            break
        if t - last > cadence:
            viol.append(f'cadence_gap at {t} gap {t - last}')
        last = t
    if mitigated is not None and (not updates or updates[0] > mitigated) and mitigated - detect > cadence:
        viol.append('no_update_before_mitigation')
    out = []
    out.append(f'time_to_ic {ic_time - detect if ic_time is not None else "MISSING"}')
    out.append(f'time_to_mitigation {mitigated - detect if mitigated is not None else "MISSING"}')
    out.append(f'severity {sev if sev_declared else "UNDECLARED"}')
    out.append(f'updates {len([u for u in updates if mitigated is None or u <= mitigated])}')
    gaps = []
    last = detect
    for t in updates:
        if mitigated is not None and t > mitigated:
            break
        gaps.append(t - last)
        last = t
    out.append(f'max_gap {max(gaps) if gaps else 0}')
    out.append(f'violations {len(viol)}')
    out += [f'- {v}' for v in viol]
    print('\n'.join(out))


if __name__ == "__main__":
    main()
