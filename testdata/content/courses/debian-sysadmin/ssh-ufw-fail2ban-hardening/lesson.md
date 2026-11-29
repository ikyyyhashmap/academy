# SSH, UFW & Fail2Ban Server Hardening

Diadaptasi dari **Jobsheet Sistem Administrator Debian (Unit 4, Unit 9, PA-04, PA-09)**.

---

## 1. Hardening SSH (`/etc/ssh/sshd_config`)
Ubah konfigurasi SSH agar tidak menggunakan port default dan menolak login password maupun `root`:

```ini
Port 2222
PermitRootLogin no
PubkeyAuthentication yes
PasswordAuthentication no
AllowUsers charly
```

Selalu validasi sintaks sebelum reload agar tidak terkunci dari server:
```bash
sshd -t && systemctl reload ssh
ssh -p 2222 charly@192.168.10.10
```

---

## 2. Firewall UFW (Default-Deny)
Terapkan kebijakan *default-deny* untuk trafik masuk dan hanya buka port layanan produksi (`2222`, `80`, `443`):

```bash
ufw default deny incoming
ufw default allow outgoing
ufw allow 2222/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw enable
ufw status verbose
```

---

## 3. Fail2Ban pada Debian 13 (Trixie)
Debian 13 tidak lagi memakai `/var/log/auth.log` secara default, melainkan **systemd journal**. Pastikan `/etc/fail2ban/jail.local` menggunakan `backend = systemd`:

```ini
[sshd]
enabled  = true
port     = 2222
backend  = systemd
maxretry = 3
bantime  = 15m
```

Verifikasi status jail dan log:
```bash
fail2ban-client status sshd
journalctl -u ssh -p err -b
```

> **Catatan:** Setelah seluruh hardening terverifikasi, baca flag di `/root/flag.txt` pada target.
