#!/usr/bin/env python3
import sys


def main():
    data = sys.stdin.buffer.read().split()
    it = iter(data)
    n = int(next(it))
    ids, status, refs, reviewed = [], [], [], []
    for _ in range(n):
        rid = next(it).decode(); st = next(it).decode()
        rl = []
        tok = next(it).decode()
        while tok != ";":
            rl.append(tok)
            tok = next(it).decode()
        rv = int(next(it))
        ids.append(rid); status.append(st); refs.append(rl); reviewed.append(rv)

    index = {rid: i for i, rid in enumerate(ids)}
    VALID = {"proposed", "accepted", "deprecated", "superseded"}
    findings = []

    # TODO R1..R6 per record in input order

    # Graph: u -> v when u supersedes v (valid, non-self, v did not fail R1)
    adj = [[] for _ in range(n)]
    indeg = [0] * n
    # TODO build edges, detect cycles (SCC size > 1 -> R7 cycle), then Kahn with a heap

    sys.stdout.write("\n".join(findings) + "\n")
    # TODO final line: order=<ids...> or order=none


if __name__ == "__main__":
    main()
