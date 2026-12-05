#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
sh() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" sh -c "$*" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }
OBJ=obj-recursive

# --- obj-recursive: R1 resolves its default route recursively through a /32
# host route that is only reachable via ISP-Primary, with a lower-preference
# (distance 2) direct backup.  Linux equivalent: a default route via an IP that
# is not on-link (resolved by another route) plus a backup with a higher metric.
if ! ping r1 172.30.1.2 | grep -q ' 0% packet loss'; then
  fail "$OBJ" "R1-Gateway cannot ping 172.30.1.2 (ISP link addressing down)"; exit 1
fi
# Probe/anchor host route: 10.20.1.2/32 must exist as its own route (RouterOS
# "scope=10 host route to the recursive target").
if ! sh r1 'ip -4 route show 10.20.1.2/32' | grep -qE '10\.20\.1\.2'; then
  fail "$OBJ" "R1-Gateway has no host route for the recursive target 10.20.1.2/32"
fi
# Primary default: must point at 10.20.1.2 (recursive: that IP is reached through
# the ISP link route, not on-link). A default 'via 172.30.1.2 dev eth1' is the
# non-recursive configuration and must NOT be the active best route.
best=$(sh r1 'ip -4 route show default' | awk 'NR==1{print}')
case "$best" in
  *"via 10.20.1.2"*) : ;;
  *) fail "$OBJ" "active default route is '${best:-none}', expected a recursive default via 10.20.1.2" ;;
esac
# Backup default with higher metric (RouterOS distance=2) via the direct link
# gateway must exist and carry a higher metric than the primary.
metric_of() { local ip="${1//./\\.}"; sh r1 'ip -4 route show default' | grep -E "via ${ip}( |$)" | head -1 | sed -nE 's/.*metric ([0-9]+).*/\1/p'; }
bk=$(metric_of 172.30.1.2)
[ -n "$bk" ] || fail "$OBJ" "no backup default route via 172.30.1.2 (RouterOS distance=2 / higher metric)"
pm=$(metric_of 10.20.1.2)
if [ -n "$bk" ] && [ -n "$pm" ] && [ "$bk" -le "$pm" ]; then
  fail "$OBJ" "backup default (metric $bk) is not less preferred than the recursive primary (metric $pm)"
fi
# The recursive target must be reachable through the ISP link, not on-link: the
# host route 10.20.1.2/32 itself resolves via 172.30.1.2.
sh r1 'ip route get 10.20.1.2' | grep -qE 'via 172\.30\.1\.2' || fail "$OBJ" "10.20.1.2 resolves on-link; it must be reached via 172.30.1.2 (recursive next hop)"
# FRR view: the recursive default must be installed in the RIB
if ! timeout 10 podman exec "$PREFIX-r1" vtysh -c 'show ip route 0.0.0.0/0' 2>/dev/null | grep -qE 'via 10\.20\.1\.2'; then
  fail "$OBJ" "FRR RIB on R1-Gateway has no default route via 10.20.1.2"
fi
# Data plane: traffic to a non-local destination uses the recursive path and works
if ! sh r1 'ip route get 10.20.9.9' | grep -qE 'via 10\.20\.1\.2'; then
  fail "$OBJ" "ip route get 10.20.9.9 does not resolve via 10.20.1.2"
elif ! ping r1 10.20.9.9 | grep -q ' 0% packet loss'; then
  fail "$OBJ" "R1-Gateway cannot reach 10.20.9.9 through the recursive default (ISP-Primary must own 10.20.9.9 and answer)"
fi
[ "$FAILS" -eq 0 ] && pass "$OBJ"
[ "$FAILS" -eq 0 ]
