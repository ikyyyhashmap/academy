#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
vx() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" vtysh -c "$1" 2>/dev/null || true; }
sh() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" sh -c "$*" 2>/dev/null || true; }
ping6() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -6 -c 2 -W 2 "$dst" 2>/dev/null || true; }
ping4() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }
# Need at least one REACHABLE/STALE (not FAILED/INCOMPLETE) global or link-local
# neighbor entry for the far end of each link.
neigh_ok() { sh "$1" "ip -6 neigh show dev $2" | grep -vE 'fe80::|ff02::' | grep -qE 'REACHABLE|STALE|DELAY|PROBE'; }

# --- obj-ndp-neighbors -------------------------------------------------------
if ! sh r1 "ip -6 addr show dev eth1" | grep -q '2001:db8:12::1/64'; then
  fail obj-ndp-neighbors "R1-Edge eth1 has no 2001:db8:12::1/64 address"
elif ! sh r2 "ip -6 addr show dev eth1" | grep -q '2001:db8:12::2/64'; then
  fail obj-ndp-neighbors "R2-Core eth1 has no 2001:db8:12::2/64 address"
elif ! sh r2 "ip -6 addr show dev eth2" | grep -q '2001:db8:20::1/64'; then
  fail obj-ndp-neighbors "R2-Core eth2 has no 2001:db8:20::1/64 address"
elif ! sh srv1 "ip -6 addr show dev eth1" | grep -q '2001:db8:20::10/64'; then
  fail obj-ndp-neighbors "SRV1 eth1 has no 2001:db8:20::10/64 address"
elif ! neigh_ok r1 eth1 || ! neigh_ok r2 eth1; then
  fail obj-ndp-neighbors "no resolved IPv6 neighbor on the R1-R2 transit link (link down, wrong prefix, or ICMPv6/NDP blocked)"
elif ! neigh_ok r2 eth2 || ! neigh_ok srv1 eth1; then
  fail obj-ndp-neighbors "no resolved IPv6 neighbor on the R2-SRV1 LAN link"
else
  pass obj-ndp-neighbors
fi

# --- obj-ospfv3-full ---------------------------------------------------------
state=$(vx r1 'show ipv6 ospf6 neighbor' | awk '$5 ~ /eth1/ {print $4; exit}')
case "$state" in
  Full*) pass obj-ospfv3-full ;;
  "")   fail obj-ospfv3-full "R1-Edge has no OSPFv3 neighbor on eth1 (ipv6 ospf6 area not configured / forwarding disabled)" ;;
  *)    fail obj-ospfv3-full "R1-Edge OSPFv3 neighbor stuck in state $state" ;;
esac
if ! vx r1 'show ipv6 route ospf6' | grep -qE '2001:db8:20::/64'; then
  fail obj-ospfv3-full "R1-Edge did not learn 2001:db8:20::/64 via OSPFv3"
elif [ "$FAILS" -eq 0 ]; then :; fi

# --- obj-dualstack-ping ------------------------------------------------------
if ! ping6 r1 2001:db8:20::10 | grep -q ' 0% packet loss'; then
  fail obj-dualstack-ping "R1-Edge cannot ping 2001:db8:20::10 (SRV1 default route via fe80/2001:db8:20::1 missing or R2 forwarding disabled)"
elif ! ping4 r1 172.30.20.2 | grep -q ' 0% packet loss'; then
  fail obj-dualstack-ping "R1-Edge cannot ping 172.30.20.2 over IPv4 (IPv4 still broken)"
else
  pass obj-dualstack-ping
fi
[ "$FAILS" -eq 0 ]
