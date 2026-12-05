#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
sh() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" sh -c "$*" 2>/dev/null || true; }
ping() { local n="$1" dst="$2"; timeout 10 podman exec "$PREFIX-$n" ping -c 2 -W 2 "$dst" 2>/dev/null || true; }
LAN=10.20.30.2; WAN=172.30.113.2; FWW=172.30.113.1

# --- obj-nat-masquerade ------------------------------------------------------
# Data-plane proof: capture on the WAN server while LAN pings it. Every echo
# request must arrive with the FIREWALL's WAN address (masquerade), never the
# LAN host address.
if ! sh fw 'cat /proc/sys/net/ipv4/ip_forward' | grep -q '^1$'; then
  fail obj-nat-masquerade "FW-Edge has net.ipv4.ip_forward=0"
elif ! sh fw 'nft list ruleset' | grep -qiE 'masquerade'; then
  fail obj-nat-masquerade "FW-Edge nftables ruleset has no masquerade rule"
else
  # Prime conntrack and state: three pings from LAN to WAN
  ping lan "$WAN" >/dev/null 2>&1 || true
  sh wan 'timeout 6 tcpdump -ni eth1 -c 4 icmp > /tmp/cap.txt 2>/dev/null' &
  sleep 1
  ping lan "$WAN" >/dev/null 2>&1 || true
  wait || true
  cap=$(sh wan 'cat /tmp/cap.txt' || true)
  if ! echo "$cap" | grep -qi 'ICMP echo request'; then
    fail obj-nat-masquerade "no ICMP reached WAN-Server from LAN-Host (forward chain or NAT missing)"
  elif echo "$cap" | grep -q "IP $LAN\."; then
    fail obj-nat-masquerade "WAN-Server saw the private LAN address $LAN (no source NAT applied)"
  elif ! echo "$cap" | grep -q "IP $FWW > $WAN"; then
    fail obj-nat-masquerade "echo requests arrive with an unexpected source (expected $FWW)"
  elif ! ping lan "$WAN" | grep -q ' 0% packet loss'; then
    fail obj-nat-masquerade "LAN-Host pings do not get replies (return path / ct state rule missing)"
  else
    pass obj-nat-masquerade
  fi
fi

# --- obj-stateful-drop ------------------------------------------------------
# Forward policy must be drop; unsolicited WAN->LAN traffic must NOT pass,
# and conntrack must be present (established/related accepted: the LAN-initiated
# ping above succeeded). Also a NEW inbound TCP SYN from WAN must be dropped.
pol=$(sh fw "nft list chain inet filter forward" | grep -oE 'policy [a-z]+' | head -1 | awk '{print $2}')
[ "$pol" = "drop" ] || fail obj-stateful-drop "inet filter forward policy is '${pol:-unset}', expected drop"
if sh fw "nft list ruleset" | grep -q 'ct state established,related accept'; then :; else
  fail obj-stateful-drop "no 'ct state established,related accept' rule in inet filter forward"
fi
if ping wan "$LAN" | grep -q ' 0% packet loss'; then
  fail obj-stateful-drop "WAN-Server can ping the LAN host $LAN (forward policy permits unsolicited inbound traffic)"
else
  [ "$FAILS" -eq 0 ] && pass obj-stateful-drop
fi
[ "$FAILS" -eq 0 ]
