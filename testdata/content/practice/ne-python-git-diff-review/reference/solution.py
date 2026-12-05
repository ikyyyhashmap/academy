import sys


def solve(lines):
    files = []
    in_hunk = False
    for ln in lines:
        if ln.startswith('diff --git '):
            path = ln.split(' b/', 1)[1]
            files.append({'path': path, 'add': 0, 'rem': 0, 'kind': ''})
            in_hunk = False
        elif ln.startswith('--- '):
            if files and ln[4:] == '/dev/null':
                files[-1]['kind'] = 'new'
        elif ln.startswith('+++ '):
            if files and ln[4:] == '/dev/null':
                files[-1]['kind'] = 'deleted'
        elif ln.startswith('@@'):
            in_hunk = True
        elif in_hunk and files:
            if ln.startswith('+'):
                files[-1]['add'] += 1
            elif ln.startswith('-'):
                files[-1]['rem'] += 1
    out = []
    for f in files:
        out.append(f"{f['path']} +{f['add']} -{f['rem']}" + (f" {f['kind']}" if f['kind'] else ''))
    out.append(f"files {len(files)}")
    out.append(f"added {sum(f['add'] for f in files)}")
    out.append(f"removed {sum(f['rem'] for f in files)}")
    return '\n'.join(out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
