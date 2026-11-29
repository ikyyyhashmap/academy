# VLAN Trunking & RSTP Root Repair

## Learning Objectives
1. Diagnose and resolve IEEE 802.1Q trunking misconfigurations (allowed VLAN lists and native VLAN mismatches) across a 3-switch campus topology.
2. Predict and control Rapid Spanning Tree Protocol (RSTP / 802.1w) root bridge election using bridge priority values.
3. Verify loop-free Layer 2 forwarding and inter-switch VLAN reachability.

---

## Scenario
The campus distribution layer consists of three Open vSwitch-backed switches (`sw1`, `sw2`, `sw3`) connected in a triangle:
- `sw1` is intended to be the **RSTP Root Bridge** (priority `4096`).
- `sw2` and `sw3` are access/distribution switches carrying **VLAN 10 (Corp)** and **VLAN 20 (Voice)**, with **VLAN 99** designated as the native (untagged) trunk VLAN.

Currently, users in VLAN 10 on `sw2` cannot reach `sw3`, RSTP has elected `sw3` as the root bridge due to a lower MAC/default priority, and `sw1`–`sw2` has a native VLAN mismatch.

---

## Key Concepts

### 1. IEEE 802.1Q Trunking & Native VLAN
A trunk port carries tagged frames for multiple VLANs. The **native VLAN** is transmitted untagged on the trunk.
- If `sw1` uses native VLAN `99` and `sw2` uses native VLAN `1`, untagged control/data frames cross-pollinate between VLANs, causing CDP/LLDP/STP inconsistencies and potential VLAN hopping exposure.
- Both ends of a trunk link **must** agree on the native VLAN and the allowed VLAN list (`10,20,99`).

### 2. RSTP Root Bridge Election (802.1w)
Every switch advertises a **Bridge ID (BID)** composed of `Priority (16-bit, multiples of 4096) + MAC Address`.
- The **lowest** Bridge ID wins the Root Bridge election.
- Default priority is `32768`. Setting `sw1` to `4096` (and `sw2` to `8192` as secondary) ensures deterministic root placement and prevents suboptimal traffic tromboning.

---

## Diagnostic & Remediation Commands (OVS / Linux Bridge)

```bash
# Inspect bridge ports, trunk tags, and STP state
ovs-vsctl show
ovs-appctl rstp/show br0

# Set native VLAN and allowed VLANs on trunk port eth1
ovs-vsctl set port eth1 vlan_mode=native-untagged tag=99 trunks=10,20,99

# Configure RSTP priority on sw1 (4096) and sw2 (8192)
ovs-vsctl set bridge br0 rstp_enable=true other_config:rstp-priority=4096
```

---

## Verification Checklist
1. `sw1` is elected RSTP Root Bridge (`rstp-priority=4096`).
2. All inter-switch links (`sw1-sw2`, `sw2-sw3`, `sw1-sw3`) use `vlan_mode=native-untagged`, `tag=99`, and `trunks=10,20,99`.
3. Click **Check Results** to run the host-side `grade.sh` verification.
