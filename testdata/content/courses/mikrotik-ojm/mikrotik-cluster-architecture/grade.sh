#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
vx() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" vtysh -c "$1" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }

# --- obj-bgp-pe-ce: eBGP PE1 (AS 65000) <-> CE1 (AS 65010) Established ---------
# Session is built on the link addresses 172.30.3.1 / 172.30.3.2; CE1 tenant
# loopback 10.20.3.2/32 must be received by PE1 via BGP (not static).
s=$(vx pe1 'show bgp ipv4 summary' | awk '$1=="172.30.3.2" {print $NF; exit}')
if ! [[ "$s" =~ ^[0-9]+$ ]]; then
  fail obj-bgp-pe-ce "PE1-Transit eBGP session to 172.30.3.2 is '${s:-missing}' (expected Established)"
elif [[ "$(vx ce1 'show bgp ipv4 summary' | awk '$1=="172.30.3.1" {print $NF; exit}')" =~ ^[0-9]+$ ]]; then
  if vx pe1 'show bgp ipv4 summary' | awk '$1=="172.30.3.2"' | grep -q ' 65010 '; then
    pass obj-bgp-pe-ce
  else
    # remote AS column check (4th field is remote AS in 'show bgp ipv4 summary')
    remote_as=$(vx pe1 'show bgp ipv4 summary' | awk '$1=="172.30.3.2" {print $3; exit}')
    [ "$remote_as" = "65010" ] && pass obj-bgp-pe-ce || fail obj-bgp-pe-ce "PE1 sees remote AS '$remote_as', expected 65010"
  fi
else
  fail obj-bgp-pe-ce "CE1-TenantA has no Established session back to 172.30.3.1"
fi
# Data-plane proof: tenant loopback must be a BGP-learned route on PE1 and reachable
if ! vx pe1 'show ip route 10.20.3.2' | grep -qE '^B.*via 172\.30\.3\.2'; then
  fail obj-bgp-pe-ce "PE1-Transit has no BGP route to 10.20.3.2/32 via 172.30.3.2 (network statement on CE1 missing)"
elif ! ping pe1 10.20.3.2 | grep -q ' 0% packet loss'; then
  fail obj-bgp-pe-ce "PE1-Transit cannot ping 10.20.3.2 (CE1 loopback not configured)"
fi
[ "$FAILS" -eq 0 ]
