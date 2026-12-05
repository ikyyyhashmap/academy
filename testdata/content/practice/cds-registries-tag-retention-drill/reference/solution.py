
import sys
from collections import defaultdict

def main():
    data = sys.stdin.read().split()
    n, k = int(data[0]), int(data[1])
    latest = {}
    immutable = set()
    for i in range(n):
        repo, digest, tag, imm = data[2 + 4 * i: 6 + 4 * i]
        latest[(repo, digest)] = i
        if imm == '1':
            immutable.add((repo, digest))
    by_repo = defaultdict(list)
    for key, idx in latest.items():
        by_repo[key[0]].append((idx, key[1], key in immutable))
    deleted = []
    kept = 0
    for repo, items in by_repo.items():
        items.sort(reverse=True)
        rank = 0
        for idx, digest, imm in items:
            if imm:
                kept += 1
            else:
                rank += 1
                if rank > k:
                    deleted.append(digest)
                else:
                    kept += 1
    deleted.sort()
    out = ['DELETE ' + d for d in deleted] + ['KEPT %d' % kept]
    print('\n'.join(out))

if __name__ == '__main__':
    main()
