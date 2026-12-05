import heapq
import sys


def main():
    data = sys.stdin.read().split("\n")
    n, hours_per_month, months = map(int, data[0].split())
    items = []
    for i in range(1, n + 1):
        parts = data[i].split()
        name, hours = parts[0], int(parts[1])
        prereqs = parts[2].split(",") if len(parts) > 2 and parts[2] != "-" else []
        items.append((name, hours, prereqs))
    hours_of = {name: h for name, h, _ in items}
    prereqs_of = {name: pr for name, _, pr in items}
    indeg = {name: 0 for name, _, _ in items}
    dependents = {name: [] for name, _, _ in items}
    for name, _, prereqs in items:
        for p in prereqs:
            indeg[name] += 1
            dependents[p].append(name)
    heap = [name for name in indeg if indeg[name] == 0]
    heapq.heapify(heap)
    order = []
    while heap:
        cur = heapq.heappop(heap)
        order.append(cur)
        for d in dependents[cur]:
            indeg[d] -= 1
            if indeg[d] == 0:
                heapq.heappush(heap, d)
    if len(order) != n:
        print("INFEASIBLE CYCLE")
        return
    month_hours = [0] * months
    assigned = {}
    for name in order:
        earliest = 0
        for p in prereqs_of[name]:
            earliest = max(earliest, assigned[p] + 1)
        if hours_of[name] > hours_per_month:
            print(f"INFEASIBLE SCHEDULE {name}")
            return
        placed = False
        for m in range(earliest, months):
            if month_hours[m] + hours_of[name] <= hours_per_month:
                month_hours[m] += hours_of[name]
                assigned[name] = m
                placed = True
                break
        if not placed:
            print(f"INFEASIBLE SCHEDULE {name}")
            return
    for name in sorted(assigned):
        print(f"{name} M{assigned[name] + 1}")
    print("LAST M" + str(max(assigned.values()) + 1))


if __name__ == "__main__":
    main()
