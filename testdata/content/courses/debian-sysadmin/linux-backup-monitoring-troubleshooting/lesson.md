# Backup, Monitoring & Incident Troubleshooting

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 10, Unit 11, Unit 13 & SOP Troubleshooting)**.

---

## 1. Backup Otomatis (`cron`) & Simulasi Restore
Jadwalkan backup harian pukul `02:00` ke `/srv/backup/` dan alerting disk penuh setiap 30 menit:

```cron
0 2 * * * /usr/local/sbin/backup-server.sh >> /var/log/backup.log 2>&1
*/30 * * * * /usr/local/sbin/cek_resource.sh
```

**Aturan Emas:** Backup belum dianggap valid sebelum dilakukan **simulasi restore** ke direktori uji dan diverifikasi integritas datanya.

---

## 2. Monitoring Server
- **Netdata (`:19999`):** Pantau metrik real-time CPU, RAM, disk I/O, dan antrean koneksi.
- **Cockpit (`:9090`):** Manajemen layanan `systemd`, storage, dan log `journalctl` via web.

---

## 3. Studi Kasus Insiden Nyata

| Insiden | Gejala | Akar Masalah & Solusi |
| :--- | :--- | :--- |
| **MariaDB Crash-Loop (Unit 13)** | Service gagal start terus menerus | `dpkg -V mariadb-server-core` mendeteksi **MD5 mismatch** pada binary korup. Solusi: `apt-get install --reinstall mariadb-server-core` (data tetap utuh). |
| **IP Lama Muncul Saat Reboot (Unit 5)** | IP `172.16.1.1/24` kembali setelah reboot | File konfigurasi basi di `/etc/network/interfaces.d/enp0s8` menimpa cutover. Hapus file lama + `ip addr del`. |
| **Disk Penuh** | Aplikasi gagal menulis log/DB | `df -h` → `journalctl --vacuum-size=50M` → `apt-get clean` → hapus backup `>30` hari (`find /srv/backup -mtime +30 -delete`). |
