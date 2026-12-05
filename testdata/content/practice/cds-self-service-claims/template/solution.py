import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Keep a dict of (team, kind) -> used cost; check before adding.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
