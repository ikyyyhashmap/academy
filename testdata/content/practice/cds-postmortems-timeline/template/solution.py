import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Convert HH:MM to minutes, sort, classify by first lower-cased word prefix, then compute windows.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
