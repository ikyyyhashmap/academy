# RouterOS Static, Recursive Failover & PBR

Materi inti dari **Kuis OJM 2026 (Bagian A–C)** untuk MikroTik RouterOS v6.

> **Grader note:** this unit's lesson is written for MikroTik RouterOS v6, but the lab containers run FRRouting (`forgejo.lan/academy/frr-lab:10.1`), so the `grade.sh` checks the **FRR-equivalent state** (`vtysh`) of the RouterOS commands below. Use the "Lab exercise (FRR equivalent)" section to reproduce the RouterOS configuration on the FRR nodes.

## Objectives
- Menjelaskan LPM, distance, dan symmetric routing.
- Mengonfigurasi default route rekursif dengan backup distance=2 (FRR/Linux ekuivalen).
- Membedakan failover dari ECMP dan memahami alur PBR.

---

## 1. Longest Prefix Match, Distance & Symmetric Routing
Saat meneruskan paket, router selalu memilih rute berdasarkan urutan prioritas berikut:
1. **Longest Prefix Match (LPM):** Prefix paling spesifik menang (`192.168.10.0/24` selalu mengalahkan `0.0.0.0/0` untuk tujuan `192.168.10.5`).
2. **Administrative Distance (AD):** Jika prefix identik, `distance` terkecil yang aktif (`distance=1` mengalahkan `distance=2`).
3. **Symmetric Routing:** Paket butuh rute pergi **dan** rute balik. Jika hanya satu arah yang punya rute, koneksi TCP/ICMP akan gagal.

---

## 2. Recursive Gateway (Mengatasi *Illusion of Connectivity*)
**Masalah:** Link fisik ke modem ISP tetap *up* dan gateway lokal (`10.10.1.1`) masih *reachable*, tetapi koneksi internet di belakang ISP sudah mati. `check-gateway=ping` biasa ke `10.10.1.1` tidak akan mendeteksi gangguan ini.

**Solusi Standar (Recursive Probe ke IP Publik):**
```routeros
# 1. Host-route probe ke 8.8.8.8 via ISP-Primary (scope=10)
/ip route add dst-address=8.8.8.8/32 gateway=10.10.1.1 scope=10

# 2. Default route utama menunjuk ke 8.8.8.8 (target-scope=30 >= scope 10)
/ip route add dst-address=0.0.0.0/0 gateway=8.8.8.8 check-gateway=ping target-scope=30 distance=1

# 3. Default route backup via ISP-Secondary
/ip route add dst-address=0.0.0.0/0 gateway=10.20.1.1 distance=2
```
- `check-gateway=ping` mengirim ping tiap 10 detik; jika gagal 2x berturut-turut, rute `distance=1` menjadi *inactive* dan rute `distance=2` otomatis mengambil alih.

---

## 3. ECMP Load Balancing vs Failover

| Teknik | Konfigurasi | Perilaku |
| :--- | :--- | :--- |
| **Failover** | `distance` berbeda (`1` vs `2`) | Hanya jalur utama yang dipakai; backup aktif saat utama mati. |
| **ECMP Load Balance** | `gateway=1.1.1.1,1.0.0.1` atau `distance` sama | Trafik dibagi per-connection (*per-src-dst-address*) ke kedua gateway. |

---

## 4. Policy-Based Routing (PBR) via Mangle
Alur PBR pada RouterOS v6 terdiri dari 3 komponen berurutan:
1. Tandai trafik di `/ip firewall mangle` (`action=mark-routing new-routing-mark=via-isp2 passthrough=no`).
2. Buat rute di `/ip route` dengan parameter `routing-mark=via-isp2`.
3. (Opsional) Tambahkan `/ip route rule` untuk memaksa lookup ke tabel tertentu.

## 5. Verifikasi
```routeros
/ip route print detail where active
/tool traceroute 8.8.8.8
```

---

## Lab Exercise (FRR Equivalent)
Modelkan kasus *recursive gateway* dari bagian 2 dengan dua node FRR: `R1-Gateway` pelanggan dan `ISP-Primary` (ISP yang dimaksud). Di Linux, AD RouterOS = `metric` kernel; `scope`/`target-scope` = aturan resolusi next-hop (next-hop harus bisa dijangkau lewat rute lain). `8.8.8.8` diganti `10.20.1.2` (loopback ISP), dan rute probe `8.8.8.8/32` menjadi host route `10.20.1.2/32`.

### Topology
| Node | Role | Interface | IP Address | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `r1` | R1-Gateway | `lo` | `10.20.1.1/32` | customer router |
| `r1` | R1-Gateway | `eth1` | `172.30.1.1/30` | to ispa |
| `ispa` | ISP-Primary | `lo` | `10.20.1.2/32` | recursive target (probe IP) |
| `ispa` | ISP-Primary | `eth1` | `172.30.1.2/30` | to r1 |
| `ispa` | ISP-Primary | `lo` (2nd addr) | `10.20.9.9/32` | "internet" target to prove the path |

### Tasks (Linux `ip route` on r1, FRR for verification)
1. Alamat sesuai tabel. Di `ispa` tambahkan **kedua** alamat loopback: `ip addr add 10.20.1.2/32 dev lo` dan `ip addr add 10.20.9.9/32 dev lo`. `sysctl -w net.ipv4.ip_forward=1` di kedua node.
2. Rute probe ke target rekursif (setara `/ip route add dst-address=8.8.8.8/32 gateway=10.10.1.1 scope=10`):
   ```bash
   ip route add 10.20.1.2/32 via 172.30.1.2 dev eth1
   ```
3. Default route utama **rekursif** (setara `gateway=8.8.8.8 target-scope=30 distance=1`):
   ```bash
   ip route add default via 10.20.1.2 dev eth1 metric 20
   ```
4. Default route backup langsung (setara `gateway=10.20.1.1 distance=2`), metric **lebih tinggi** agar hanya dipakai saat utama gagal:
   ```bash
   ip route add default via 172.30.1.2 dev eth1 metric 200
   ```
5. Uji failover (tidak dinilai): `ip route del default via 10.20.1.2 dev eth1 metric 20` → `ip route get 10.20.9.9` harus beralih ke `172.30.1.2`. Tambahkan kembali sebelum Check Results.

### Verification
- `r1: ip route show default` - baris pertama `via 10.20.1.2` (metric 20), baris kedua `via 172.30.1.2` (metric 200).
- `r1: ip route get 10.20.1.2` - `via 172.30.1.2 dev eth1` (next-hop rekursif diselesaikan lewat link ISP).
- `r1: ip route get 10.20.9.9` - `via 10.20.1.2`.
- `r1: ping -c 2 10.20.9.9` - `0% packet loss`.
- `r1# show ip route 0.0.0.0/0` (vtysh) - `via 10.20.1.2`.

## Common Failure Modes
- Default route `via 172.30.1.2` saja: itu rute **langsung**, bukan rekursif; grader menolaknya.
- Backup dengan metric lebih kecil dari primary: backup jadi jalur aktif (setara `distance=1` di jalur cadangan).
- Lupa `10.20.9.9/32` di `ispa`: ping data-plane gagal meski rute benar.
