import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Collect deploy times, compute span and medians with sorting; count distinct referenced deploy ids.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
