#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
vx() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" vtysh -c "$1" 2>/dev/null || true; }
sh() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" sh -c "$*" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }
OBJ=obj-ospf-neighbor

# --- obj-ospf-neighbor: FULL adjacency with matching MTU, no passive, no filter
if ! ping r1 172.30.2.2 | grep -q ' 0% packet loss'; then
  fail "$OBJ" "R1-Branch cannot ping 172.30.2.2 (addressing / link down)"; exit 1
fi
if ! ping r2 172.30.2.1 | grep -q ' 0% packet loss'; then
  fail "$OBJ" "R2-Core cannot ping 172.30.2.1 (addressing / link down)"; exit 1
fi
for n in r1 r2; do
  peer=$([ "$n" = r1 ] && echo 2.2.2.2 || echo 1.1.1.1)
  state=$(vx "$n" 'show ip ospf neighbor' | awk -v p="$peer" '$1==p {print $3; exit}')
  case "$state" in
    Full*) : ;;
    "")   fail "$OBJ" "$n: no OSPF neighbor (check passive-interface, OSPF protocol 89 filter, hello/dead timers)"; exit 1 ;;
    *)    fail "$OBJ" "$n: neighbor stuck in $state (ExStart/ExStart ping-pong = MTU mismatch; Init = unicast filter)"; exit 1 ;;
  esac
  mtu=$(sh "$n" 'cat /sys/class/net/eth1/mtu')
  [ "$mtu" = "1500" ] || fail "$OBJ" "$n eth1 MTU is $mtu, must match 1500 on both sides"
done
# Data plane: both routers must carry each other's loopback via OSPF
vx r1 'show ip route ospf' | grep -qE '10\.20\.2\.2/32' || fail "$OBJ" "R1-Branch has no OSPF route to 10.20.2.2/32 (router-id/network statement missing on R2)"
vx r2 'show ip route ospf' | grep -qE '10\.20\.2\.1/32' || fail "$OBJ" "R2-Core has no OSPF route to 10.20.2.1/32 (router-id/network statement missing on R1)"
ping r1 10.20.2.2 | grep -q ' 0% packet loss' || fail "$OBJ" "R1-Branch cannot ping 10.20.2.2 end-to-end"
ping r2 10.20.2.1 | grep -q ' 0% packet loss' || fail "$OBJ" "R2-Core cannot ping 10.20.2.1 end-to-end"
[ "$FAILS" -eq 0 ] && pass "$OBJ"
[ "$FAILS" -eq 0 ]
