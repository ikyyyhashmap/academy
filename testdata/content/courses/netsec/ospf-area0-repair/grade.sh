#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
OBJ_NEIGHBOR="obj-ospf-full"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
vx() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" vtysh -c "$1" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }

# Objective obj-ospf-full: both routers show a FULL OSPFv2 adjacency on Area 0
# (not just one side) and the learned routes are installed in the FIB.
if ! ping r1 172.30.12.2 | grep -q ' 0% packet loss'; then
  fail "$OBJ_NEIGHBOR" "R1-Edge cannot ping 172.30.12.2 (eth1 addressing/link down)"
  exit 1
fi
if ! ping r2 172.30.12.1 | grep -q ' 0% packet loss'; then
  fail "$OBJ_NEIGHBOR" "R2-Core cannot ping 172.30.12.1 (eth1 addressing/link down)"
  exit 1
fi
for n in r1 r2; do
  state=$(vx "$n" 'show ip ospf neighbor' | awk '$NF ~ /^eth1/ {print $3; exit}')
  case "$state" in
    Full*) : ;;
    "") fail "$OBJ_NEIGHBOR" "$n has no OSPF neighbor on eth1 (passive-interface still set or hello mismatch)"; exit 1 ;;
    *)  fail "$OBJ_NEIGHBOR" "$n neighbor stuck in state $state (MTU/auth/area mismatch)"; exit 1 ;;
  esac
  area=$(vx "$n" 'show ip ospf interface eth1' | sed -nE 's/.*Area ([0-9.]+).*/\1/p' | head -1)
  [ "$area" = "0.0.0.0" ] || { fail "$OBJ_NEIGHBOR" "$n eth1 is in area $area, expected 0.0.0.0"; exit 1; }
done
# R2 must have learned the 10.20.1.0/24 LAN behind R1 via OSPF and it must be in the FIB
if ! vx r2 'show ip route ospf' | grep -qE '^O[>*]+ 10\.20\.1\.(0/24|1/32)'; then
  fail "$OBJ_NEIGHBOR" "R2-Core has no OSPF route to 10.20.1.0/24 (network statement for the LAN missing on R1)"; exit 1
fi
if ! ping r2 10.20.1.1 | grep -q ' 0% packet loss'; then
  fail "$OBJ_NEIGHBOR" "R2-Core cannot ping 10.20.1.1 end-to-end (forwarding or LAN addressing)"; exit 1
fi
pass "$OBJ_NEIGHBOR"
[ "$FAILS" -eq 0 ]
