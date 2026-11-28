# MikroTik Service Provider & Cluster Architecture

Disarikan dari **MikroTik Cluster Lab 224 (Implementation Manual & Duo Lab Workbook)**.

## 1. Skala & Kontrak Topologi
Topologi *service-provider* modular terdiri dari **224 router**, **8 enterprise tenant**, **4 regional ISP**, **3 transit provider**, dan **128 tunnel WireGuard**.

Prinsip **1-to-1 Inventory**:
- Setiap node memiliki satu record di `inventory/nodes.csv` (identity, role, ASN, loopback).
- Setiap kabel fisik memiliki tepat satu edge di `inventory/links.csv`.
- Setiap tunnel terenkripsi memiliki satu record di `inventory/wireguard.csv`.
- Sirkuit tenant (`inventory/tenant-circuits.csv`) memetakan VLAN + VRF ke link fisik induknya.

## 2. Metodologi Diagnosis Mandiri
Saat terjadi gangguan pada jaringan multi-tenant, jelaskan selalu 6 hal secara berurutan:
1. **Route** — tabel routing / VRF mana yang dipakai?
2. **Forwarding context** — apakah paket masuk ke VRF atau main table?
3. **Encapsulation** — apakah VLAN tag / WireGuard tunnel aktif?
4. **Firewall treatment** — apakah `input`/`forward`/`raw` mengizinkan?
5. **Return path** — apakah jalur balik simetris?
6. **Failure behavior** — bagaimana konvergensi BGP/OSPF saat link utama putus?
