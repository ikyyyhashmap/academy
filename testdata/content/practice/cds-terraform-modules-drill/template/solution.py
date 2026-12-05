import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Build a dependency graph from inputs whose source module really exports the output, then run a heap-based topological sort.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
