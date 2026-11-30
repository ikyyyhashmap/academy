import ipaddress
import sys

def solve():
    lines = [line.strip() for line in sys.stdin if line.strip()]
    if not lines:
        return
    idx = 0
    r = int(lines[idx]); idx += 1
    rules = []
    for _ in range(r):
        action, cidr, port = lines[idx].split(); idx += 1
        rules.append((action, ipaddress.ip_network(cidr, strict=False), port))
    p = int(lines[idx]); idx += 1
    out = []
    for _ in range(p):
        ip_str, port = lines[idx].split(); idx += 1
        ip = ipaddress.ip_address(ip_str)
        decision = "DENY"
        for action, net, rport in rules:
            if ip in net and (rport == "*" or rport == port):
                decision = action
                break
        out.append(decision)
    sys.stdout.write("\n".join(out) + "\n")

if __name__ == "__main__":
    solve()
