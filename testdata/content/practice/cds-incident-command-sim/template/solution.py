import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Scan events once keeping current ic/ops/sev/mitigated state and a violations list, then compute update gaps in a second pass.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
