# Reproducible Lab Bring-Up: Addresses, Loopbacks & Static Routes

## Objectives
- Apply a topology file's addressing table to two Linux routers with `ip` so every later lab starts from a known state.
- Configure loopbacks and static /32 routes, and prove reachability with data-plane pings.
- Set hostnames and confirm interface MTU so lab nodes match their lab-definition names.

## Scenario
Every emulator on the home-lab shortlist (GNS3, EVE-NG, Containerlab, Cisco Modeling Labs) does the same
three things: it starts node images, wires virtual interfaces between them, and leaves the *configuration*
to you. A `.clab.yml` or GNS3 project only describes links; the first lab session of a study cycle is always
the same checklist: bring links up, assign addresses, add loopbacks, verify. Doing it once by hand and
recording the commands is what makes a lab reproducible. Here the wiring is done; the nodes are bare.

## Topology
| Node | Role | Interface | IP Address | Notes |
|---|---|---|---|---|
| r1 | Linux router (frr-lab) | eth1 | 172.30.60.1/30 | p2p link to r2 |
| r1 | Linux router (frr-lab) | lo | 10.20.61.1/32 | loopback (router-id style) |
| r2 | Linux router (frr-lab) | eth1 | 172.30.60.2/30 | p2p link to r1 |
| r2 | Linux router (frr-lab) | lo | 10.20.61.2/32 | loopback |

Link `l1`: r1:eth1 <-> r2:eth1, subnet 172.30.60.0/30. `eth0` is the lab management interface; do not change it.

## Tasks
1. **Hostnames.** Make each node answer to its lab name: on r1 `hostname r1`, on r2 `hostname r2`.
   Containerlab does this from the topology file; in GNS3/EVE-NG it comes from the node label.
2. **Link.** On r1: `ip link set eth1 up && ip addr add 172.30.60.1/30 dev eth1`.
   On r2: `ip link set eth1 up && ip addr add 172.30.60.2/30 dev eth1`.
   Check MTU: `ip link show eth1` must report `mtu 1500`.
3. **Loopbacks.** On r1: `ip addr add 10.20.61.1/32 dev lo`. On r2: `ip addr add 10.20.61.2/32 dev lo`.
   `lo` is already up; just add the address.
4. **Static routes.** The /32 loopbacks are not on the link subnet, so each router needs a route:
   r1 `ip route add 10.20.61.2/32 via 172.30.60.2 dev eth1`,
   r2 `ip route add 10.20.61.1/32 via 172.30.60.1 dev eth1`.
5. **Record it.** Write the exact commands you used into `/tmp/bringup.sh` on r1 (one command per line,
   starting with `#!/bin/sh`). This is the runbook you will replay next time; it is not graded but the habit is
   the point of the unit.

## Verification
- `ip -4 -o addr show` on each node lists the eth1 /30 and the loopback /32 exactly as in the table.
- `ip route get 10.20.61.2` on r1 prints `10.20.61.2 via 172.30.60.2 dev eth1`; the mirror on r2 shows `via 172.30.60.1`.
- `ping -c 3 10.20.61.2` from r1 and `ping -c 3 10.20.61.1` from r2 both report `3 received`.
- `hostname` prints `r1` and `r2` on the respective nodes.

## Common Failure Modes
- Pinging the loopback with only the link addresses configured: `ping: sendto: Network is unreachable`
  because 10.20.61.x is not a connected prefix. Add the static /32 routes in task 4.
- Added the loopback address as `/24` by habit: `ip route` then shows a `10.20.61.0/24 dev lo` connected route
  which overlaps the peer's loopback and breaks the return path. Use /32.
- Interface left DOWN after `ip addr add`: the address shows but nothing is reachable. `ip link set eth1 up`.
- Hostname reset after a shell restart: `hostname` only changes the running name; in a real lab it is set by
  the topology file so it survives restarts. Here the grader checks the live name.
