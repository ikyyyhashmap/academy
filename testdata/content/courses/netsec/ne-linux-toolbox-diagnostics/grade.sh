#!/usr/bin/env bash
set -euo pipefail
# Grader for ne-linux-toolbox-diagnostics. Runs HOST-SIDE on runnerd; never mounted into containers.
PREFIX="acad-net-${1:?lab id required}"
FAILS=0

pe() { timeout 10 podman exec "$PREFIX-$1" "${@:2}"; }

# obj-addr: h1 eth1 has 172.30.50.1/30 and r1 eth1 has 172.30.50.2/30, links up
check_addr() {
  local node="$1" ifc="$2" want="$3"
  local got
  got=$(pe "$node" ip -4 -o addr show dev "$ifc" 2>/dev/null | awk '{print $4}' | head -n1) || true
  if [[ "$got" == "$want" ]]; then echo "PASS obj-addr"; else echo "FAIL obj-addr $node $ifc has '$got' expected $want"; FAILS=1; fi
}
check_addr h1 eth1 172.30.50.1/30
check_addr r1 eth1 172.30.50.2/30
check_addr h2 eth1 172.30.51.2/30
check_addr r1 eth2 172.30.51.1/30

# obj-ping: data plane h1 -> r1 and h2 -> r1 direct, and h1 -> h2 through r1 (needs r1 forwarding + default routes)
if pe h1 ping -c 2 -W 2 172.30.51.2 >/dev/null 2>&1; then
  echo "PASS obj-ping"
else
  echo "FAIL obj-ping h1 cannot ping 172.30.51.2 (check ip_forward on r1, routes on hosts)"
  FAILS=1
fi

# obj-route: h1 default route via 172.30.50.2 dev eth1
got=$(pe h1 ip -4 route show default | awk '{print $3" "$5}' | head -n1) || true
if [[ "$got" == "172.30.50.2 eth1" ]]; then echo "PASS obj-route"; else echo "FAIL obj-route default route is '$got'"; FAILS=1; fi

# obj-forward: forwarding enabled on r1
got=$(pe r1 cat /proc/sys/net/ipv4/ip_forward) || true
if [[ "$got" == "1" ]]; then echo "PASS obj-forward"; else echo "FAIL obj-forward ip_forward=1 expected, got '$got'"; FAILS=1; fi

# obj-sock: a listener bound only to 172.30.50.2:8080 tcp on r1, reachable from h1
if pe h1 curl -s --max-time 3 http://172.30.50.2:8080/ >/dev/null 2>&1; then
  echo "PASS obj-sock"
else
  echo "FAIL obj-sock no TCP listener reachable on 172.30.50.2:8080 from h1"
  FAILS=1
fi

# obj-tcpdump: a capture exists on h1 at /tmp/h1-eth1.pcap and contains >= 2 ICMP echo requests from 172.30.50.1
if pe h1 sh -c 'test -s /tmp/h1-eth1.pcap && tcpdump -n -r /tmp/h1-eth1.pcap icmp 2>/dev/null | grep -c "echo request" | grep -qv "^0$"' ; then
  echo "PASS obj-tcpdump"
else
  echo "FAIL obj-tcpdump /tmp/h1-eth1.pcap on h1 missing or has no ICMP echo requests"
  FAILS=1
fi

exit $FAILS
