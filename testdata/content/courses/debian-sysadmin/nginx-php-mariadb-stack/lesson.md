# Nginx, PHP-FPM & MariaDB Web Stack

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 6, Unit 7, PA-06, PA-07, PA-08)**.

---

## 1. Multi-VirtualHost Nginx + PHP 8.4-FPM
Pisahkan konfigurasi per domain di `/etc/nginx/sites-available/site1.local` dan aktifkan symlink ke `/etc/nginx/sites-enabled/`:

```nginx
server {
    listen 80;
    server_name site1.local;
    root /var/www/site1;
    index index.php index.html;

    location ~ \.php$ {
        include snippets/fastcgi-php.conf;
        fastcgi_pass unix:/run/php/php8.4-fpm.sock;
    }
}
```

Validasi dan reload:
```bash
ln -s /etc/nginx/sites-available/site1.local /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
```

---

## 2. MariaDB Least-Privilege Setup
Amankan instalasi awal dengan `mariadb-secure-installation`, lalu buat database dan user aplikasi khusus (jangan gunakan `root` untuk aplikasi web):

```sql
CREATE DATABASE app_skillspassport;
CREATE USER 'appuser'@'localhost' IDENTIFIED BY 'StrongPassHere!';
GRANT ALL PRIVILEGES ON app_skillspassport.* TO 'appuser'@'localhost';
FLUSH PRIVILEGES;
```

---

## 3. SSL/HTTPS Internal (Self-Signed dengan SAN)
Untuk domain internal (`.local`) yang tidak dapat menggunakan `certbot`, buat sertifikat *self-signed* dengan **Subject Alternative Name (SAN)**:

```bash
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout /etc/ssl/private/site1.key \
  -out /etc/ssl/certs/site1.crt \
  -subj "/CN=site1.local" \
  -addext "subjectAltName=DNS:site1.local,DNS:site2.local"
```

Uji endpoint HTTPS:
```bash
curl -kI https://site1.local
```
Setelah stack berjalan normal, verifikasi flag pada `/root/flag.txt`.
