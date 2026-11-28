# Backup, Monitoring & Incident Troubleshooting

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 10, Unit 11, Unit 13 & SOP Troubleshooting)**.

## 1. Backup Otomatis & Disk Alerting
- Jadwalkan backup harian pukul `02:00` via `cron` ke `/srv/backup/` dan lakukan **simulasi restore** secara berkala.
- Pasang monitoring disk setiap 30 menit (`*/30`) untuk memberi peringatan jika penggunaan disk `> 80%`.

## 2. Monitoring Server
- **Netdata** (`:19999`) untuk metrik real-time CPU, RAM, disk I/O, dan jaringan.
- **Cockpit** (`:9090`) untuk manajemen layanan systemd dan log journalctl.

## 3. Studi Kasus Insiden Nyata
- **MariaDB crash-loop (Unit 13):** Binary korup terdeteksi oleh `dpkg -V` (MD5 mismatch). Solusi: `apt-get install --reinstall mariadb-server-core` (data tetap utuh).
- **IP lama muncul kembali saat reboot (Unit 5):** File konfigurasi basi di `/etc/network/interfaces.d/` menimpa cutover. Selalu hapus file konfigurasi lama agar perubahan persisten.
