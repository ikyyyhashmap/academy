import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Compile each policy into (kind, image globs, rule pairs); per request, filter policies by kind, then fnmatch image, then any attribute equal to a rule pair.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
