#!/usr/bin/env bash
set -euo pipefail
# Grader for ne-lab-setup-bringup. Runs HOST-SIDE on runnerd; never mounted into containers.
PREFIX="acad-net-${1:?lab id required}"
FAILS=0

pe() { timeout 10 podman exec "$PREFIX-$1" "${@:2}"; }

# obj-addr: point-to-point addresses from the topology table
chk_addr() {
  local node="$1" ifc="$2" want="$3" got
  got=$(pe "$node" ip -4 -o addr show dev "$ifc" 2>/dev/null | awk '{print $4}' | head -n1) || true
  if [[ "$got" == "$want" ]]; then echo "PASS obj-addr"; else echo "FAIL obj-addr $node $ifc has '$got' expected $want"; FAILS=1; fi
}
chk_addr r1 eth1 172.30.60.1/30
chk_addr r2 eth1 172.30.60.2/30
chk_addr r1 lo 10.20.61.1/32
chk_addr r2 lo 10.20.61.2/32

# obj-static: r1 and r2 have static routes to the other loopback (connected subnets cannot reach /32 loopbacks)
got=$(pe r1 ip -4 route show 10.20.61.2 | head -n1) || true
if [[ "$got" == *"via 172.30.60.2"* ]]; then echo "PASS obj-static"; else echo "FAIL obj-static r1 route to 10.20.61.2 is '$got'"; FAILS=1; fi
got=$(pe r2 ip -4 route show 10.20.61.1 | head -n1) || true
if [[ "$got" == *"via 172.30.60.1"* ]]; then echo "PASS obj-static"; else echo "FAIL obj-static r2 route to 10.20.61.1 is '$got'"; FAILS=1; fi

# obj-dataplane: ping loopback to loopback both ways (proves routes + forwarding)
if pe r1 ping -c 2 -W 2 10.20.61.2 >/dev/null 2>&1; then echo "PASS obj-dataplane"; else
  echo "FAIL obj-dataplane r1 cannot ping 10.20.61.2"; FAILS=1; fi
if pe r2 ping -c 2 -W 2 10.20.61.1 >/dev/null 2>&1; then echo "PASS obj-dataplane"; else
  echo "FAIL obj-dataplane r2 cannot ping 10.20.61.1"; FAILS=1; fi

# obj-loopback: both loopbacks exist with /32 and the link mtu is 1500 on r1 eth1
got=$(pe r1 ip -o link show eth1 | grep -o 'mtu [0-9]*' | awk '{print $2}') || true
if [[ "$got" == "1500" ]]; then echo "PASS obj-loopback"; else echo "FAIL obj-loopback r1 eth1 mtu is '$got' (expected 1500)"; FAILS=1; fi

# obj-hostname: nodes carry their lab hostnames (reproducible-lab hygiene)
for n in r1 r2; do
  got=$(pe "$n" hostname) || true
  if [[ "$got" == "$n" ]]; then echo "PASS obj-hostname"; else echo "FAIL obj-hostname $n hostname is '$got'"; FAILS=1; fi
done

exit $FAILS
