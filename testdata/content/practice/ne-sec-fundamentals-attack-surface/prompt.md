# Trust Boundary & Attack Surface Map

A network threat model starts with an inventory: which assets sit in which zone (trust boundary), which flows
cross zones, and which exposures each asset has. An exposure is a (port, proto, reachability) tuple.
The model's output is a ranked list of attack surface: for each cross-zone flow, the exposures on the
destination that an attacker in the source zone could reach. Automating this turns a whiteboard exercise
into a reproducible artefact that can be diffed when the network changes.

## Task
1. Zones have a trust level `t` (0 = internet, 100 = most trusted). An asset has a zone and exposures
   `(port, proto)` — proto is `tcp` or `udp`.
2. A flow `src_zone -> dst_zone` is *crossing* if the zones differ. For a crossing flow, an exposure is
   *reachable* if its port/proto is listed in the flow's allowed list `p/proto` — flows list what is
   permitted; anything not listed is denied.
3. For every asset, `risk` = sum over crossing flows that terminate in its zone of
   (trust(zone_of_flow_source) < trust(asset_zone) ? 2 : 1) * (number of reachable exposures on that asset).
   Flows with the same (src, dst, allowed-set) count once.
4. Print assets sorted by risk descending, tie by name ascending, as `name risk exposures` where
   exposures is the number of reachable (flow, exposure) pairs. Skip assets with risk 0.

## Input
First line `Z` then Z lines `zone trust`. Next line `A` then A lines `name zone k port/proto...` (k
exposures, 0 <= k <= 20, port 1..65535). Next line `F` then F lines `src dst n p/proto...` (n >= 1
allowed). Zone names and asset names are `[a-z0-9-]{1..20}`; 1 <= Z, A <= 100; 1 <= F <= 300.

## Output
One line per asset with risk > 0, sorted as specified. No trailing spaces; single newline at end of each line.

## Sample
Input:
```text
3
internet 0
dmz 30
core 90
3
web dmz 2 443/tcp 22/tcp
db core 1 5432/tcp
bastion core 2 22/tcp 443/tcp
4
internet dmz 1 443/tcp
dmz core 1 5432/tcp
internet core 1 443/tcp
dmz dmz 1 22/tcp
```
Output:
```text
bastion 2 1
db 2 1
web 2 1
```

## Notes
Build dict zone->trust, and per asset a set of exposures. For each flow, iterate over assets in the dst
zone and count reachable exposures; accumulate with the 2x weight for lower-trust sources. If a flow's
src zone equals dst zone it does not count. O(F * A * k). De-duplicate flows with a set of tuples.
