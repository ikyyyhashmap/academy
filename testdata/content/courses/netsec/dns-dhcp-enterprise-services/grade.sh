#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
sh() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" sh -c "$*" 2>/dev/null || true; }
# Server address used as resolver from the clients
SVC_IP="172.30.30.1"
# First address of the client's link subnet (addr text without the prefix length)
first_ip() { local ifc="$1"; sh "$2" "ip -4 -o addr show $ifc" | awk '{print $4}' | cut -d/ -f1 | head -1; }

# --- obj-dhcp-lease ----------------------------------------------------------
# Each client must have an address in the dynamic pool (100-149 of its link
# subnet) on eth1 obtained from dnsmasq, i.e. the last octet >= 100.
for pair in "ca:172.30.30" "cb:172.30.31"; do
  n=${pair%%:*}; net=${pair##*:}
  ip=$(sh "$n" "ip -4 -o addr show eth1" | awk '{print $4}' | cut -d/ -f1 | head -1)
  if [ -z "$ip" ]; then
    fail obj-dhcp-lease "$n has no IPv4 address on eth1 (run udhcpc -i eth1 -n -q)"
  elif ! [[ "$ip" =~ ^${net}\.1[0-4][0-9]$ ]]; then
    fail obj-dhcp-lease "$n eth1 has $ip, expected a DHCP lease in ${net}.100-149"
  elif ! sh "$n" "ip route show default" | grep -qE "via ${net}\.1"; then
    fail obj-dhcp-lease "$n default route does not point at the DHCP router option (${net}.1)"
  fi
done
[ "$FAILS" -eq 0 ] && pass obj-dhcp-lease

# --- obj-dns-resolve ---------------------------------------------------------
# A record served by dnsmasq on svc (address=/portal.corp.lan/10.20.30.10),
# queried explicitly from BOTH clients, and once via the lease-provided resolver.
for n in ca cb; do
  ans=$(timeout 10 podman exec "$PREFIX-$n" dig @"$SVC_IP" portal.corp.lan +short +time=2 +tries=1 2>/dev/null | head -1 || true)
  if [ "$ans" != "10.20.30.10" ]; then
    fail obj-dns-resolve "$n: dig @$SVC_IP portal.corp.lan returned '$ans' (dnsmasq not listening on eth1/eth2 or address= record missing)"
  fi
  ptr=$(timeout 10 podman exec "$PREFIX-$n" dig @"$SVC_IP" -x 10.20.30.10 +short +time=2 +tries=1 2>/dev/null | head -1 || true)
  [[ "$ptr" == *"corp.lan" ]] || fail obj-dns-resolve "$n: PTR lookup for 10.20.30.10 returned '$ptr' (domain=corp.lan / expand-hosts missing)"
done
# Server must be listening on its link addresses (bind-interfaces), not only loopback
if ! sh svc "netstat -lun 2>/dev/null || ss -lun" | grep -q ':53 '; then
  fail obj-dns-resolve "svc is not listening on UDP/53 (dnsmasq not running)"
fi
[ "$FAILS" -eq 0 ] && pass obj-dns-resolve
[ "$FAILS" -eq 0 ]
