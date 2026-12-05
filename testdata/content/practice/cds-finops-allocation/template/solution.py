import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Aggregate billing lines into a dict keyed by (team, service) in one pass, then iterate teams in budget order.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
