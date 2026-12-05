def main():
    import sys
    d = sys.stdin.read().split('\n')
    D = int(d[0])
    price = list(map(int, d[1].split()))
    mind = list(map(int, d[2].split()))
    thr = list(map(int, d[3].split()))
    n = int(d[4])
    cost = [0, 0, 0, 0]
    for i in range(n):
        size, w, dl = map(int, d[5 + i].split())
        cls = 0
        entered = w
        days_in = 0
        day = w
        while day <= dl:
            cost[cls] += price[cls] * size
            days_in += 1
            day += 1
            nxt = cls + 1
            if nxt < 4 and thr[cls] != -1 and days_in >= thr[cls] and day <= dl:
                if days_in < mind[cls]:
                    cost[cls] += (mind[cls] - days_in) * price[cls] * size
                cls = nxt
                entered = day
                days_in = 0
        if days_in < mind[cls]:
            cost[cls] += (mind[cls] - days_in) * price[cls] * size
    print('\n'.join('%s %d' % (nm, c) for nm, c in zip(['STANDARD', 'IA', 'GLACIER', 'DEEP'], cost)))
    print('TOTAL %d' % sum(cost))

if __name__ == '__main__':
    main()
