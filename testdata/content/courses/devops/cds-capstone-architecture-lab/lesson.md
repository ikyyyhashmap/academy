# Multi-Region Active/Passive: BGP Path Preference and Data-Residency Isolation

## Objectives
- Build an active/passive two-region design behind a single edge: both regions advertise the
  same service prefix (`10.20.10.0/24`) and the edge deterministically prefers Region A.
- Prove the standby path exists (Region B's advertisement is `valid` in the edge's BGP table)
  and that failover is a route withdraw, not a configuration change.
- Enforce data residency: Region A never holds or forwards to Region B's internal subnet
  (`10.20.20.0/24`), while the edge reaches both.

## Scenario
A company runs one service in two regions. Users reach it through one service prefix; the
edge must send traffic to Region A and only fall back to Region B when Region A withdraws the
prefix. Compliance requires that Region B's internal subnet is never learned inside Region A.
The two region gateways speak eBGP with the edge (AS 65000). Region A is AS 65001, Region B
is AS 65002. Each region's app server is dual-addressed: a real address on its own subnet and
the anycast service address `10.20.10.10` as a secondary.

## Topology

| Node | Role | Interface | IP Address | Notes |
|---|---|---|---|---|
| edge | Edge-Core (router, AS 65000) | lo | 10.20.0.1/32 | advertised to both regions |
| edge | Edge-Core | eth1 | 172.30.31.1/30 | to Region-A-GW |
| edge | Edge-Core | eth2 | 172.30.32.1/30 | to Region-B-GW |
| rea | Region-A-GW (router, AS 65001) | eth1 | 172.30.31.2/30 | eBGP to Edge-Core |
| rea | Region-A-GW | eth2 | 10.20.10.1/24 | Region A LAN, announced as the service prefix |
| reb | Region-B-GW (router, AS 65002) | eth1 | 172.30.32.2/30 | eBGP to Edge-Core |
| reb | Region-B-GW | eth2 | 10.20.20.1/24 | Region B LAN, announced to the edge only |
| pca | RegionA-App (host) | eth1 | 10.20.10.10/24 | the anycast address is Region A's own address |
| pcb | RegionB-App (host) | eth1 | 10.20.20.10/24 + 10.20.10.10/24 | secondary = anycast address |

Link side `a` takes `.1`, side `b` takes `.2` on the `/30` links. The runner does not
configure any address.

## Bring-up (every FRR node)
The containers start with no routing daemon. On `edge`, `rea` and `reb`:

```bash
sysctl -w net.ipv4.ip_forward=1
mkdir -p /var/run/frr
zebra -d && bgpd -d
vtysh
```

If `write memory` reports a missing file, run `touch /etc/frr/frr.conf` in the shell and retry.

## Tasks
1. **Addresses.** Configure every address in the table. On `pca`: `ip addr add 10.20.10.10/24 dev eth1`.
   On `pcb` add both: `ip addr add 10.20.20.10/24 dev eth1` and `ip addr add 10.20.10.10/24 dev eth1`.
   Hosts get a static default to their region gateway (`10.20.10.1` / `10.20.20.1`).
2. **eBGP sessions.** On `edge` (`router bgp 65000`) peer with `172.30.31.2 remote-as 65001` and
   `172.30.32.2 remote-as 65002`; on each region gateway peer back with `remote-as 65000`.
   Confirm `show bgp summary` on `edge` shows both `Established`.
3. **Advertise the edge loopback.** On `edge`: `network 10.20.0.0/24` (matches only the /32 loopback)
   so both apps have a return path.
4. **Service prefix from both regions.** On `rea`: `network 10.20.10.0/24` (it is connected).
   On `reb` the prefix is not connected, so add `ip route 10.20.10.0/24 10.20.20.10` (the app
   holds the anycast address) and then `network 10.20.10.0/24`. On `reb` also announce
   `network 10.20.20.0/24` so the edge can manage Region B's app.
5. **Deterministic primary.** On `edge` apply a `route-map REGION-A-IN permit 10` with
   `set local-pref 200` as `route-map ... in` on the Region-A neighbor. Region B keeps the
   default local-pref 100. `show ip route 10.20.10.10` on `edge` must select `172.30.31.2`.
6. **Data residency.** On `rea` install an inbound filter on the edge neighbor that denies
   `10.20.20.0/24` and permits everything else (an `ip prefix-list` + `route-map ... in`).
   After `clear ip bgp * soft in` on `rea`, `show ip route` on `rea` must not list `10.20.20.0/24`
   and `ping 10.20.20.10` from `pca` must fail.
7. **Failover drill (self-check, not graded).** On `rea` shut the eBGP session with
   `neighbor 172.30.31.1 shutdown`. On `edge`, `show ip route 10.20.10.10` must now select
   `172.30.32.2` and `ping 10.20.10.10` must still succeed (now served by Region B). Bring the
   session back with `no neighbor 172.30.31.1 shutdown` and confirm Region A is primary again
   before pressing Check Results.

## Verification
Run these before pressing Check Results:

- `edge# show bgp summary` — both peers `Established`.
- `edge# show ip route 10.20.10.10` — `via 172.30.31.2, dev eth1`.
- `edge# show bgp ipv4 unicast 10.20.10.0/24` — two paths; the one from `172.30.31.2` is `best`,
  the one from `172.30.32.2` is `valid` with local-pref 100.
- `rea# show ip route 10.20.20.10` — `Network not in table`.
- `edge: ping -c 3 10.20.10.10` and `ping -c 3 10.20.20.10` — 0% loss.
- `pca`/`pcb`: `ping -c 3 10.20.0.1` — 0% loss. `pca`: `ping -c 3 10.20.20.10` — 100% loss.

## Common Failure Modes
- Both paths at local-pref 100: the edge picks by router-id and the "active" region flips
  between reloads. The symptom is `show ip route 10.20.10.10` selecting `172.30.32.2`.
- Region B announces `10.20.10.0/24` without a route to it: the BGP `network` statement is
  ignored (no matching route in the RIB) and the edge only ever learns one path.
- Residency filter applied as `out` instead of `in` on `rea`: the route is still installed
  on `rea` and `pca` reaches Region B. The symptom is `10.20.20.0/24` present in `show ip route`.
- Missing `network 10.20.0.0/24` on the edge: the apps have a default route but the region
  gateways have no path back to `10.20.0.1`, so `ping 10.20.0.1` from the apps times out
  while the edge's pings into the regions succeed.
