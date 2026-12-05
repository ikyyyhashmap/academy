import re
import sys


def check_action(detail):
    ref = detail.rsplit('@', 1)[-1]
    return None if re.fullmatch(r'[0-9a-f]{40}', ref) else 'unpinned-action'


def check_image(detail):
    digest = detail.rsplit('@', 1)[-1]
    return None if re.fullmatch(r'sha256:[0-9a-f]{64}', digest) else 'undigested-image'


def check_script(detail):
    fetch = ('curl ' in detail) or ('wget ' in detail)
    shell = any(p in detail for p in ('| sh', '|sh', '| bash', '|bash'))
    if fetch and shell:
        return 'pipe-to-shell'
    if re.search(r'(^| )sudo( |$)', detail):
        return 'privileged-step'
    return None


def check_deploy(detail):
    env, sig = detail.split('|')
    if env == 'prod' and sig == 'unsigned':
        return 'unsigned-deploy'
    return None


CHECKS = {'action': check_action, 'image': check_image, 'script': check_script, 'deploy': check_deploy}


def main():
    lines = sys.stdin.read().splitlines()
    n = int(lines[0])
    blocked = False
    for line in lines[1:1 + n]:
        name, kind, detail = line.split('|', 2)
        reason = CHECKS[kind](detail)
        if reason:
            blocked = True
            print(f'FAIL {name} {reason}')
        else:
            print(f'PASS {name}')
    print('GATE block' if blocked else 'GATE allow')


if __name__ == "__main__":
    main()
