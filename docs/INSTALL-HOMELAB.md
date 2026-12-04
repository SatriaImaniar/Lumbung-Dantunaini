# Lumbung — Panduan Instalasi Home Lab (`INSTALL-HOMELAB.md`)

---

## 1. Kebutuhan Perangkat

- Mini PC / Raspberry Pi / server rumah (RAM minimal 2 GB, disarankan 4 GB; arsitektur x86_64 atau ARM64).
- Docker + Docker Compose v2.
- Domain di Cloudflare (untuk akses luar rumah via Cloudflare Tunnel).

---

## 2. Langkah Instalasi Awal

1. **Siapkan rahasia dan kunci enkripsi:**
   ```sh
   ./deploy/generate-secrets.sh
   ```
   - Simpan **`AGE PRIVATE KEY`** dan **`ENCRYPTION_KEYS`** di tempat aman **di luar server** (password manager / catatan fisik).
   - Skrip otomatis menguji dekripsi `verify.txt.age` untuk memastikan private key bekerja.

2. **Buat berkas `.env`:**
   Salin `.env.example` menjadi `.env` lalu tempel hasil output `generate-secrets.sh`, `APP_DOMAIN=lumbung.satriaimaniar.my.id`, dan `TUNNEL_TOKEN`.

3. **Jalankan layanan:**
   ```sh
   docker compose -f deploy/docker-compose.yml --profile tunnel up -d
   ```

4. **Jalankan migrasi database & buat akun Pemilik pertama:**
   - Cek token setup sekali pakai (berlaku 60 menit) di log container:
     ```sh
     docker logs lumbung-app
     ```
   - Buka `https://lumbung.satriaimaniar.my.id/setup` melalui browser.

---

## 3. Rantai Proxy, CGNAT, & Cloudflare Tunnel

### Mengecek Apakah ISP Memakai CGNAT
1. Cek IP publik WAN di halaman status router rumah Anda.
2. Bandingkan dengan IP publik yang terlihat di `https://ifconfig.me`.
3. Jika berbeda (atau IP WAN router berada di rentang `100.64.0.0/10` / `10.x.x.x`), ISP Anda memakai **CGNAT** sehingga port-forwarding biasa tidak akan berfungsi dari luar rumah.

### Konfigurasi Cloudflare Tunnel (`home-server`)
- Gunakan tunnel yang sudah ada (`home-server`) dengan menambahkan Public Hostname baru:
  - **Hostname:** `lumbung.satriaimaniar.my.id`
  - **Service:** `http://caddy:80` (jaringan internal Docker, bukan `0.0.0.0`).
- **Cloudflare Access (Wajib):** Aktifkan kebijakan Access (email whitelist + OTP) di depan `lumbung.satriaimaniar.my.id` sebagai lapisan autentikasi pertama sebelum login aplikasi.
- **Rantai IP tepercaya (`D-017`):**
  `Client -> Cloudflare -> cloudflared -> Caddy (trust subnet Docker + CF-Connecting-IP) -> app (TRUSTED_PROXIES=subnet Caddy)`.

### Alternatif: Tailscale
Jika tidak ingin membuka akses melalui Cloudflare, jalankan container tanpa `--profile tunnel` dan akses melalui Tailscale Serve/HTTPS internal.

---

## 4. Uji Restore Backup Manual (Kuartalan)

Setiap 3 bulan sekali, Pemilik dianjurkan menguji pemulihan backup:
1. Unduh berkas `.sql.gz.age` terbaru dari `/backups`.
2. Dekripsi di komputer lokal dengan private key `age`:
   ```sh
   age -d -i lumbung-age.key lumbung-YYYYMMDD-HHMMSS.sql.gz.age | gunzip > restore.sql
   ```
3. Muat `restore.sql` ke database PostgreSQL uji dan pastikan data terbaca normal.
