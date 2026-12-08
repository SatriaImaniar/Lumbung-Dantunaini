# Keputusan dan Asumsi Proyek Lumbung

> Dokumen ini mencatat keputusan desain dan asumsi yang diambil selama
> pengembangan. Setiap keputusan diberi nomor dan tanggal.

---

## D-001: Skala Target Instalasi (2026-11-27)
**Konteks:** Perlu menentukan target skala untuk indexing dan tuning PostgreSQL.
**Keputusan:** Target skala sedang — 5–20 farm, 10–50 pengguna per instalasi.
**Dampak:** Index dirancang untuk skala ini. PostgreSQL dituning untuk RAM 2–4 GB.

## D-002: Bootstrap Admin (2026-11-27)
**Konteks:** Bagaimana akun Pemilik pertama dibuat saat instalasi baru.
**Keputusan:** Dua metode: form setup (memerlukan token sekali pakai di log
container) dan CLI cadangan (`make create-admin`).
**Direvisi oleh:** D-027.

## D-003: Font Judul — Fraunces (2026-11-27)
**Konteks:** Pemilihan font serif hangat untuk judul halaman.
**Keputusan:** **Fraunces**, subset Latin + Latin Extended, variabel `SOFT=0`
(rendah), `WONK=0` (nonaktif), bobot 500–700. Di-host mandiri.
**Lihat juga:** D-029 untuk font isi teks.

## D-004: Set Ikon — Lucide (2026-11-27)
**Konteks:** Pemilihan set ikon SVG yang konsisten.
**Keputusan:** Lucide icons, di-host mandiri sebagai SVG sprite.

## D-005: Library Grafik — uPlot (2026-11-27)
**Konteks:** Pemilihan library grafik untuk dashboard dan laporan.
**Keputusan:** uPlot (~35 KB, performa tinggi). Dimuat hanya di halaman yang
membutuhkan grafik dan wajib diuji agar berjalan di bawah CSP ketat (`style-src 'self'`,
mengandalkan CSSOM tanpa atribut `style="..."` di HTML).

## D-006: Domain dan HTTPS (2026-11-27)
**Konteks:** Bagaimana aplikasi diakses.
**Keputusan:**
- Domain dikonfigurasi lewat `.env` (`APP_DOMAIN`), tanpa hardcode. Memakai
  subdomain dari domain yang sudah ada (domain utama tidak disentuh).
