# OSPF Neighbor & Adjacency Troubleshooting

Ringkasan analisis kasus dari **80 Soal Seleksi OJM 2026 (MikroTik RouterOS v6)**.

## 1. Gejala State Neighbor OSPF
- **Tertahan di `ExStart` / flapping ke `Down`:** Umumnya disebabkan **perbedaan MTU** antar interface peer.
- **Unidirectional (`Init` di R1, kosong di R2):** R2 memblokir paket OSPF (**IP protocol 89**) di firewall `chain=input`. Wajib izinkan `chain=input protocol=ospf action=accept`.
- **Authentication failed (`mismatch authentication key id`):** Samakan `authentication-key-id` pada `/routing ospf interface` di kedua router.
- **Broadcast subnet mask mismatch:** Pada network type `broadcast`, OSPF Hello menyertakan subnet mask dan menolak membentuk adjacency jika berbeda.

## 2. Router-ID, Passive Interface & NBMA
- **Router-ID otomatis:** RouterOS v6 mengambil IP tertinggi dari interface yang *running*, dengan memprioritaskan **bridge/loopback**.
- **`passive=yes`:** Interface tidak mengirim/memproses Hello, tetapi subnet-nya tetap diiklankan dalam **Router LSA (Type 1)** sebagai *stub link*.
- **Network type mismatch (`point-to-point` vs `broadcast`):** Adjacency bisa mencapai `Full`, tetapi rute tidak terinstal karena interpretasi LSDB berbeda.
- **NBMA:** Jika multicast `224.0.0.5` diblokir provider, daftarkan IP tetangga manual di `/routing ospf nbma-neighbor`.
