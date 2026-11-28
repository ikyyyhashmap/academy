# RouterOS Static, Recursive Failover & PBR

Materi inti dari **Kuis OJM 2026 (Bagian A–C)** untuk MikroTik RouterOS v6.

## 1. Longest Prefix Match & Distance
- Jika router memiliki rute `192.168.10.0/24` dan `0.0.0.0/0` untuk tujuan `192.168.10.5`, router memilih `/24` karena prefix lebih spesifik.
- Jika prefix sama persis, **distance terkecil** yang aktif (`distance=1` menang atas `distance=2`).
- **Symmetric routing:** rute pergi dan rute balik harus sama-sama ada agar paket dapat kembali.

## 2. Recursive Gateway (Mengatasi Illusion of Connectivity)
Link fisik bisa tetap *up* dan gateway lokal *reachable*, tetapi internet di belakang ISP mati. Solusinya:
1. Tambah host-route probe ke IP publik (mis. `8.8.8.8`) lewat gateway ISP-A (`scope=10`).
2. Tambah default route `dst-address=0.0.0.0/0 gateway=8.8.8.8 target-scope=30`.
3. Jika `8.8.8.8` gagal `check-gateway=ping`, rute utama nonaktif dan backup (`distance=2`) otomatis mengambil alih.

## 3. ECMP & PBR (Mangle)
- **ECMP:** Dua gateway pada satu rute (`gateway=1.1.1.1,1.0.0.1`) atau dua rute dengan `dst-address` dan `distance` sama melakukan *load balancing*.
- **PBR:** `mangle mark-routing` → rute dengan `routing-mark` → routing rule/tabel.
