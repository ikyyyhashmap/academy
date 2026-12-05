import sys
from datetime import datetime


def parse(ts):
    return datetime.strptime(ts, "%Y-%m-%dT%H:%M:%SZ")


def main():
    lines = [l for l in sys.stdin.read().splitlines() if l.strip()]
    n = int(lines[0])
    events = []
    for i in range(1, n + 1):
        ts, kind, actor = lines[i].split()
        events.append((parse(ts), i, ts, kind, actor))
    ordered = sorted(events, key=lambda e: (e[0], e[1]))
    first = {}
    for e in ordered:
        first.setdefault(e[3], e[0])
    mtta = int((first["ack"] - first["detect"]).total_seconds())
    mttr = int((first["resolve"] - first["detect"]).total_seconds())
    out = [f"MTTA {mtta}", f"MTTR {mttr}", f"EVENTS {n}"]
    for e in ordered:
        out.append(f"{e[2]} {e[3]} {e[4]}")
    print("\n".join(out))


if __name__ == "__main__":
    main()
