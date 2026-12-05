import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Parse both snapshots into dicts keyed by resource name, then diff them key by key, skipping ignored keys.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
