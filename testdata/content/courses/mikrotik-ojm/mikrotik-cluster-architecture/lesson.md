# MikroTik Service Provider & Cluster Architecture

Disarikan dari **MikroTik Cluster Lab 224 (Implementation Manual & Duo Lab Workbook)**.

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
