# OSPF Area 0 Adjacency Repair

## Tujuan Pembelajaran
- Mendiagnosis kegagalan pembentukan neighbor **OSPFv2 (Area 0)** pada **FRRouting (`vtysh`)**.
- Memahami dampak `passive-interface` pada link transit point-to-point.
- Memverifikasi konvergensi routing table (`O>*`) dan konektivitas end-to-end antar subnet.

---

## 1. Topologi & Alamat IP

| Node | Role | Interface | IP Address | Area |
| :--- | :--- | :--- | :--- | :--- |
| `R1-Edge` | Border Router | `eth1` | `172.30.12.1/30` | `0.0.0.0` |
| `R2-Core` | Core Router | `eth1` | `172.30.12.2/30` | `0.0.0.0` |
| `R1-Edge` | Loopback/LAN | `eth0` | `10.20.1.1/24` | `0.0.0.0` |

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

## 4. Verifikasi & Penilaian (`grade.sh`)
Setelah perbaikan, kedua router akan bertransisi `INIT -> 2WAY -> EXSTART -> EXCHANGE -> FULL`:

```text
R1-Edge# show ip ospf neighbor
Neighbor ID     Pri State           Dead Time Address         Interface
2.2.2.2           1 Full/Backup     00:00:34  172.30.12.2     eth1:172.30.12.1

R1-Edge# show ip route ospf
O>* 10.20.2.0/24 [110/20] via 172.30.12.2, eth1
```

Grader host-side (`grade.sh`) memverifikasi bahwa `show ip ospf neighbor` pada `R1-Edge` menampilkan state **`Full`**.
