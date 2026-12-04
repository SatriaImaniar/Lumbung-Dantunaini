# Lumbung — Ringkasan Proyek untuk Agent

> **Lumbung** adalah nama sementara. Nama aplikasi dapat diganti lewat satu file
> konfigurasi (`internal/platform/config`).

## Apa Ini?
Aplikasi web self-hosted untuk manajemen peternakan, pertanian, dan inventori
(stok barang) dalam satu tempat. Mendukung **semua** jenis hewan ternak dan
tanaman — pengguna bisa menambah jenis baru sendiri.

## Pengguna Utama
- Pemilik usaha dan pekerja kandang/kebun di Indonesia.
- Banyak yang kurang terbiasa dengan teknologi, berusia lanjut, memakai HP
  Android murah dengan sinyal lemah.
- Satu pemilik bisa punya beberapa lokasi usaha (multi-farm).
- Aplikasi di-host sendiri di home lab (mini PC / Raspberry Pi / server rumah).

## Tech Stack
| Komponen        | Teknologi                                      |
|-----------------|-------------------------------------------------|
| Backend         | Go (binary statis), chi router                 |
| Template UI     | templ                                           |
| Interaktivitas  | HTMX + Alpine.js (CSP build)                   |
| Styling         | Tailwind CSS (standalone CLI, tanpa Node.js)    |
| Database        | PostgreSQL 16 (alpine), pgx + sqlc, goose      |
| Sesi            | Server-side sessions di PostgreSQL              |
| Auth            | Argon2id, TOTP 2FA                              |
| Grafik          | uPlot atau Chart.js (self-hosted)               |
| Ikon            | Lucide / Phosphor SVG sprite (self-hosted)      |
| Font            | Atkinson Hyperlegible + serif hangat            |
| Laporan         | PDF + Excel/CSV (excelize)                      |
| Scheduler       | robfig/cron + tabel jobs PostgreSQL             |
| Container       | Docker Compose: app, postgres, caddy, backup    |

## Aturan Wajib
Lihat `.agents/rules/lumbung-rules.md` — aturan tersebut **selalu aktif**.

## Struktur Proyek
```
/cmd/lumbung            → titik masuk aplikasi
/internal/auth          → login, sesi, 2FA, RBAC
/internal/farm          → lokasi usaha, kandang, lahan
/internal/livestock     → hewan, kelompok, kesehatan, reproduksi
/internal/crops         → tanaman, siklus tanam, panen
/internal/inventory     → barang, lot, pergerakan stok, supplier
/internal/finance       → transaksi, penjualan, HPP, laporan
/internal/tasks         → jadwal, pengingat, notifikasi
/internal/audit         → log aktivitas (append-only)
/internal/platform      → config, db, logger, middleware, i18n
/web/templates          → komponen templ
/web/static             → css, js, font, ikon, gambar
/db/migrations          → file migrasi goose
/db/queries             → file query sqlc
/deploy                 → docker-compose.yml, Caddyfile, skrip backup
/docs                   → dokumentasi
```

## Modul Utama
1. **Beranda (Dashboard)** — tugas hari ini, peringatan, tombol aksi cepat
2. **Lokasi & Fasilitas** — multi-farm, kandang, lahan, gudang
3. **Peternakan** — per ekor & per kelompok, event, kesehatan, reproduksi, pakan
4. **Pertanian** — siklus tanam, kegiatan, panen, hama
5. **Inventori** — lot/batch, ledger stok, FEFO, opname, supplier, QR
6. **Keuangan** — transaksi, penjualan, HPP, nota PDF, laporan
7. **Tugas & Pengingat** — kalender, notifikasi
8. **Pengaturan** — pengguna, RBAC, backup, impor/ekspor

## Prioritas Desain
- UX untuk pengguna gaptek: tombol besar, bahasa sederhana, mode sederhana
- PWA + offline (form harian bisa diisi tanpa internet)
- Tema terang dan gelap (nuansa alam: hijau daun, cokelat tanah, krem)
- Aksesibilitas WCAG AA
- Self-hosted, tanpa ketergantungan internet

## Fase Pengerjaan
0. Perencanaan (plan + ERD + design system)
1. Fondasi (proyek, Docker, DB, auth, layout, tema)
2. Data induk & onboarding
3. Inventori/Stok
4. Peternakan
5. Pertanian
6. Keuangan & penjualan
7. Tugas, pengingat, PWA, offline
8. Hardening, dokumentasi, audit akhir
9. Opsional (sensor, cuaca, asal-usul produk)

## Perintah Makefile
```
make dev       → jalankan development server
make test      → jalankan semua test
make build     → build binary
make up        → docker compose up
make backup    → backup database
make restore   → restore database
```
