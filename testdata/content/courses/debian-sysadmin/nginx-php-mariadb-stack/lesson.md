# Nginx, PHP-FPM & MariaDB Web Stack

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 6, Unit 7, PA-06, PA-07, PA-08)**.

## 1. VirtualHost Nginx (`site1.local` & `site2.local`)
- Pisahkan konfigurasi per domain di `/etc/nginx/sites-available/` dan aktifkan symlink ke `/etc/nginx/sites-enabled/`.
- Validasi konfigurasi sebelum reload: `nginx -t && systemctl reload nginx`.

## 2. PHP-FPM & MariaDB
- Pada Debian 13, gunakan `php8.4-fpm` via Unix socket (`/run/php/php8.4-fpm.sock`).
- Amankan instalasi MariaDB (`mariadb-secure-installation`) dan buat database aplikasi dengan hak akses *least-privilege* (bukan `root`).

## 3. SSL/HTTPS Internal
Untuk domain internal (`.local`) yang tidak dapat menggunakan `certbot`, buat sertifikat *self-signed* dengan SAN (`subjectAltName`) dan uji:
```bash
curl -kI https://site1.local
```
Setelah stack berjalan normal, verifikasi flag pada `/root/flag.txt`.
