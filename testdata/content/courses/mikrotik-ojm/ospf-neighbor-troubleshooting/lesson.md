# OSPF Neighbor & Adjacency Troubleshooting

Ringkasan analisis kasus dari **80 Soal Seleksi OJM 2026 (MikroTik RouterOS v6)**.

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
