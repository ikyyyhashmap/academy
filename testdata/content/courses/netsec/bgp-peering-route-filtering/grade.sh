#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
vx() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" vtysh -c "$1" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }
# Established = numeric prefix count in the last column, not Idle/Connect/Active
est() { vx "$1" 'show bgp ipv4 summary' | awk -v ip="$2" '$1==ip {print $NF; exit}'; }
remote_as() { vx "$1" 'show bgp ipv4 summary' | awk -v ip="$2" '$1==ip {print $3; exit}'; }

# --- obj-ebgp-established ---------------------------------------------------
ok=1
s=$(est r1 172.30.12.2); [[ "$s" =~ ^[0-9]+$ ]] || { fail obj-ebgp-established "R1-Customer session to 172.30.12.2 is '$s' (ASN/neighbor mismatch)"; ok=0; }
s=$(est r2 172.30.12.1); [[ "$s" =~ ^[0-9]+$ ]] || { fail obj-ebgp-established "R2-ISP session to 172.30.12.1 is '$s'"; ok=0; }
s=$(est r2 172.30.23.2); [[ "$s" =~ ^[0-9]+$ ]] || { fail obj-ebgp-established "R2-ISP session to 172.30.23.2 is '$s'"; ok=0; }
s=$(est r3 172.30.23.1); [[ "$s" =~ ^[0-9]+$ ]] || { fail obj-ebgp-established "R3-Peer session to 172.30.23.1 is '$s'"; ok=0; }
# Sessions must be with the RIGHT autonomous systems
[ "$(remote_as r1 172.30.12.2)" = "65002" ] || { fail obj-ebgp-established "R1-Customer peer 172.30.12.2 is AS '$(remote_as r1 172.30.12.2)', expected 65002"; ok=0; }
[ "$(remote_as r2 172.30.12.1)" = "65001" ] || { fail obj-ebgp-established "R2-ISP peer 172.30.12.1 is AS '$(remote_as r2 172.30.12.1)', expected 65001"; ok=0; }
[ "$(remote_as r2 172.30.23.2)" = "65003" ] || { fail obj-ebgp-established "R2-ISP peer 172.30.23.2 is AS '$(remote_as r2 172.30.23.2)', expected 65003"; ok=0; }
[ "$(remote_as r3 172.30.23.1)" = "65002" ] || { fail obj-ebgp-established "R3-Peer peer 172.30.23.1 is AS '$(remote_as r3 172.30.23.1)', expected 65002"; ok=0; }
[ $ok -eq 1 ] && pass obj-ebgp-established

# --- obj-prefix-filtering ----------------------------------------------------
# R2-ISP must have accepted 198.51.100.0/24 from R3 and rejected the
# unauthorised 10.300.0.0/24; R1 must only see 198.51.100.0/24 (no transit leak
# of 10.300.0.0/24), and R2 must not re-advertise R1's 10.100.1.0/24 to R3.
if [[ "$(est r2 172.30.23.2)" =~ ^[0-9]+$ ]] && vx r2 'show ip bgp 198.51.100.0/24' | grep -qE '198\.51\.100\.0/24'; then :; else fail obj-prefix-filtering "R2-ISP has not accepted 198.51.100.0/24 from R3-Peer"; ok=0; fi
if vx r2 'show ip bgp 10.300.0.0/24' | grep -qE '(^|[ >*])10\.300\.0\.0/24'; then
  fail obj-prefix-filtering "R2-ISP accepted the unauthorised 10.300.0.0/24 (inbound prefix-list missing)"; ok=0
fi
if vx r1 'show ip bgp 10.300.0.0/24' | grep -qE '(^|[ >*])10\.300\.0\.0/24'; then
  fail obj-prefix-filtering "R1-Customer received 10.300.0.0/24 (R2-ISP leaks filtered prefixes)"; ok=0
fi
if vx r3 'show ip bgp 10.100.1.0/24' | grep -qE '(^|[ >*])10\.100\.1\.0/24'; then
  fail obj-prefix-filtering "R3-Peer received 10.100.1.0/24 (R1-Customer is being used as transit / R2 outbound filter missing)"; ok=0
fi
[ $ok -eq 1 ] && pass obj-prefix-filtering

# --- obj-end-to-end-reachability --------------------------------------------
# 198.51.100.1 lives on R3-Peer; R1 must reach it using the BGP-learned path.
if ! ping r3 198.51.100.1 | grep -q ' 0% packet loss'; then
  fail obj-end-to-end-reachability "198.51.100.1 is not local to R3-Peer (advertise it from a loopback and set it up)"
elif ! vx r1 'show ip route 198.51.100.1' | grep -qE '^B.*via 172\.30\.12\.2'; then
  fail obj-end-to-end-reachability "R1-Customer has no BGP route to 198.51.100.0/24 via 172.30.12.2"
elif ! ping r1 198.51.100.1 | grep -q ' 0% packet loss'; then
  fail obj-end-to-end-reachability "R1-Customer cannot ping 198.51.100.1 (forwarding / return route missing)"
else
  pass obj-end-to-end-reachability
fi
[ "$FAILS" -eq 0 ]
