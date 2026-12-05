#!/usr/bin/env bash
# Host-side grader for cds-capstone-architecture-lab. Verifies configured outcome only.
set -euo pipefail
PREFIX="acad-net-${1:?lab id required}"
STATUS=0

# sh_in <node> <shell-cmd> -> prints stdout (empty on failure), never aborts the grader
sh_in() { timeout 10 podman exec "$PREFIX-$1" sh -c "$2" 2>/dev/null || true; }
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1 $2"; STATUS=1; }

# --- obj-bgp-sessions: Edge-Core is Established with both region gateways ---------
summ=$(sh_in edge "vtysh -c 'show bgp summary'")
ok_a=1; ok_b=1
grep -F '172.30.31.2' <<<"$summ" | grep -q 'Established' || ok_a=0
grep -F '172.30.32.2' <<<"$summ" | grep -q 'Established' || ok_b=0
if [ "$ok_a" = 1 ] && [ "$ok_b" = 1 ]; then pass obj-bgp-sessions; else
  fail obj-bgp-sessions "Edge-Core must be BGP Established with 172.30.31.2 and 172.30.32.2 (got: $(tr -s ' \n' ' ' <<<"$summ"))"
fi

# --- obj-anycast-primary: best route to the service prefix goes via Region A -----
rt=$(sh_in edge "vtysh -c 'show ip route 10.20.10.10'")
if grep -F 'via 172.30.31.2' <<<"$rt" | grep -q 'dev eth1'; then
  pass obj-anycast-primary
else
  fail obj-anycast-primary "Edge-Core must route 10.20.10.0/24 via 172.30.31.2 on eth1 (got: $(tr -s ' \n' ' ' <<<"$rt"))"
fi

# --- obj-anycast-standby: Region B also advertises the prefix (valid best + paths) -
paths=$(sh_in edge "vtysh -c 'show bgp ipv4 unicast 10.20.10.0/24'")
if grep -F '172.30.32.2' <<<"$paths" | grep -Eq 'valid|best'; then
  pass obj-anycast-standby
else
  fail obj-anycast-standby "Edge-Core must hold a valid BGP path for 10.20.10.0/24 from 172.30.32.2 (got: $(tr -s ' \n' ' ' <<<"$paths"))"
fi

# --- obj-residency: Region A's gateway must not hold, nor forward to, Region B ---
rt_a=$(sh_in rea "vtysh -c 'show ip route 10.20.20.10'")
if grep -F '10.20.20.0/24' <<<"$rt_a" >/dev/null; then
  fail obj-residency "Region-A-GW still has a route to 10.20.20.0/24 (inbound prefix filter missing)"
else
  loss=$(sh_in pca "ping -c 2 -W 2 10.20.20.10" | grep -o '[0-9]*% packet loss')
  if [ "$loss" = "100% packet loss" ]; then
    pass obj-residency
  else
    fail obj-residency "RegionA-App must not reach 10.20.20.10 (got loss='${loss}')"
  fi
fi

# --- obj-dataplane: anycast, standby app and return path ------------------------
if sh_in edge "ping -c 2 -W 2 10.20.10.10" | grep -q ' 0% packet loss'; then
  if sh_in edge "ping -c 2 -W 2 10.20.20.10" | grep -q ' 0% packet loss'; then
    if sh_in pca "ping -c 2 -W 2 10.20.0.1" | grep -q ' 0% packet loss'; then
      if sh_in pcb "ping -c 2 -W 2 10.20.0.1" | grep -q ' 0% packet loss'; then
        pass obj-dataplane
      else fail obj-dataplane "RegionB-App cannot ping edge loopback 10.20.0.1"; fi
    else fail obj-dataplane "RegionA-App cannot ping edge loopback 10.20.0.1"; fi
  else fail obj-dataplane "Edge-Core cannot ping 10.20.20.10 (Region B app)"; fi
else
  fail obj-dataplane "Edge-Core cannot ping anycast 10.20.10.10"
fi

exit "$STATUS"
