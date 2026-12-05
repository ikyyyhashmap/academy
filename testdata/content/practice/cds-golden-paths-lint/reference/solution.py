
import sys
import re


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    # template: lines with {{ key }} placeholders until '---'
    tpl = []
    i = 1
    while i < len(lines) and lines[i] != '---':
        tpl.append(lines[i]); i += 1
    i += 1
    m = int(lines[i]); i += 1
    out = []
    for _ in range(m):
        name = lines[i]; i += 1
        kv = dict(x.split('=', 1) for x in lines[i].split()); i += 1
        escape = lines[i]; i += 1
        rendered = []
        bad = []
        for t in tpl:
            def sub(mm):
                k = mm.group(1)
                if k not in kv:
                    bad.append(f'undefined:{k}')
                    return mm.group(0)
                return kv[k]
            rendered.append(re.sub(r'\{\{\s*([a-z_]+)\s*\}\}', sub, t))
        if bad:
            out.append(f'{name} ERROR {" ".join(sorted(set(bad)))}')
            continue
        if escape != 'none':
            out.append(f'{name} RENDERED escape-hatch={escape} waiver=REQUIRED')
        else:
            out.append(f'{name} RENDERED')
        out.extend('  ' + r for r in rendered)
    print('\n'.join(out))


if __name__ == "__main__":
    main()
