import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Use re.sub with a callback for each template line; collect undefined keys in a set.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
