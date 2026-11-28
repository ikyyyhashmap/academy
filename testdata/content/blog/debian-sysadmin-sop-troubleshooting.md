---
slug: debian-sysadmin-sop-troubleshooting
title: "SOP Troubleshooting & Pelajaran Insiden Server Debian (Jobsheet TKJ)"
kind: guide
author: Rizky Setyamukti
published_at: 2026-11-28
read_minutes: 5
tags: [debian, troubleshooting, sysadmin]
linked_unit_slug: linux-backup-monitoring-troubleshooting
summary: SOP penanganan insiden nyata dari Jobsheet Sistem Administrator Debian 12/13 (Nginx, MariaDB, SSH, Disk, dan Netplan/Interfaces).
---

# SOP Troubleshooting Server Debian

1. **Web down:** `curl -I http://site1.local` → `systemctl status nginx` → `journalctl -u nginx -p err -b` → `systemctl restart nginx`.
2. **DB tidak merespons:** `systemctl status mariadb` → `journalctl -u mariadb -b` → uji `/dev/tcp/127.0.0.1/3306` → jika binary korup (`dpkg -V` MD5 mismatch), jalankan `apt-get install --reinstall mariadb-server-core`.
3. **SSH lambat/gagal:** `ssh -vvv` → cek `ufw` (port `2222`) → `fail2ban-client status sshd` → `journalctl -u ssh`.
4. **Disk penuh:** `df -h` → `du -sh /var/log /srv/backup` → `journalctl --vacuum-size=50M` → `apt-get clean`.
5. **IP lama muncul lagi setelah reboot:** Periksa dan hapus file konfigurasi basi di `/etc/network/interfaces.d/`.
