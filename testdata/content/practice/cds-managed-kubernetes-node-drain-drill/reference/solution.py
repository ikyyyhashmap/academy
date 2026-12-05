
import sys, math

def main():
    data = sys.stdin.read().split()
    n = int(data[0]); s = data[1]; b = int(data[2])
    mu = int(data[3])
    p = list(map(int, data[4:4 + n]))
    if s.endswith('%'):
        surge = math.ceil(n * int(s[:-1]) / 100)
    else:
        surge = int(s)
    surge = max(1, min(surge, n))
    free = [b] * surge
    old = list(p)
    limit = mu if mu > 0 else 1
    waves = []
    v2 = surge
    while old:
        remaining = []
        drained = 0
        for pods in old:
            if drained < limit and pods <= sum(free):
                left = pods
                for j in range(len(free)):
                    t = min(left, free[j])
                    free[j] -= t
                    left -= t
                    if left == 0:
                        break
                drained += 1
            else:
                remaining.append(pods)
        old = remaining
        free.extend([b] * drained)
        v2 += drained
        waves.append('%d %d' % (len(old), v2))
    print('SURGE %d' % surge)
    print('WAVES %d' % len(waves))
    print('\n'.join(waves))

if __name__ == '__main__':
    main()
