import sys


def solve(lines):
    s, n, g, m = map(int, lines[0].split())
    used = [False] * s
    for i in range(1, m + 1):
        a, b = map(int, lines[i].split())
        for x in range(a, b):
            if x < s:
                used[x] = True
    w = n + 2 * g
    for st in range(0, s - w + 1):
        if not any(used[st:st + w]):
            return f'start {st}\nend {st + w}'
    return 'blocked'


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
