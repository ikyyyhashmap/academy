import sys


def main():
    data = sys.stdin.read()
    lines = [l for l in data.splitlines() if l.strip()]
    # Group exceptions in a dict keyed by (policy, ns/name), then loop policies sorted, filtering resources by kind and fnmatch of namespace.
    # TODO: implement the solution and print the result
    pass


if __name__ == "__main__":
    main()
