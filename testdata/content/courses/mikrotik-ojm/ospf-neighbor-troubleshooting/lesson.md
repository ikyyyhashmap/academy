# OSPF Neighbor & Adjacency Troubleshooting

Ringkasan analisis kasus dari **80 Soal Seleksi OJM 2026 (MikroTik RouterOS v6)**.

> **Grader note:** this unit's lesson is written for MikroTik RouterOS v6, but the lab containers run FRRouting (`forgejo.lan/academy/frr-lab:10.1`), so the `grade.sh` checks the **FRR-equivalent state** (`vtysh`) of the RouterOS commands below. Use the "Lab exercise (FRR equivalent)" section to reproduce the RouterOS configuration on the FRR nodes.

## Objectives
- Memetakan gejala neighbor OSPF ke akar masalah (MTU, passive, filter, mask, network-type).
- Membangun adjacency Full di FRR dan memverifikasi rute loopback kedua arah.
- Menetapkan router-id manual untuk mencegah collision.

---

## 1. Peta Gejala State Neighbor OSPF

| State / Gejala | Akar Masalah Paling Umum | Solusi di RouterOS v6 |
| :--- | :--- | :--- |
| **`ExStart` ↔ `Down` berulang** | Perbedaan **MTU** antar interface peer | Samakan MTU fisik/L2 (`1500`) di kedua router |
| **`Init` di R1, kosong di R2** | R2 memblokir **IP protocol 89 (`ospf`)** di `chain=input` | Tambahkan `chain=input protocol=ospf action=accept` |
| **`authentication failed: mismatch key id`** | `authentication-key-id` MD5 berbeda | Samakan `authentication-key` & `authentication-key-id` |
| **Ping jalan, neighbor `Down` (broadcast)** | **Subnet mask** tidak cocok di salah satu sisi | Samakan prefix `/29` vs `/29` pada `/ip address` |
| **`Full`, tapi rute tidak masuk tabel** | Network type mismatch (`point-to-point` vs `broadcast`) | Samakan `network-type` pada `/routing ospf interface` |

---

## 2. Router-ID, `passive=yes`, dan NBMA
- **Pemilihan Router-ID Otomatis:** RouterOS v6 memilih IP tertinggi dari seluruh interface yang *running*, dengan **memprioritaskan interface bridge/loopback**. Jika terjadi duplikasi Router-ID (`router-id collision detected`), rute akan *flapping* — selalu set `router-id` manual pada `/routing ospf instance`.
- **Implikasi `passive=yes`:** Interface tidak mengirim dan tidak memproses paket Hello, **tetapi** subnet pada interface tersebut tetap dimasukkan ke dalam **Router LSA (LSA Type 1)** sebagai *stub link*.
- **NBMA (Non-Broadcast Multi-Access):** Jika jaringan Metro Ethernet memblokir multicast `224.0.0.5`, ubah `network-type=nbma` dan daftarkan IP peer secara manual di `/routing ospf nbma-neighbor`.

---

## 3. Checklist Diagnostik Cepat
```routeros
/routing ospf instance print
/routing ospf interface print
/routing ospf neighbor print detail
/ip firewall filter print where chain=input
/routing ospf lsa print
```
Pastikan kedua peer berada pada **Area ID**, **Hello/Dead interval** (default `10s`/`40s`), **MTU**, dan **Area Type** (Normal/Stub/NSSA) yang identik.

---

## Lab Exercise (FRR Equivalent)
Reproduksi **setiap** baris tabel gejala di atas pada dua node FRR, lalu perbaiki sampai `Full`. RouterOS `passive=yes` = FRR `passive-interface`; RouterOS `chain=input protocol=ospf` = filter protocol 89; `network-type` = `ip ospf network`; `MTU` = `ip link set dev eth1 mtu`.

### Topology
| Node | Role | Interface | IP Address | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `r1` | R1-Branch | `lo` | `10.20.2.1/32` | router-id 1.1.1.1 |
| `r1` | R1-Branch | `eth1` | `172.30.2.1/30` | to r2, MTU 1500 |
| `r2` | R2-Core | `lo` | `10.20.2.2/32` | router-id 2.2.2.2 |
| `r2` | R2-Core | `eth1` | `172.30.2.2/30` | to r1, MTU 1500 |

### Tasks (`vtysh`)
1. Alamat kedua `lo` dan `eth1` sesuai tabel, `ip link set eth1 up`, `sysctl -w net.ipv4.ip_forward=1`.
2. OSPF Area 0 di kedua router **tanpa** `passive-interface eth1`, dengan `network` untuk `eth1` **dan** `lo`:
   ```text
   router ospf
    ospf router-id 1.1.1.1
    network 172.30.2.0/30 area 0
    network 10.20.2.1/32 area 0
   ```
3. Latih gejala: `ip link set dev eth1 mtu 1400` di r2 → neighbor stuck `ExStart/ExStart`; kembalikan ke `1500`. Tambah `passive-interface eth1` → neighbor hilang; hapus kembali.

### Verification
- `r1# show ip ospf neighbor` dan `r2# show ip ospf neighbor`: state `Full/DR` atau `Full/Backup`, MTU `1500` di kedua `eth1`.
- `r1# show ip route ospf` memuat `10.20.2.2/32`; `r2# show ip route ospf` memuat `10.20.2.1/32`.
- `r1: ping -c 2 10.20.2.2` dan `r2: ping -c 2 10.20.2.1` - `0% packet loss`.

## Common Failure Modes
- `ExStart <-> ExStart` berulang: MTU berbeda antar `eth1`; samakan `1500`.
- `Init` di satu sisi: `passive-interface eth1` masih aktif di sisi lain.
- `Full` tapi rute tidak muncul: `network 10.20.2.x/32 area 0` (loopback) tidak diadvertise.