- Akses lokal tetap bisa sebagai cadangan.
- **HTTPS valid wajib** di semua mode (service worker, kamera, scan QR).
- Caddy menangani sertifikat (Let's Encrypt untuk domain, internal CA untuk lokal).

## D-007: Backup Terenkripsi — age (2026-11-27)
**Konteks:** Pemilihan metode enkripsi backup.
**Keputusan:** `age` + `rclone` opsional untuk salinan luar rumah.
**Direvisi oleh:** D-025.

## D-008: Akses dari Luar Rumah (2026-11-27)
**Konteks:** Bagaimana mengakses aplikasi dari luar jaringan rumah.
**Keputusan:** **Cloudflare Tunnel** jalur utama (aman dari CGNAT ISP rumahan).
**Tailscale** sebagai alternatif. Dokumentasi `docs/INSTALL-HOMELAB.md`
mencakup langkah mengecek apakah ISP memakai CGNAT.

## D-009: Offline Cache — Data Acuan (2026-11-27)
**Konteks:** Apa saja yang di-cache untuk mode offline.
**Keputusan:** Aset statis + **data acuan ringan** (daftar hewan, barang,
kandang, dan lahan terakhir). Status koneksi ditampilkan jelas di aplikasi:
`"Online"` / `"Offline — N catatan menunggu dikirim"`.
**Lihat juga:** D-026 untuk keamanan antrian IndexedDB.

## D-010: Mata Uang — Rupiah BIGINT (2026-11-27)
**Keputusan:** Default Rupiah (Rp), format `"Rp 1.250.000"`. Nominal total uang
disimpan sebagai `BIGINT` (tanpa desimal).
**Direvisi oleh:** D-022.

## D-011: Zona Waktu (2026-11-27)
**Keputusan:** Default `Asia/Jakarta` (WIB), dapat diubah ke WITA atau WIT per
farm. Semua timestamp disimpan di DB sebagai `TIMESTAMPTZ` (UTC), ditampilkan
sesuai zona waktu farm.

---

## D-012: HST — Hitung di Query (2026-11-27)
**Konteks:** `CURRENT_DATE` tidak immutable sehingga `GENERATED ALWAYS AS ... STORED`
akan ditolak PostgreSQL saat migrasi.
**Keputusan:** HST dihitung saat query atau melalui SQL view:
`(COALESCE(actual_harvest, CURRENT_DATE) - plant_date)`. Kolom `hst` dihapus
dari tabel `crop_cycles`.

## D-013: RLS Per-Transaksi, Default-Deny (2026-11-27)
**Konteks:** `SET` tingkat sesi tidak aman saat memakai connection pool (`pgxpool`).
**Keputusan:**
- Setiap HTTP request berjalan dalam transaksi DB dan memakai
  `SELECT set_config('app.current_farm_id', $1, true)` (lokal ke transaksi).
- Policy wajib memakai fungsi helper `STABLE`:
  `app_current_farm_id()` dan `app_current_user_id()` yang di dalamnya memakai
  `NULLIF(current_setting(..., true), '')::uuid` (karena setelah transaksi selesai,
  `current_setting` dapat mengembalikan string kosong `''` yang gagal di-cast ke UUID).
- Policy dipanggil sebagai `(SELECT app_current_farm_id())` agar PostgreSQL
  initPlan mengevaluasi sekali per query, bukan per baris.
- Semua policy penulisan memiliki `WITH CHECK`.
- Semua tabel ber-RLS mengaktifkan `ALTER TABLE ... FORCE ROW LEVEL SECURITY`.
- Aplikasi WAJIB memverifikasi membership aktif user pada `farm_id` sebelum
  mengeset `app.current_farm_id`.
- Integration test wajib: satu koneksi dipakai bergantian untuk farm A lalu farm B
  tidak boleh membocorkan data, dan tanpa setting config hasil query wajib 0 baris.

## D-014: RLS Tabel Auth & Fungsi SECURITY DEFINER (2026-11-27)
**Konteks:** Tabel `users`, `sessions`, `memberships`, `setup_tokens`, dan
`login_attempts` tidak memiliki `farm_id`, sedangkan `audit_log.farm_id` nullable.
Selain itu, saat login/validasi sesi, identitas user belum diketahui.
**Keputusan:**
1. **Fungsi helper sesi:**
   ```sql
   CREATE FUNCTION app_current_user_id() RETURNS UUID LANGUAGE sql STABLE AS $$
       SELECT NULLIF(current_setting('app.current_user_id', true), '')::uuid;
   $$;
   CREATE FUNCTION app_current_farm_id() RETURNS UUID LANGUAGE sql STABLE AS $$
       SELECT NULLIF(current_setting('app.current_farm_id', true), '')::uuid;
   $$;
   ```
2. **Kebijakan RLS tabel auth:**
   - `users`: `USING (id = (SELECT app_current_user_id())) WITH CHECK (id = (SELECT app_current_user_id()))`.
   - `sessions`: `USING (user_id = (SELECT app_current_user_id())) WITH CHECK (user_id = (SELECT app_current_user_id()))`.
   - `memberships`: `FOR SELECT USING (user_id = (SELECT app_current_user_id()))`.
   - `setup_tokens` & `login_attempts`: RLS aktif dengan default-deny untuk query langsung (`USING (false)`).
   - `audit_log`: `FOR SELECT USING (farm_id = (SELECT app_current_farm_id()) OR (farm_id IS NULL AND user_id = (SELECT app_current_user_id())))`.
3. **Pencarian sebelum identitas diketahui & aksi admin:**
   Menggunakan fungsi `SECURITY DEFINER` yang sempit dengan aturan ketat:
   - `SET search_path = pg_catalog, public`
   - Dimiliki oleh role non-superuser (`lumbung_migrator`)
   - `REVOKE EXECUTE ON FUNCTION ... FROM PUBLIC`
   - `GRANT EXECUTE ON FUNCTION ... TO lumbung_app`
   Daftar fungsi: `auth_find_user_for_login`, `auth_get_session_by_token`,
   `auth_cleanup_expired_sessions`, `auth_record_login_attempt`,
   `auth_check_login_rate_limit`, `auth_cleanup_login_attempts`,
   `setup_has_users`, `setup_create_initial_admin`, `admin_create_user`,
   `admin_list_farm_users`, `admin_update_user_status`, `admin_reset_user_password`.
   Daftar lengkap beserta hak aksesnya didokumentasikan di `docs/SECURITY.md`.
4. **Alur request:** set `app.current_user_id` (atau panggil fungsi login) →
   verifikasi sesi/membership → `set_config('app.current_farm_id', farm_id, true)` → query.

## D-015: Stok — Base Unit, Lot Wajib, Biaya Per-Lot, & Append-Only (2026-11-27)
**Konteks:** Menjumlah satuan campuran menghasilkan stok salah; perlu jalur
tunggal untuk FEFO dan HPP serta mencegah stok minus atau nilai historis berubah.
**Keputusan:**
- `stock_movements.quantity` **SELALU disimpan dalam `base_unit`** item.
  `display_quantity` dan `display_unit` menyimpan input asli untuk tampilan.
- **`stock_movements.lot_id` bersifat `NOT NULL`**, dan **SETIAP transaksi stok masuk**
  (`purchase`, `opening_balance`, `production`) **SELALU membuat baris `lots` BARU**
  — baik untuk barang kedaluwarsa maupun non-kedaluwarsa (`expiry_date` boleh `NULL`).
  Konsep "Lot Umum" tunggal dihapus (lihat **D-032**) agar harga beli per-lot tetap akurat.
  Urutan pemakaian: **FEFO** (`expiry_date ASC NULLS LAST`) lalu **FIFO** (`created_at ASC`).
- **Biaya per-lot (menggantikan rata-rata bergerak):** Setiap lot mencatat
  `total_cost BIGINT` dan `unit_price NUMERIC(14,4)` (`total_cost / initial_qty`).
  Saat pemakaian stok (`use`/`sell`), baris `stock_movements` menyimpan **snapshot
  biaya** pada kolom `cost BIGINT` berdasarkan lot yang diambil.
  **HPP = `SUM(cost)` pada `stock_movements`**, bukan dihitung ulang dari `lots`
  di kemudian hari, sehingga nilai historis tidak berubah.
  *(Catatan: keputusan ini sengaja menggantikan metode "rata-rata bergerak" di
  spesifikasi awal Bagian 6.5 agar selaras dengan pelacakan FEFO per-lot).*
- **Ledger immutable:** `REVOKE UPDATE, DELETE ON stock_movements FROM lumbung_app`.
  Koreksi stok hanya lewat entry baru bertipe `adjustment`.
- Tambah `movement_type`: `opening_balance` (stok awal) dan `production`
  (hasil panen/telur/susu masuk ke stok).
- **Integritas `lots.remaining_qty`:** memiliki `CHECK (remaining_qty >= 0)`.
  `REVOKE UPDATE ON lots FROM lumbung_app; GRANT UPDATE (status, updated_at) ON lots TO lumbung_app;`
  sehingga `lumbung_app` tidak bisa mengubah `remaining_qty` secara langsung.
  Trigger `update_lot_remaining()` berjalan sebagai `SECURITY DEFINER`
  (`SET search_path = pg_catalog, public`) dan hanya mengubah `remaining_qty`
  di dalam transaksi yang sama saat `INSERT` ke `stock_movements`.
- **FEFO concurrency:** konsumsi stok memakai `SELECT id, remaining_qty, unit_price FROM lots ... ORDER BY expiry_date ASC NULLS LAST, created_at ASC FOR UPDATE`.
- Integration test wajib: `SUM(stock_movements.quantity WHERE lot_id = X) = lots.remaining_qty`.

## D-016: Argon2id — Tuning Server Kecil (2026-11-27)
**Konteks:** Parameter 64 MiB × parallelism 4 pada 10 login bersamaan memakai
ratusan MB hingga GB RAM di mini PC / Raspberry Pi.
**Keputusan:** Parameter Argon2id: `m = 46 MiB` (47104 KiB), `t = 2`, `p = 1`,
`keyLen = 32` (memenuhi rekomendasi OWASP). Dilindungi semaphore maksimal **2**
operasi hashing bersamaan (puncak RAM ≈ 92 MiB).

## D-017: Rate Limit & Rantai Proxy (2026-11-27)
**Keputusan:**
- **Tanpa `sleep` di handler:** agar goroutine dan koneksi HTTP tidak tertahan.
  Jika melewati batas percobaan gagal, balas **`429 Too Many Requests`** dengan
  header **`Retry-After`** (detik) dan pesan ramah dalam bahasa Indonesia.
- **Rate limit persisten di DB:** tabel `login_attempts` (diakses via fungsi
  `SECURITY DEFINER`), dibersihkan berkala (> 24 jam). Delay dihitung per
  kombinasi `(ip_address, username)` secara bertahap setelah 5 gagal:
  `2^(n-5)` detik, maks 15 menit. Pemilik tidak terkunci total dari IP lain.
- **Rantai proxy tepercaya:** `client → Cloudflare → cloudflared → Caddy → app`.
  - Caddy mengonfigurasi `trusted_proxies` ke subnet Docker container `cloudflared`
    dan `client_ip_headers CF-Connecting-IP`.
  - Aplikasi Go (`app`) **HANYA mempercayai IP Caddy** (melalui env `TRUSTED_PROXIES`
    berisi IP/subnet Caddy) dan membaca `X-Forwarded-For` / `X-Real-IP` hasil
    sanitasi Caddy. Aplikasi dilarang membaca `CF-Connecting-IP` secara langsung
    atau dari sumber tak tepercaya.
  - Panduan lengkap didokumentasikan di `docs/INSTALL-HOMELAB.md`.

## D-018: CSP Ketat & Pengaturan Tema Tanpa Kedipan (2026-11-27)
**Keputusan:**
- **Daftar CSP lengkap:**
  ```text
  default-src 'none';
  script-src 'self';
  style-src 'self';
  img-src 'self' data: blob:;
  font-src 'self';
  connect-src 'self';
  manifest-src 'self';
  worker-src 'self';
  base-uri 'none';
  form-action 'self';
  object-src 'none';
  frame-ancestors 'none';
  ```
  - `blob:` pada `img-src` dibutuhkan untuk pratinjau foto kamera dan gambar
    dalam antrian offline.
  - Host tile peta ditambahkan ke `img-src` / `connect-src` **HANYA** jika
    fitur peta opsional diaktifkan melalui konfigurasi.
  - Tanpa `'unsafe-inline'`, tanpa `'unsafe-eval'`, tanpa nonce.
- **Tidak ada atribut `style="..."` di HTML:** progress bar, kapasitas, dan bar
  stok memakai `<meter>` / `<progress>` native atau kelas CSS bertingkat.
- **Tema tanpa JS & tanpa kedipan:**
  - Default (cookie `theme` kosong / pilihan `system`): server merender `<html>`
    **tanpa** atribut `data-theme`. CSS memakai `:root:not([data-theme])`
    dengan `@media (prefers-color-scheme: dark)` agar otomatis mengikuti
    pengaturan perangkat.
  - Pilihan manual merender `<html data-theme="light">` atau `<html data-theme="dark">`.
  - CSS mendefinisikan `color-scheme`, dan `<head>` menyertakan
    `<meta name="color-scheme" content="light dark">` serta `<meta name="theme-color">`.
  - Tombol tema menulis cookie lewat `POST /preferences/theme` (HTMX atau form POST
    biasa, sekaligus memperbarui `users.theme` jika sedang login) dan opsional
    file JS eksternal untuk umpan balik instan.
- **HTMX & Alpine CSP:**
  - HTMX dikonfigurasi via meta tag eksternal: `includeIndicatorStyles=false`,
    `allowEval=false`. Dilarang memakai `hx-on` atau filter berbasis ekspresi.
  - `@alpinejs/csp`: seluruh logika didaftarkan lewat `Alpine.data()` di file JS
    eksternal; atribut HTML hanya memanggil nama komponen (mis. `x-data="eggForm"`).
  - Halaman uji CSP khusus dibuat di Fase 1 untuk memverifikasi uPlot, HTMX, dan
    Alpine CSP di bawah header CSP ketat di atas.

## D-019: Unique Constraint Per Farm (2026-11-27)
**Keputusan:**
- `animals`: `UNIQUE(farm_id, tag_number) WHERE deleted_at IS NULL AND tag_number IS NOT NULL`
- `animals`: `UNIQUE(farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL`
- `items`: `UNIQUE(farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL`
- `sales`: `UNIQUE(farm_id, invoice_number) WHERE deleted_at IS NULL AND invoice_number IS NOT NULL`

## D-020: UUIDv7, Idempotency Offline, & Deteksi Konflik (2026-11-27)
**Keputusan:**
- PK memakai **UUIDv7** yang dibuat di aplikasi Go atau client offline (bukan
  `DEFAULT` DB, meski fallback DB tetap ada).
- Client offline menyertakan `id` UUIDv7 dan payload hash/data. Saat sinkronisasi
  memakai `INSERT ... ON CONFLICT (id) DO NOTHING`:
  - Jika 0 baris disisipkan (`rowsAffected == 0`), server **wajib memeriksa** baris
    yang sudah ada: jika `farm_id`, `created_by`, dan isi payload cocok, anggap
    retry idempoten yang sukses; jika berbeda farm/user atau berbeda isi, balas
    **`409 Conflict`**.
- **Validasi UUIDv7 di server:** tolak UUID selain versi 7 (`version == 7`,
  variant RFC 9562), tolak timestamp > 15 menit di masa depan, atau > 90 hari
  di masa lampau untuk pembuatan catatan offline baru.

## D-021: Tabel Units & Integritas Satuan (2026-11-27)
**Keputusan:**
- Tabel `units` per farm menyimpan `name`, `symbol`, `dimension`
  (`mass`/`volume`/`count`/`area`/`length`/`other`), `is_system`, `is_active`.
- `units` memiliki constraint tabel non-parsial `UNIQUE(farm_id, symbol)` agar
  dapat menjadi target Foreign Key (penonaktifan memakai `is_active = false`, bukan
  menghapus satuan yang sudah terpakai).
- **Kolom penentu stok dikunci FK ke `units`:**
  - `items`: `FOREIGN KEY (farm_id, base_unit) REFERENCES units(farm_id, symbol)`
  - `unit_conversions`: composite FK untuk `from_unit` dan `to_unit`
  - `stock_movements`: composite FK untuk `unit` dan `display_unit`
- Kolom satuan non-stok di tabel lain (`facilities.area_unit`, `crop_cycles.area_unit`,
  dll.) tetap `TEXT` yang divalidasi di application layer terhadap tabel `units`
  untuk menghindari FK berlebih di 15+ tabel.

## D-022: Harga, Pembulatan, & Bibit Kelompok (2026-11-27)
**Keputusan:**
- Total uang selalu `BIGINT` Rupiah sebagai sumber kebenaran.
- `lots`: menyimpan `initial_qty`, `total_cost BIGINT`, dan `unit_price NUMERIC(14,4)`
  (`total_cost / initial_qty` saat insert) agar satuan kecil (mis. Rp 125,50/gram)
  tidak terpotong akibat pembulatan integer dini.
- `flocks`: menambahkan `acquisition_cost BIGINT NOT NULL DEFAULT 0` (total harga
  bibit/DOC/benih ikan) dan `unit_cost NUMERIC(14,4)` per ekor awal — komponen
  terbesar HPP kelompok.
- `sale_items`: `unit_price BIGINT` dan `total_price BIGINT` (Rupiah bulat).

## D-023: Arus Kas vs HPP & Kebijakan Biaya Tenaga Kerja / Umum (2026-11-27)
**Keputusan:**
- `transactions` mencatat **arus kas nyata** (`income` / `expense`).
- `transactions` memiliki kolom `cost_kind` dengan nilai:
  `revenue`, `stock_purchase`, `direct_cogs`, `labor`, `overhead`, `capex`, `other`.
- **Pencegahan hitung ganda (double counting):** pembelian barang stok
  (`reference_type = 'purchase'` atau `cost_kind = 'stock_purchase'`) dicatat di
  arus kas pengeluaran, tetapi **DIKECUALIKAN secara eksplisit dari HPP**.
- **Komponen HPP per kelompok / siklus tanam:**
  1. Biaya bibit/induk awal (`flocks.acquisition_cost` atau nilai benih siklus)
  2. Pemakaian stok barang (`SUM(stock_movements.cost)` bertipe `use` yang terkait
     dengan kelompok/siklus tersebut)
  3. Biaya langsung khusus batch (`transactions` dengan `cost_kind = 'direct_cogs'`
     yang ditautkan ke `flock_id` atau `crop_cycle_id`, mis. jasa vaksinasi/panen borongan)
- **Biaya Tenaga Kerja (`labor`) dan Biaya Umum/Overhead (`overhead`, mis. listrik,
  sewa, perbaikan kandang):** dicatat sebagai **Biaya Operasional Usaha** pada
  laporan **Laba/Rugi Usaha** keseluruhan, dan **TIDAK** otomatis dialokasikan ke
  HPP per batch/siklus di Mode Sederhana agar perhitungan HPP tetap transparan
  dan bebas asumsi alokasi yang rumit.

## D-024: AES-GCM Key Versioning (2026-11-27)
**Keputusan:**
- Ciphertext kolom terenkripsi diawali **1 byte versi kunci** (`0x01`, `0x02`, ...).
- Dekripsi membaca byte versi; enkripsi baru memakai kunci versi terbaru.
- Kunci enkripsi wajib di-backup terpisah dari database (hilang = 2FA dan
  nomor HP tidak dapat didekripsi). Didokumentasikan di `docs/SECURITY.md` dan
  `deploy/generate-secrets.sh`.

## D-025: Backup age — Public Key di Server & Verifikasi Restore (2026-11-27)
**Keputusan:**
- Server **hanya menyimpan `age` PUBLIC KEY** untuk mengenkripsi backup harian;
  **PRIVATE KEY disimpan Pemilik di luar server**.
- Karena private key tidak berada di server, uji restore dibagi dua lapisan:
  1. **Uji integritas otomatis harian di server:** memverifikasi header `age` valid,
     kecocokan checksum SHA-256, ukuran file > ambang wajar, dan umur backup terbaru
     <= 26 jam. Statusnya tampil di halaman **Pengaturan > Backup**.
  2. **Uji restore penuh manual per kuartal (3 bulan):** Pemilik mengunduh file
     backup dan mendekripsinya memakai private key ke database uji mengikuti
     panduan langkah demi langkah di `docs/INSTALL-HOMELAB.md`, lalu mencatat
     tanggal uji terakhir di Pengaturan.
- `deploy/generate-secrets.sh` wajib menyuruh Pemilik mencetak/menyimpan private
  key ke password manager dan **memverifikasi bahwa ia berhasil mendekripsi satu
  file contoh** (`verify.txt.age`) sebelum instalasi dinyatakan selesai.

## D-026: Sesi (Idle + Absolut 90 Hari) & Keamanan Antrian Offline (2026-11-27)
**Keputusan:**
- **Masa berlaku idle:** 14 hari jika "Ingat perangkat ini" dicentang, 12 jam jika
  tidak dicentang.
- **Masa berlaku absolut:** maksimal **90 hari** sejak `created_at`
  (`absolute_expires_at`); setelah 90 hari wajib login ulang meski aktif.
- **Re-auth:** meminta password ulang untuk aksi sensitif (kelola user, backup,
  nonaktifkan 2FA, ubah password, hapus permanen).
- **Antrian offline IndexedDB:**
  - Setiap catatan offline diikat ke kunci `(user_id, farm_id)` dan **HANYA**
    dikirim ulang saat `user_id` dan `farm_id` yang sama sedang login. Pengguna
    lain di HP yang sama tidak boleh melihat atau mengirim antrian milik pengguna
    sebelumnya.
  - Tersedia tombol **"Hapus antrian di perangkat ini"** dan **peringatan saat
    logout** apabila masih ada catatan yang menunggu dikirim.
  - Risiko bahwa IndexedDB browser tidak terenkripsi (pada HP yang dipakai
    bergantian) didokumentasikan secara jelas di `docs/SECURITY.md` dan
    `docs/PANDUAN-PENGGUNA.md`.

## D-027: Setup Flow — Token Otomatis, 60 Menit, Lock (2026-11-27)
**Keputusan:**
- `/setup` mengembalikan `404` setelah ada minimal 1 user.
- Token setup sekali pakai dibuat otomatis oleh aplikasi saat startup jika belum
  ada user, dicetak di log container (bukan variabel `.env`).
- Token kedaluwarsa dalam **60 menit**; buat ulang dengan `make create-setup-token`.
- Pembuatan admin memakai PostgreSQL advisory lock (`pg_advisory_xact_lock`)
  agar dua request bersamaan tidak bisa membuat dua admin awal.

## D-028: Infra — Healthcheck Binary, Profile Tunnel (2026-11-27)
**Keputusan:**
- Healthcheck Docker container memakai subcommand binary (`lumbung healthcheck`)
  karena image distroless tidak memiliki `curl` atau shell.
- Caddy memblokir akses publik ke `/healthz` dan `/readyz`.
- Docker Compose menyediakan profile `tunnel` untuk container `cloudflared`.
- Mode pengembangan lokal (`DEV_MODE=true`) mengizinkan HTTP dan nama cookie
  tanpa prefix `__Host-`.

## D-029: Konfirmasi Domain & Tunnel (2026-11-27)
**Merevisi:** D-006, D-008
**Keputusan:**
- Domain: `satriaimaniar.my.id` (DNS dikelola penuh di Cloudflare).
- Subdomain aplikasi: `lumbung.satriaimaniar.my.id` (`APP_DOMAIN` di `.env`).
- Memakai Cloudflare Tunnel yang SUDAH ADA bernama `"home-server"`. Tidak membuat
  tunnel baru. Token dari env `TUNNEL_TOKEN`.
- Public Hostname baru ditambahkan di tunnel tsb: `lumbung.satriaimaniar.my.id`
  → Caddy (jaringan Docker internal, bukan `0.0.0.0`).
- **Cloudflare Access WAJIB** di depan hostname lumbung (daftar email diizinkan +
  OTP email) sebagai lapisan pertama, sebelum login aplikasi (password + 2FA)
  sebagai lapisan kedua.
- Root domain dan subdomain lain (portofolio, drive, dll.) tidak diubah.

## D-030: Role Database untuk Proses Latar Belakang (2026-11-27)
**Keputusan:**
- `lumbung_migrator` (migrasi & seed) dan `lumbung_backup` (baru: hanya `SELECT` +
  `BYPASSRLS`, khusus container backup `pg_dump`) diberi atribut `BYPASSRLS`.
- `lumbung_app` dan `lumbung_readonly` (laporan dalam konteks farm tertentu)
  **tetap tunduk RLS penuh**.
- Scheduler in-process (`robfig/cron`) berjalan sebagai `lumbung_app`:
  - Tugas **PER FARM** (pengingat vaksin, stok menipis, dll.) memproses farm satu
    per satu dan men-set `app.current_farm_id` untuk tiap farm sebelum query.
  - Tugas **LINTAS FARM** (hapus sesi kedaluwarsa, bersihkan notifikasi > 90 hari,
    bersihkan `login_attempts`, hanguskan `setup_tokens`) wajib lewat fungsi
    `SECURITY DEFINER` yang sempit.
- Integration test wajib: `pg_dump` dengan `lumbung_backup` membawa baris dari
  minimal dua farm berbeda.

## D-031: RLS Lintas-Pengguna dalam Satu Farm (2026-11-27)
**Keputusan:**
- `users`: mendapat kebijakan `SELECT` permissive kedua sehingga pengguna dapat
  melihat rekan satu farmnya (`id = (SELECT app_current_user_id()) OR id IN
  (SELECT user_id FROM memberships WHERE farm_id = (SELECT app_current_farm_id()) AND deleted_at IS NULL)`).
- Kolom sensitif `users` (`password_hash`, `totp_secret_enc`, `recovery_codes`,
  `phone_encrypted`) **dicabut** dari hak `SELECT` `lumbung_app` lewat
  column-level `REVOKE SELECT` + `GRANT SELECT (...)`, dan hanya dibaca melalui
  fungsi `SECURITY DEFINER` sempit (`auth_get_credentials_for_login(username)`, dll.).
- `memberships`: mendapat kebijakan `SELECT` permissive tambahan
  `USING (user_id = (SELECT app_current_user_id()))` agar farm switcher dapat
  menampilkan daftar farm milik user **sebelum** farm dipilih (`app.current_farm_id`
  belum di-set).

## D-032: Lot per Pembelian, Bukan Satu Lot Bersama (2026-11-27)
**Konteks:** Satu "Lot Umum" bersama mencampur harga beli berbeda, membatalkan
tujuan D-015 (biaya per-lot akurat).
**Keputusan:** Setiap stok masuk (`purchase`, `opening_balance`, `production`)
selalu membuat baris `lots` baru; `expiry_date` boleh `NULL` untuk barang
non-kedaluwarsa. `lots.is_default` dihapus. Urutan pemakaian: FEFO
(`expiry_date ASC NULLS LAST`) lalu FIFO (`created_at ASC`).

## D-033: Satu Lot = Satu Gudang & Pindah Gudang (2026-11-27)
**Keputusan (Revisi dari D-033 awal):**
- `lots.warehouse_id` bersifat `NOT NULL REFERENCES facilities(id)` — **satu lot
  berada di tepat satu gudang**.
- **Pindah gudang (transfer):** dicatat sebagai:
  1. `stock_movements` bertipe `'transfer_out'` pada lot asal (mengurangi sebagian
     atau seluruh sisa lot asal), DAN
  2. Pembuatan baris **`lots` BARU** di gudang tujuan dengan `unit_price` yang sama
     dan kolom `transferred_from_lot_id` mengarah ke lot asal, disertai
     `stock_movements` bertipe `'transfer_in'`.
- Query FEFO/FIFO langsung pada `lots`:
  `WHERE item_id = $1 AND warehouse_id = $2 AND remaining_qty > 0 ORDER BY expiry_date ASC NULLS LAST, created_at ASC FOR UPDATE`
  — tanpa perlu agregasi lintas tabel.

## D-034: Template Master Spesies/Tanaman Statis di Kode Go (2026-11-27)
**Konteks:** `species` dan `crop_types` memiliki `farm_id NOT NULL`, sehingga
bukan tabel referensi lintas farm.
**Keputusan:** Master template awal (sapi, kambing, ayam, lele, padi, cabai, dll.
beserta jadwal vaksin dan field bawaan) disimpan sebagai **data statis di dalam
kode Go (`embed` JSON/YAML)**, bukan baris database bersama. Wizard onboarding
menyalin data dari embed tersebut ke `species`, `crop_types`, dan
`vaccine_schedules` milik farm baru. Kolom `is_template` pada baris per-farm
menjadi penanda *"berasal dari template"* untuk keperluan Mode Coba-coba.

## D-035: Tipografi Body — Atkinson Hyperlegible Next & Tabular Numerals (2026-11-27)
**Konteks:** Perlu kepastian bobot font yang tersedia dan dukungan angka tabular.
**Keputusan:** Memilih **Atkinson Hyperlegible Next** (variabel font, bobot
200–800 + italic, mendukung OpenType `tnum`).
- Bobot standar yang dipakai di UI: `400` (teks biasa), `600` (label form,
  penekanan halus), `700` (tombol, header tabel, angka utama). Tidak memakai
  bobot di luar kemampuan font atau sintesis palsu.
- `font-variant-numeric: tabular-nums` diaktifkan pada tabel data, nominal Rupiah,
  kuantitas stok, tanggal, badge hitungan, dan input stepper angka.

## D-036: Skala Ukuran Huruf & Area Sentuh Berbasis rem (2026-11-27)
**Konteks:** Pengguna lansia dan pengguna HP lapangan membutuhkan teks dan tombol
yang nyaman tanpa memotong area sentuh saat huruf diperbesar.
**Keputusan:**
- Pilihan ukuran huruf pengguna (`users.font_size`): **Normal (`16px`)**,
  **Besar (`18px`)**, dan **Sangat besar (`20px`)**. Pilihan 14px dihapus.
- `--text-xs` dinaikkan menjadi minimal `0.8125rem` (`13px` pada skala Normal).
- Seluruh ukuran komponen interaktif (tinggi minimum tombol `3rem`, tinggi input
  `3rem`, stepper `3rem`, bottom nav, padding, gap, radius) memakai satuan **`rem`**,
  sehingga area sentuh ikut membesar saat pengguna memilih huruf Besar atau Sangat besar.

## D-037: Navigasi Adaptif, Rail Tablet, & Tempat Sampah (2026-11-27)
**Keputusan:**
- **Jenis usaha farm (`farms.business_focus`):** `livestock`, `crops`, atau `mixed`
  (ditentukan saat onboarding, bisa diubah di pengaturan).
- **Bottom nav HP (`< md`):** 5 slot dengan label `"Menu"` (bukan `"Lainnya"`).
  Menyesuaikan `business_focus`:
  - `livestock`: `[ Beranda ] [ Ternak ] [ + ] [ Stok ] [ Menu ]`
  - `crops`: `[ Beranda ] [ Kebun ] [ + ] [ Stok ] [ Menu ]`
  - `mixed`: `[ Beranda ] [ Ternak ] [ + ] [ Kebun ] [ Menu ]` (`Stok` pindah ke `Menu`)
- **Tablet (`md`–`lg`, 768px–1023px):** memakai **rail ikon 64px (`4rem`)** di kiri
  yang selalu terlihat, disertai tombol buka label/drawer.
- **Tempat Sampah:** selain toast Urungkan 10 detik, data terhapus (soft delete)
  dapat dipulihkan melalui halaman **Tempat Sampah** dengan masa simpan **30 hari**
  sebelum dibersihkan oleh job berkala.

## D-038: Immutability `items.base_unit` (2026-11-27)
**Keputusan:** `items.base_unit` tidak boleh diubah setelah barang memiliki
minimal satu baris di `stock_movements`. Dijaga oleh trigger `BEFORE UPDATE ON items`
(`prevent_base_unit_change()`), karena mengubah satuan dasar akan merusak makna
historis `stock_movements.quantity` yang sudah tersimpan.

## D-039: `stocktake_items.difference` sebagai Generated Column (2026-11-27)
**Keputusan:** `stocktake_items.difference` menggunakan
`NUMERIC(12,3) GENERATED ALWAYS AS (actual_qty - system_qty) STORED`. Berbeda
dengan `crop_cycles.hst`, pengurangan dua kolom tabel bersifat *immutable* dan
sepenuhnya aman di PostgreSQL.

## D-040: Safeguard Pemilik Terakhir Farm (2026-11-27)
**Keputusan:** Sebuah farm tidak boleh kehilangan seluruh membership aktif
berperan `'owner'`. Dijaga di lapisan aplikasi (middleware/handler menolak aksi
menonaktifkan atau menghapus membership `'owner'` terakhir pada suatu farm),
bukan melalui DB constraint, dan akan didokumentasikan di `docs/SECURITY.md`.

## D-041: Pertumbuhan `audit_log` & Rencana Pemantauan Fase 8 (2026-11-27)
**Keputusan:** `audit_log` bersifat append-only tanpa batas retensi otomatis.
Untuk skala target 5–20 farm, partisi tabel belum diperlukan pada Fase 1.
Ukuran tabel dan strategi pengarsipan/partisi dicatat untuk dipantau dan diuji
pada **Fase 8** (hardening & performa).

## D-042: Proteksi `flocks.current_count` & Rekonsiliasi Panen/Produksi (2026-11-27)
**Keputusan:**
- `flocks.current_count` dilindungi seperti `lots.remaining_qty` (kolom dicabut
  dari hak `UPDATE` `lumbung_app`, hanya diubah trigger `SECURITY DEFINER`
  `update_flock_count()` pada `flock_events`).
- Setiap `harvests` dan `production_logs` yang masuk wajib menghasilkan tepat
  satu `stock_movements` bertipe `'production'` yang tertaut lewat
  `reference_type`/`reference_id` (diverifikasi dengan integration test pada Fase 4/5).

## D-043: Kebijakan RLS `audit_log` INSERT & `jobs` FOR ALL (2026-11-27)
**Konteks:** `audit_log` memiliki kebijakan SELECT tetapi tidak INSERT, sehingga
`lumbung_app` tidak bisa menyisipkan log saat `FORCE ROW LEVEL SECURITY` aktif.
`jobs` hanya memiliki kebijakan SELECT (`jobs_read`), sehingga INSERT/UPDATE/DELETE
terblokir default-deny oleh RLS.
**Keputusan:**
- **`audit_log`:** tambah kebijakan `audit_log_insert` (`FOR INSERT`) dengan
  `WITH CHECK (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL)`.
  `UPDATE` dan `DELETE` tetap diblokir lewat `REVOKE`.
- **`jobs`:** ganti `jobs_read` (`FOR SELECT`) menjadi `jobs_isolation` (`FOR ALL`)
  dengan `USING` dan `WITH CHECK`: `farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL`.
  Tugas lintas-farm tetap dibaca lewat fungsi `SECURITY DEFINER` `jobs_get_due_system_wide()`.
- **Integration test wajib:** menyisipkan baris ke `audit_log` dan `jobs` sebagai
  role `lumbung_app` (bukan `lumbung_migrator`) dalam konteks `farm_id` ter-set
  DAN dalam konteks `farm_id` NULL (tugas sistem), serta memverifikasi penolakan
  untuk `farm_id` milik farm lain.

## D-044: CHECK Constraint `event_type` & Penanganan `'count'` (2026-11-27)
**Konteks:** `animal_events.event_type` dan `flock_events.event_type` tidak
memiliki constraint sehingga nilai bebas/typo bisa masuk. Trigger `update_flock_count()`
juga diam-diam mengabaikan event yang tidak dikenali pada cabang `ELSE`.
**Keputusan:**
- **`animal_events`:** `CHECK (event_type IN ('weigh','vaccine','medication','move','note','photo','status_change'))`.
- **`flock_events`:** `CHECK (event_type IN ('mortality','cull','harvest','sell','transfer_out','transfer_in','adjustment','count','weigh_sample','vaccine','medication','move'))`.
  Nilai baru di masa depan ditambah lewat migrasi.
- **Event `'count'` (hitung fisik kelompok):** trigger men-SET `current_count`
  secara absolut (`= NEW.quantity`), bukan delta. Selisih (`previous_count`,
  `new_count`, `diff`) disimpan di `data JSONB` untuk ditampilkan ke pengguna
  (*"Hasil hitung ulang: berkurang 3 ekor dari catatan sistem"*).
- **Whitelist eksplisit non-pengaruh jumlah:** `'weigh_sample'`, `'vaccine'`,
  `'medication'`, `'move'` dilewatkan tanpa mengubah `current_count`.
- **Event tidak dikenal:** `RAISE EXCEPTION` pada cabang `ELSE`.

## D-045: Auto-Depleted Lot & Semantik Lot Transfer (2026-11-27)
**Keputusan:**
- **Auto-depleted:** trigger `update_lot_remaining()` otomatis men-SET
  `status = 'depleted'` saat `remaining_qty` mencapai `0`, dan mengembalikan ke
  `'active'` bila `adjustment` positif menambah sisa stok pada lot `'depleted'`.
- **Lot `transfer_in` (gudang tujuan):**
  - `initial_qty` = jumlah yang ditransfer (bukan `initial_qty` penuh lot asal).
  - `unit_price` disalin dari lot asal (agar HPP tetap akurat).
  - `total_cost` = `round(unit_price * initial_qty)`.
  - `transferred_from_lot_id` mengarah ke lot asal untuk jejak audit.

## D-046: Strategi Hover Tombol Aksen (2026-11-27)
**Konteks:** Hover aksen lebih terang berlawanan arah dengan hover primer/danger
di tema terang, sedangkan membuatnya lebih gelap di tema terang menurunkan kontras
teks gelap (`#1F2A1F`) di bawah WCAG AA.
**Keputusan:** Hover tombol aksen mempertahankan warna latar yang sama (`#C28622`
di tema terang, `#D9A441` di tema gelap) dan memberi penekanan melalui border
`2px solid var(--color-on-accent)` agar kontras tetap ≥ 4.77:1 dan terasa konsisten.

## D-047: Strategi Hover Tombol Aksen — lihat D-046 (duplikasi penomoran, dikosongkan)

## D-048: CSRF — Double-Submit Cookie dengan Rotasi di Titik Sensitif (2026-11-30)
**Merevisi:** D-L (opsi token CSRF di tabel `sessions`, tidak memiliki entri terpisah di dokumen ini)
**Konteks:** Dua opsi dievaluasi:
- Opsi B: token CSRF disimpan sebagai hash SHA-256 di kolom `sessions.csrf_token_hash`
  (membutuhkan migrasi 00004).
- Opsi A: double-submit cookie `__Host-lumbung_csrf` yang sudah diimplementasikan,
  tanpa perubahan skema DB.

**Keputusan: Opsi A** — pertahankan double-submit cookie dengan rotasi token
di titik sensitif.

**Detail implementasi:**
- Cookie: `__Host-lumbung_csrf` di produksi, `lumbung_csrf` saat `DEV_MODE=true`.
- Atribut cookie: `HttpOnly: true`, `Secure: !devMode`, **`SameSite: Lax`**,
  `Path: "/"`.
  - `SameSite=Lax` dipilih (bukan `Strict`) agar navigasi lintas-halaman dari
    bookmark atau link eksternal tetap membawa cookie, sambil tetap memblokir
    cross-site POST. `SameSite=Strict` terlalu agresif untuk aplikasi farm yang
    bisa dibuka dari tautan di pesan WhatsApp atau notifikasi.
- Verifikasi ganda: (1) `Sec-Fetch-Site` / `Origin` header, (2) nilai cookie
  vs nilai yang dikirim form/HTMX.
- **Rotasi token** dilakukan di dua titik sensitif (privilege-change):
  1. Setelah login berhasil (`PostLogin`, sesudah sesi dibuat).
  2. Setelah ganti password berhasil (`PostChangePassword`).
  Fungsi rotasi: `middleware.RotateCSRFToken(w, r, devMode)`.

**Alasan Opsi A atas Opsi B:**
- Ancaman utama yang mendorong Opsi B (subdomain takeover bisa menulis cookie
  ke domain induk) **tidak berlaku** karena cookie memakai prefix `__Host-`.
  Prefix `__Host-` mengharuskan `Secure=true`, `Path=/`, dan melarang atribut
  `Domain=` — sehingga tidak ada subdomain yang bisa menetapkan cookie ini.
- Opsi A tidak memerlukan migrasi DB, tidak menambah kolom ke tabel `sessions`,
  dan tidak mengubah fungsi DB yang sudah ada.
- Rotasi di titik sensitif sudah mencakup kekhawatiran utama tentang CSRF
  setelah eskalasi hak (login dan ganti password).

**Fungsi gosec:** File generated sqlc (`internal/platform/db/sqlc/*.go`) berisi
string SQL yang terdeteksi gosec sebagai G101 (hardcoded credentials) karena
nama-nama seperti `token`, `password`, `secret` muncul di komentar query.
Ini false positive — file tersebut adalah kode generated, bukan kredensial nyata.
Dikecualikan via flag `gosec -exclude-generated` di `make sec`.
Alasan didokumentasikan di sini (bukan hanya `#nosec`) agar tidak ada yang
menghapus flag tersebut tanpa memahami konteksnya.
