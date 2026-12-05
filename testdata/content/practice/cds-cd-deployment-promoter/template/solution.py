import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Keep per-artifact state: sets of (env,test) passed, (env,approver) approved, and a boolean list of deployed environments.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
