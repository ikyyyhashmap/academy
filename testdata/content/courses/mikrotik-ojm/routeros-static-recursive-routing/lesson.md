# RouterOS Static, Recursive Failover & PBR

Materi inti dari **Kuis OJM 2026 (Bagian A–C)** untuk MikroTik RouterOS v6.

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
