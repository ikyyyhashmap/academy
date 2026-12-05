import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Depth and dangling reach can be returned by the same memoised DFS.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
