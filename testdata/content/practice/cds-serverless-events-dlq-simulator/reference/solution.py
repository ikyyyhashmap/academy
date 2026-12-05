import sys
from collections import deque

def main():
    d = sys.stdin.read().split('\n')
    n, w, t, mr = map(int, d[0].split())
    msgs = []
    for i in range(n):
        parts = list(map(int, d[1 + i].split()))
        s, k = parts[0], parts[1]
        fails = set(parts[2:2 + k])
        msgs.append(dict(s=s, fails=fails, att=0))
    q = deque(range(n))
    workers = [None] * w   # (msg idx, remaining steps)
    done = dlq = busy = 0
    for step in range(t):
        for j in range(w):
            if workers[j] is not None:
                idx, rem = workers[j]
                rem -= 1
                busy += 1
                if rem == 0:
                    m = msgs[idx]
                    m['att'] += 1
                    if m['att'] in m['fails']:
                        if m['att'] >= mr:
                            dlq += 1
                        else:
                            q.append(idx)
                    else:
                        done += 1
                    workers[j] = None
                else:
                    workers[j] = (idx, rem)
        for j in range(w):
            if workers[j] is None and q:
                idx = q.popleft()
                workers[j] = (idx, msgs[idx]['s'])
    left = len(q) + sum(1 for x in workers if x is not None)
    print('DONE %d DLQ %d LEFT %d' % (done, dlq, left))
    print('STEPS %d' % busy)

if __name__ == '__main__':
    main()
