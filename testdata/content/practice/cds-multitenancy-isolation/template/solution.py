import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Dict of namespaces, set of (src, dst) allows, simulate queries in order.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
