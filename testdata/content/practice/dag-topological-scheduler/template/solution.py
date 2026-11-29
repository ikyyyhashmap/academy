import sys

def solve() -> None:
    lines = [line.strip() for line in sys.stdin if line.strip()]
    if not lines:
        return
    # TODO: Implement Kahn's algorithm with min-heap
    pass

if __name__ == "__main__":
    solve()
