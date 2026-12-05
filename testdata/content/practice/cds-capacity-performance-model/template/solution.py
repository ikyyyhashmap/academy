import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Scan the ramp until the first breach to find S, then do integer arithmetic for the forecast and ceiling division.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
