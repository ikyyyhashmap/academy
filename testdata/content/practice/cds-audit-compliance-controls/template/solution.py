import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Store evidence day lists per control while scanning; filter by the final retention/today at the end.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
