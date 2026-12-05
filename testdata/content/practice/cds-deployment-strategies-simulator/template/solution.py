import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Track (current index, passed flag) and process events in order; break on rollback.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
