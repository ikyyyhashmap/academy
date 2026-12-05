
def main():
    r, s, u = map(int, input().split())
    if s == 0 and u == 0:
        print('STUCK')
        return
    old, new = r, 0
    out = []
    while True:
        new += max(0, min(r - new, r + s - (old + new)))
        old -= max(0, min(old, (old + new) - (r - u)))
        out.append('%d %d' % (old, new))
        if old == 0 and new == r:
            break
    print('\n'.join(out))

if __name__ == '__main__':
    main()
