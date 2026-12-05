# Linux Network Diagnostics With iproute2, ss, curl & tcpdump

## Objectives
- Configure addresses, link state and routes on Linux hosts with `ip` so that H1 reaches H2 through R1.
- Enable IPv4 forwarding on a Linux router and prove it with a cross-link ping.
- Bind a TCP listener to a specific address, confirm it with `ss`, and capture the proof with `tcpdump`.

## Scenario
Two Linux hosts sit on separate point-to-point links to a Linux box acting as a router. Nothing is
configured: no addresses, no routes, no forwarding. You are the engineer on shift; a ticket says
"H1 cannot reach the telemetry service on H2". Bring the path up, expose a small HTTP endpoint on the
gateway, and capture the evidence a network engineer would attach to the ticket.

## Topology
| Node | Role | Interface | IP Address | Notes |
|---|---|---|---|---|
| h1 | Client (alpine-net) | eth1 | 172.30.50.1/30 | default route via 172.30.50.2 |
| r1 | Gateway (frr-lab) | eth1 | 172.30.50.2/30 | towards h1 |
| r1 | Gateway (frr-lab) | eth2 | 172.30.51.1/30 | towards h2 |
| h2 | Server (alpine-net) | eth1 | 172.30.51.2/30 | default route via 172.30.51.1 |

Links: `l1` h1:eth1 <-> r1:eth1 (172.30.50.0/30), `l2` h2:eth1 <-> r1:eth2 (172.30.51.0/30).
`eth0` is the lab management interface; leave it alone.

## Tasks
1. **Addresses.** On every node set the link up and assign the address from the table:
   `ip link set eth1 up && ip addr add 172.30.50.1/30 dev eth1` (adapt per node). On r1 do the same for eth2.
2. **Routes.** On h1: `ip route add default via 172.30.50.2 dev eth1`. On h2:
   `ip route add default via 172.30.51.1 dev eth1`. r1 is directly connected to both subnets; it needs no
   extra route for this lab.
3. **Forwarding.** On r1 enable IPv4 forwarding for the running system: `sysctl -w net.ipv4.ip_forward=1`
   (or `echo 1 > /proc/sys/net/ipv4/ip_forward`). Without it r1 answers pings on its own addresses but
   silently drops anything addressed to h2.
4. **Listener.** On r1 start a tiny HTTP server bound to the h1-facing address only:
   `python3 -m http.server 8080 --bind 172.30.50.2 >/dev/null 2>&1 &`. If the image lacks python3, use
   `while true; do printf 'HTTP/1.0 200 OK\r\n\r\nok\n' | nc -l -s 172.30.50.2 -p 8080; done &`.
   Confirm with `ss -ltnp` that the socket is in LISTEN on `172.30.50.2:8080`, not `0.0.0.0`.
5. **Capture.** On h1 run `tcpdump -i eth1 -n icmp -w /tmp/h1-eth1.pcap &`, then from the same node
   `ping -c 3 172.30.51.2`. Read it back with `tcpdump -n -r /tmp/h1-eth1.pcap` and count the echo requests.
   Leave the file in place; the grader reads it.

## Verification
Run these before pressing Check Results:
- `ip -4 -o addr show dev eth1` on h1 prints `172.30.50.1/30`; the same on r1 eth1/eth2 and h2 eth1
  match the table.
- `ping -c 3 172.30.51.2` from h1 gets `3 received`. If it times out, check `cat /proc/sys/net/ipv4/ip_forward`
  on r1 (must be `1`) and `ip route get 172.30.51.2` on h1 (must say `via 172.30.50.2 dev eth1`).
- `ss -ltn` on r1 lists `172.30.50.2:8080`. From h1, `curl -s http://172.30.50.2:8080/` returns a directory
  listing (or `ok` with the nc variant).
- `tcpdump -n -r /tmp/h1-eth1.pcap icmp` on h1 shows at least one `echo request` line.

## Common Failure Modes
- Address assigned but link left down: `ip addr` shows the address with `NO-CARRIER`/state DOWN; ping fails
  with `Network unreachable`. Always `ip link set ethX up`.
- Forwarding not enabled on r1: h1 pings r1's eth2 address fine but `172.30.51.2` times out; `tcpdump -i eth2`
  on r1 shows the echo request arrive with no reply leaving. `sysctl net.ipv4.ip_forward` prints `0`.
- Listener bound to `0.0.0.0` or to the wrong address: `ss -ltn` shows the bind, but a bind to `127.0.0.1`
  is unreachable from h1 (connection refused). Bind exactly to `172.30.50.2`.
- tcpdump written to a different path or written as ASCII (`-w` omitted): the grader needs a pcap file at
  `/tmp/h1-eth1.pcap`, so use `-w`.
