import sys


def ceil_div(a, b):
    return -(-a // b)


def fmt(n):
    units = ["B", "KB", "MB", "GB", "TB", "PB"]
    i = 0
    while n >= 1000 and i < len(units) - 1:
        n //= 1000
        i += 1
    return f"{n}{units[i]}"


def main():
    d = sys.stdin.read().split()
    p = 0

    def nxt():
        nonlocal p
        v = int(d[p])
        p += 1
        return v

    mau = nxt()          # monthly active users
    urls_per_user = nxt()  # new URLs per user per month
    reads_ratio = nxt()  # reads per write
    record_bytes = nxt()
    cache_mb = nxt()     # cache budget in MB
    shards = nxt()       # candidate shard counts
    shard_options = [nxt() for _ in range(shards)]
    days = 30

    writes_month = mau * urls_per_user
    reads_month = writes_month * reads_ratio
    write_qps = ceil_div(writes_month, days * 24 * 3600)
    read_qps = ceil_div(reads_month, days * 24 * 3600)
    peak_w = write_qps * 2
    peak_r = read_qps * 2
    storage_month = writes_month * record_bytes
    cache_budget = cache_mb * 1_000_000
    per_key = record_bytes
    keys_cacheable = cache_budget // per_key
    # shard: smallest option whose per-shard write qps (peak) <= 1000
    chosen = None
    for s in sorted(shard_options):
        if ceil_div(peak_w, s) <= 1000:
            chosen = s
            break
    out = [
        f"WritesPerMonth {writes_month}",
        f"ReadsPerMonth {reads_month}",
        f"WriteQPS {write_qps}",
        f"ReadQPS {read_qps}",
        f"PeakWriteQPS {peak_w}",
        f"PeakReadQPS {peak_r}",
        f"StoragePerMonth {fmt(storage_month)}",
        f"CacheKeys {keys_cacheable}",
        f"Shards {chosen if chosen is not None else -1}",
    ]
    print("\n".join(out))


if __name__ == "__main__":
    main()
