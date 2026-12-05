# MikroTik Service Provider & Cluster Architecture

Disarikan dari **MikroTik Cluster Lab 224 (Implementation Manual & Duo Lab Workbook)**.

> **Grader note:** this unit's lesson is written for MikroTik RouterOS v6, but the lab containers run FRRouting (`forgejo.lan/academy/frr-lab:10.1`), so the `grade.sh` checks the **FRR-equivalent state** (`vtysh`) of the RouterOS commands below. Use the "Lab exercise (FRR equivalent)" section to reproduce the RouterOS configuration on the FRR nodes.

## Objectives
- Memetakan kontrak inventaris (nodes/links/circuits/sessions) ke konfigurasi PE-CE.
- Membangun sesi eBGP PE-CE dan memverifikasi loopback tenant via BGP.
- Menjelaskan 6 langkah diagnosis jaringan multi-tenant.

---

## 1. Skala & Kontrak Inventaris *1-to-1*
Topologi *service-provider* modular ini memodelkan **224 router**, **8 enterprise tenant**, **4 regional ISP**, **3 transit provider**, dan **128 tunnel WireGuard**. Seluruh konfigurasi diturunkan secara deterministik dari file inventaris:

| File Inventaris | Isi & Kontrak |
| :--- | :--- |
| `inventory/nodes.csv` | Identitas node, role (`PE`/`P`/`CE`), ASN, loopback IP, alokasi RAM/CPU |
| `inventory/links.csv` | Setiap kabel fisik memiliki tepat 1 record dengan 2 endpoint interface |
| `inventory/tenant-circuits.csv` | Pemetaan VLAN tag + VRF ke link fisik induknya |
| `inventory/wireguard.csv` | Endpoint hub/branch, port UDP, tunnel IP, dan WAN binding |
| `inventory/bgp-sessions.csv` | Sesi eBGP/iBGP, transport, dan address-family |

---

## 2. Arsitektur Control Plane & Overlay
- **Underlay:** OSPF / eBGP antar loopback (`10.255.0.0/16`) menyediakan reachability untuk sesi iBGP dan endpoint WireGuard.
- **Tenant Isolation:** Setiap enterprise tenant dipisahkan menggunakan **VRF** dan **802.1Q VLAN** pada link PE–CE agar prefix overlap antar-tenant tidak saling bocor.
- **Overlay WireGuard:** 128 tunnel hub-and-spoke menghubungkan cabang ke DC/HQ dengan *allowed-ips* yang selaras dengan tabel routing VRF.

---

## 3. Metodologi Diagnosis 6 Langkah
Saat terjadi gangguan pada jaringan multi-tenant, jelaskan selalu 6 komponen berikut secara berurutan:
1. **Route:** Tabel routing / VRF mana yang dipakai untuk prefix tujuan?
2. **Forwarding context:** Apakah paket masuk ke VRF yang benar atau jatuh ke `main` table?
3. **Encapsulation:** Apakah VLAN tag (`802.1Q`) dan tunnel WireGuard aktif (*handshake* terbaru)?
4. **Firewall treatment:** Apakah `input`/`forward`/`raw` mengizinkan traffic control-plane (BGP TCP `179`, WG UDP)?
5. **Return path:** Apakah jalur balik simetris melewati router/tunnel yang sama?
6. **Failure behavior:** Bagaimana konvergensi BGP (`MED`/`Local-Pref`/BFD) saat link transit utama putus?

---

## Lab Exercise (FRR Equivalent)
Wadah lab menggunakan FRRouting; hanya **satu** pasangan PE-CE yang dimodelkan dari klaster 224-router: `PE1-Transit` (AS 65000) dan `CE1-TenantA` (AS 65010). Kontrak inventaris yang sama berlaku: loopback = identitas router, link = 1 record dengan 2 endpoint, sesi BGP = `(local_as, remote_as, transport)`.

### Topology
| Node | Role | Interface | IP Address | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `pe1` | PE1-Transit | `lo` | `10.20.3.1/32` | router-id 1.1.1.1, AS 65000 |
| `pe1` | PE1-Transit | `eth1` | `172.30.3.1/30` | to ce1 |
| `ce1` | CE1-TenantA | `lo` | `10.20.3.2/32` | router-id 2.2.2.2, AS 65010, tenant loopback |
| `ce1` | CE1-TenantA | `eth1` | `172.30.3.2/30` | to pe1 |

### Tasks (`vtysh`)
1. Alamat: `ip addr add 10.20.3.1/32 dev lo` (pe1) / `10.20.3.2/32` (ce1); `ip addr add 172.30.3.1/30 dev eth1` (pe1) / `172.30.3.2/30` (ce1); `ip link set eth1 up`; `sysctl -w net.ipv4.ip_forward=1`.
2. Loopback CE1 harus diadvertise lewat BGP, bukan statik:
   ```text
   router bgp 65010
    bgp router-id 2.2.2.2
    neighbor 172.30.3.1 remote-as 65000
    network 10.20.3.2/32
   ```
3. PE1:
   ```text
   router bgp 65000
    bgp router-id 1.1.1.1
    neighbor 172.30.3.2 remote-as 65010
   ```

### Verification
- `pe1# show bgp ipv4 summary` - baris `172.30.3.2` menampilkan angka prefix (Established), remote AS `65010`.
- `pe1# show ip route 10.20.3.2` - `B>* 10.20.3.2/32 [20/0] via 172.30.3.2, eth1`.
- `pe1# ping -c 2 10.20.3.2` - `0% packet loss`.
