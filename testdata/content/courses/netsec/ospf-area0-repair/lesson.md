# OSPF Area 0 Adjacency Repair

## Objectives
- Mendiagnosis kegagalan pembentukan neighbor **OSPFv2 (Area 0)** pada **FRRouting (`vtysh`)**.
- Memahami dampak `passive-interface` pada link transit point-to-point.
- Memverifikasi konvergensi routing table (`O>*`) dan konektivitas end-to-end antar subnet.

---

## 1. Topologi & Alamat IP

| Node | Role | Interface | IP Address | Area |
| :--- | :--- | :--- | :--- | :--- |
| `R1-Edge` | Border Router | `eth1` | `172.30.12.1/30` | `0.0.0.0` |
| `R2-Core` | Core Router | `eth1` | `172.30.12.2/30` | `0.0.0.0` |
| `R2-Core` | Loopback | `lo` | `10.20.2.2/32` | `0.0.0.0` |
| `R1-Edge` | Loopback/LAN | `lo` | `10.20.1.1/32` | `0.0.0.0` |

---

## 2. Gejala & Diagnosis Awal
Saat memeriksa status neighbor pada `R2-Core`, output `show ip ospf neighbor` kosong meskipun ping ke `172.30.12.1` berhasil:

```text
R2-Core# show ip ospf neighbor
R2-Core# show running-config
!
router ospf
 ospf router-id 2.2.2.2
 passive-interface eth1
 network 172.30.12.0/30 area 0
!
```

**Akar Masalah:** `passive-interface eth1` menginstruksikan `ospfd` untuk **tidak mengirim** multicast Hello (`224.0.0.5`) dan **mengabaikan** Hello yang masuk pada `eth1`. Fitur ini hanya boleh dipakai di interface LAN akses (menuju host/PC), bukan di link transit antar-router.

---

## 3. Langkah Perbaikan (`vtysh`)
Masuk ke mode konfigurasi pada `R2-Core` dan nonaktifkan `passive-interface` pada `eth1`:

```text
R2-Core# configure terminal
R2-Core(config)# router ospf
R2-Core(config-router)# no passive-interface eth1
R2-Core(config-router)# end
R2-Core# write memory
```

---

## Verification
Setelah perbaikan, kedua router akan bertransisi `INIT -> 2WAY -> EXSTART -> EXCHANGE -> FULL`:

```text
R1-Edge# show ip ospf neighbor
Neighbor ID     Pri State           Dead Time Address         Interface
2.2.2.2           1 Full/Backup     00:00:34  172.30.12.2     eth1:172.30.12.1

R1-Edge# show ip route ospf
O>* 10.20.2.2/32 [110/20] via 172.30.12.2, eth1
```

R1 juga harus mengadvertise LAN loopback-nya (`network 10.20.1.1/32 area 0`) agar `R2-Core` memiliki rute `O>* 10.20.1.1/32` dan bisa `ping 10.20.1.1`. Alamat loopback: `ip addr add 10.20.1.1/32 dev lo` (R1), `ip addr add 10.20.2.2/32 dev lo` (R2); `sysctl -w net.ipv4.ip_forward=1` di kedua router.

Grader host-side memeriksa: ping dua arah di link, state **Full** di **kedua** router, Area `0.0.0.0` di `eth1`, rute OSPF `10.20.1.0/24`-setara (`10.20.1.1/32`) di R2, dan ping `10.20.1.1` dari R2.

Grader host-side (`grade.sh`) memverifikasi bahwa `show ip ospf neighbor` pada `R1-Edge` menampilkan state **`Full`**.
