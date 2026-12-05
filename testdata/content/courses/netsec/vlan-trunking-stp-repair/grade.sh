#!/usr/bin/env bash
set -euo pipefail
PREFIX="${1:?lab id required}"
FAILS=0
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; FAILS=$((FAILS+1)); }
ovs() { local n="$1"; shift; timeout 10 podman exec "$PREFIX-$n" "$@" 2>/dev/null || true; }
get() { local n="$1" ifc="$2" col="$3"; ovs "$n" ovs-vsctl --format=csv --no-headings "get port $ifc $col" | tr -d '[]' | tr ',' ' ' | xargs; }
rstp_root() { ovs "$1" ovs-appctl rstp/show br0 | awk '/^root:/ {print $2; exit}'; }
rstp_self() { ovs "$1" ovs-appctl rstp/show br0 | awk '/^br0:/ {print $2; exit}'; }

# --- obj-rstp-root: sw1 is root with priority 4096, all switches agree ---------
f0=$FAILS
roots=()
for n in sw1 sw2 sw3; do
  r=$(rstp_root "$n")
  if [ -z "$r" ]; then fail obj-rstp-root "$n: RSTP is not enabled on br0 (ovs-vsctl set bridge br0 rstp_enable=true)"; fi
  roots+=("${r:-none}")
done
if [ $FAILS -eq $f0 ]; then
  if [ "${roots[0]}" != "${roots[1]}" ] || [ "${roots[1]}" != "${roots[2]}" ]; then
    fail obj-rstp-root "switches disagree on the RSTP root (${roots[*]}) - topology split"
  else
    # FRR/OVS prints the 8-hex-digit bridge id: first 4 hex = priority (4096 = 1000)
    rootpri=$((16#${roots[0]:0:4}))
    if [ "$rootpri" -ne 4096 ]; then
      fail obj-rstp-root "RSTP root priority is $rootpri, expected 4096 (set other_config:rstp-priority=4096 on sw1)"
    elif [ "$(rstp_self sw1)" != "${roots[0]}" ]; then
      fail obj-rstp-root "sw1 is not the elected root (sw1 id $(rstp_self sw1) vs root ${roots[0]})"
    else
      pass obj-rstp-root
    fi
  fi
fi

# --- obj-native-vlan: every trunk port uses native VLAN 99, untagged ----------
f0=$FAILS
for n in sw1 sw2 sw3; do
  for ifc in eth1 eth2; do
    mode=$(get "$n" "$ifc" vlan_mode); tag=$(get "$n" "$ifc" tag)
    [ "$mode" = "native-untagged" ] || fail obj-native-vlan "$n $ifc vlan_mode='${mode:- }', expected native-untagged"
    [ "$tag" = "99" ] || fail obj-native-vlan "$n $ifc native tag='${tag:-0}', expected 99 (native VLAN mismatch)"
  done
done
[ $FAILS -eq $f0 ] && pass obj-native-vlan

# --- obj-vlan-trunks: VLANs 10, 20, 99 allowed on all trunks -----------------
f0=$FAILS
for n in sw1 sw2 sw3; do
  for ifc in eth1 eth2; do
    tr=" $(get "$n" "$ifc" trunks | xargs) "
    for v in 10 20 99; do
      [[ "$tr" == *" $v "* ]] || fail obj-vlan-trunks "$n $ifc trunks='$tr' missing VLAN $v"
    done
  done
done
[ $FAILS -eq $f0 ] && pass obj-vlan-trunks
[ "$FAILS" -eq 0 ]
