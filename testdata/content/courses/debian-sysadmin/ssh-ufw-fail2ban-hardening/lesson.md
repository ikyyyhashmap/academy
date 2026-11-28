# SSH, UFW & Fail2Ban Server Hardening

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 4, Unit 9, PA-04, PA-09)**.

## 1. Hardening SSH (`/etc/ssh/sshd_config`)
- Ubah port default `22` → `2222` untuk mengurangi noise scanner otomatis.
- Nonaktifkan login root (`PermitRootLogin no`) dan gunakan autentikasi berbasis SSH key (`PubkeyAuthentication yes`, `PasswordAuthentication no`).
- Uji koneksi sebelum menutup sesi lama: `ssh -p 2222 charly@192.168.10.10`.

## 2. Firewall UFW
Aktifkan kebijakan default-deny untuk koneksi masuk dan hanya buka port layanan yang dibutuhkan:
```bash
ufw default deny incoming
ufw default allow outgoing
ufw allow 2222/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw enable
```

## 3. Fail2Ban & Verifikasi
Pada Debian 13 (Trixie), gunakan backend `systemd` (`journalctl`, bukan `/var/log/auth.log`):
```bash
fail2ban-client status sshd
journalctl -u ssh -p err -b
```
Setelah verifikasi, baca flag di `/root/flag.txt` pada target.
