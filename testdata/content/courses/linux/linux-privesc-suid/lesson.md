# SUID Binary Audit & Privilege Escalation

## Tujuan Pembelajaran
- Memahami perbedaan **Real UID (RUID)**, **Effective UID (EUID)**, dan **Saved SUID** pada proses Linux.
- Mengidentifikasi binary dengan permission bit **SUID (`4000`)** atau **SGID (`2000`)** yang berisiko tanpa menimbulkan noise.
- Mengeksploitasi misconfiguration SUID untuk membaca flag dinamis di `/root/flag.txt` serta memahami cara mitigasinya menggunakan **Linux Capabilities**.

---

## 1. Konsep Dasar SUID & Capabilities
Ketika sebuah binary memiliki bit `s` pada owner (`-rwsr-xr-x`, mode `4755`), kernel Linux menjalankan proses tersebut dengan **EUID = pemilik file** (biasanya `root`), bukan EUID user yang memanggilnya.

| Mekanisme | Hak Akses | Risiko Keamanan |
| :--- | :--- | :--- |
| **SUID Root (`4755`)** | Penuh (`EUID=0`) | Jika binary bisa menjalankan shell/sub-command (`-exec`, `!sh`, editor), user biasa langsung mendapat akses root. |
| **POSIX Capabilities** | Granular (`cap_net_raw`, `cap_net_bind_service`) | Jauh lebih aman karena membatasi syscall tertentu saja tanpa memberikan `EUID=0` penuh. |

---

## 2. Langkah Enumerasi
Mulai dengan mengecek identitas user saat ini, lalu cari seluruh file reguler dengan bit SUID:

```bash
id
find / -perm -4000 -type f 2>/dev/null
```

Periksa binary yang tidak biasa atau binary standar yang seharusnya tidak memiliki bit SUID root (seperti `/usr/bin/find`, `vim`, `python3`, atau `tar`).

---

## 3. Eksploitasi & Pengambilan Flag
Jika `/usr/bin/find` memiliki bit SUID root, parameter `-exec` akan mewarisi `EUID=0` dan dapat membaca file yang hanya boleh diakses `root`:

```bash
ls -la /usr/bin/find
/usr/bin/find . -exec cat /root/flag.txt \;
```

> **Catatan Keamanan Lab:** Flag pada `/root/flag.txt` dibuat secara dinamis per `(user_id, unit_id, instance_id)` menggunakan HMAC-SHA256 dan hanya dapat dibaca oleh `root` (`chmod 0400`).

---

## 4. Remediasi (Best Practice Production)
1. Cabut bit SUID dari binary yang tidak memerlukannya:
   ```bash
   chmod u-s /usr/bin/find
   ```
2. Gunakan `setcap` alih-alih SUID root bila hanya butuh izin spesifik (misalnya `cap_net_raw+ep` untuk `ping` atau `tcpdump`).
3. Audit berkala dengan `find / -xdev \( -perm -4000 -o -perm -2000 \) -type f 2>/dev/null`.
