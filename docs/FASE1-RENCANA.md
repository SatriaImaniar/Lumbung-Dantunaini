# Lumbung — Rencana Penyelesaian Fase 1

> Dibuat: 2026-11-30 · Versi: **rev 6**
> Dasar audit: pembacaan langsung semua file di repo pada tanggal tersebut.
> Status: **Batch 1 + perbaikan pra-Batch 2 selesai. Menunggu "Lanjut Batch 2".**

---

## Bagian 0 — Rekonsiliasi Skema Database

### Jumlah CREATE TABLE per File Migrasi

| File                          | CREATE TABLE | Tabel                                                                                      |
| ----------------------------- | ------------ | ------------------------------------------------------------------------------------------ |
| `00001_helpers_and_auth.sql`  | **7**        | `farms`, `users`, `memberships`, `sessions`, `login_attempts`, `setup_tokens`, `audit_log` |
| `00002_system_and_master.sql` | **5**        | `attachments`, `settings`, `jobs`, `units`, `transaction_categories`                       |
| `00003_domain_tables.sql`     | **35**       | `facilities` + 34 tabel domain (lihat bawah)                                               |
| **Total migrasi**             | **47**       |                                                                                            |
| `db/schema/schema.sql`        | **13**       | Subset untuk sqlc saja (tidak dijalankan goose)                                            |

> **Catatan 00003:** File ini **tidak kosong** — berisi 840+ baris dan 35 `CREATE TABLE`,
> beserta trigger `update_lot_remaining`, `update_flock_count`, `prevent_base_unit_change`,
> blok RLS `DO $$...$$` untuk 35 tabel domain, dan seksi `+goose Down`.

### Strategi Sinkronisasi `db/schema/schema.sql`

`db/schema/schema.sql` saat ini memuat 13 tabel (semua tabel Auth & System) —
cukup untuk query Fase 1 yang hanya menyentuh tabel auth. Ketika Fase 2 mulai
menambah query untuk tabel domain (inventori, peternakan, pertanian, dll.),
file ini harus diperluas. Dua pilihan:

**Opsi A — Tetap manual dengan checklist (direkomendasikan untuk proyek ini):**
Setiap kali ada query baru di `db/queries/` yang menyentuh tabel yang belum ada
di `db/schema/schema.sql`, tambahkan definisi tabel tersebut (dan FK-nya) ke
`schema.sql` sebelum menjalankan `sqlc generate`. Checklist ditambahkan ke
`db/schema/README.md`. Alasan memilih ini: (1) migrasi goose mengandung banyak
hal yang bukan untuk sqlc (trigger, `DO $$`, `REVOKE`, `GRANT`, `+goose Down`)
yang akan mengacaukan parsing jika di-feed langsung; (2) proyek ini tidak
berubah skema terlalu sering; (3) tidak perlu tooling tambahan.

**Opsi B — Generate otomatis dari migrasi:**
Menulis skrip yang mem-strip kode non-DDL dari file migrasi (direktif goose,
`REVOKE`, `GRANT`, trigger, blok `DO $$`) lalu menggabungkannya menjadi satu
file skema untuk sqlc. Ini lebih aman jangka panjang tapi butuh skrip yang
fragile terhadap format SQL berubah.

**Keputusan saat ini: Opsi A.** Buat `db/schema/README.md` di Batch 2 yang
mendaftar semua 47 tabel beserta status apakah sudah ada di `schema.sql` atau
belum, sebagai checklist yang diperbarui manual.

### Selisih 47 vs "38 Tabel" di ERD

ERD §4 menyebut *"Spesifikasi Lengkap Tabel (38 Tabel)"* namun hitungan aktual
entri tabel di ERD §4.1–§4.7 adalah **47 tabel**, konsisten dengan migrasi.
Angka "38" adalah klaim lama yang tidak diperbarui setelah beberapa revisi ERD
(D-021, D-032, D-033, D-034, D-043, dll.) menambahkan tabel baru. Tidak ada
duplikasi — semua 47 nama unik.

**Daftar 35 tabel di 00003 (domain):**
Fasilitas: `facilities`.
Inventori: `item_categories`, `suppliers`, `items`, `unit_conversions`, `lots`,
`stock_movements`, `stocktakes`, `stocktake_items`.
Peternakan: `species`, `breeds`, `animals`, `flocks`, `animal_events`,
`flock_events`, `health_records`, `breeding_records`, `feeding_logs`,
`production_logs`, `vaccine_schedules`.
Pertanian: `crop_types`, `varieties`, `crop_cycles`, `crop_activities`,
`harvests`, `pest_records`, `weather_logs`.
Keuangan: `transactions`, `customers`, `sales`, `sale_items`, `payables`,
`receivables`.
Tugas & Notifikasi: `tasks`, `notifications`.

---

## Bagian 1 — Audit Status F1-01 s/d F1-38

**Ringkasan (hitungan literal tabel):** ADA/BELUM TERUJI: 33 (28 `F1-*` + 5 sub-task `5b:*`) · SEBAGIAN: 5 (`F1-05`, `F1-20`, `F1-25`, `F1-26`, `F1-35`) · SELESAI: 2 (`F1-28`, `F1-37`) · BELUM: 2 (`F1-36`, `F1-38`) · DITUNDA: 1 (`F1-24`) · TOTAL: 43 baris (37 `F1-*` aktif + 1 ditunda + 5 sub-task `5b:*`)

> **"ADA, BELUM TERUJI"** = kode ada dan terlihat benar, namun belum ada test
> otomatis yang memverifikasi perilakunya. Dianggap selesai hanya setelah
> F1-35/F1-36 lulus.

| ID                          | Task                                                       | Status                | Bukti file / fungsi                                                                                                                                                                                                                                                                                                                                       |
| --------------------------- | ---------------------------------------------------------- | --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **F1-01**                   | Go module + struktur direktori + .gitignore + .env.example | **ADA, BELUM TERUJI** | `go.mod` (module + Go 1.24), `.gitignore`, `.env.example`, `go.sum` (ter-commit sejak e461dd6), `cmd/lumbung/`, `cmd/contrast-check/`, `web/static/{css,js,fonts,icons}/`, `web/templates/` semua ada.                                                                                                                                                    |
| **F1-02**                   | Config loader (APP_NAME configurable)                      | **ADA, BELUM TERUJI** | `internal/platform/config/config.go` — `Load()`, `parseTrustedProxies`, `parseEncryptionKeys`, DEV_MODE. Belum ada `config_test.go`.                                                                                                                                                                                                                      |
| **F1-03**                   | Logger slog JSON                                           | **ADA, BELUM TERUJI** | `internal/platform/logger/logger.go` — `New()` dengan whitelist atribut dan `ReplaceAttr`. Belum ada `logger_test.go`.                                                                                                                                                                                                                                    |
| **F1-04**                   | Docker Compose 4 container + generate-secrets.sh           | **ADA, BELUM TERUJI** | `deploy/docker-compose.yml` (postgres, app, caddy, backup + profile tunnel), `deploy/generate-secrets.sh` (age key + verifikasi dekripsi D-025). Belum pernah dijalankan di mesin target.                                                                                                                                                                 |
| **F1-05**                   | PostgreSQL 4 role + tuning                                 | **SEBAGIAN**          | `deploy/postgres/init-roles.sh` ✅ (4 role, SCRAM-SHA-256). `deploy/postgres/postgresql.conf` ada ✅ — isi tuning RAM 2–4 GB belum diverifikasi apakah lengkap ❌.                                                                                                                                                                                           |
| **F1-06**                   | Goose + sqlc setup, migrasi 47 tabel                       | **ADA, BELUM TERUJI** | 3 file migrasi lengkap (47 tabel, RLS, trigger, fungsi). `sqlc.yaml` diperbarui ke `db/schema/`. `db/schema/schema.sql` sebagai sumber sqlc. `internal/platform/db/sqlc/` ter-generate (4 file: `auth.sql.go`, `db.go`, `models.go`, `querier.go`). Belum ada `Makefile` target `migrate` yang diuji, belum ada seed data.                                |
| **F1-07**                   | RLS policy + audit_log append-only constraint              | **ADA, BELUM TERUJI** | Semua 47 tabel ber-RLS dengan `FORCE ROW LEVEL SECURITY`. Policy `farm_isolation` per ERD. `audit_log`: `REVOKE UPDATE, DELETE` + policy INSERT & SELECT. `jobs` FOR ALL (D-043). Trigger `update_lot_remaining`, `update_flock_count`, `prevent_base_unit_change` ada di 00003. Belum ada integration test yang memverifikasi isolasi (F1-36 belum ada). |
| **F1-08**                   | Argon2id password hashing                                  | **ADA, BELUM TERUJI** | `internal/auth/password.go` — `Hasher` + semaphore=2 (D-016), `m=47104`, `t=2`, `p=1`, `keyLen=32`. Ada `auth_test.go::TestArgon2idHashVerifyAndSemaphore`. Belum `go test` dijalankan secara otomatis.                                                                                                                                                   |
| **F1-09**                   | Login handler + session store                              | **ADA, BELUM TERUJI** | `internal/auth/handlers.go` — `GetLogin`, `PostLogin` (password + 2FA penuh D-E), `PostLogout`, `PostLogoutAll`. `internal/auth/session.go` — `NewSessionToken`, `HashSessionToken`, `SetSessionCookie`, `ClearSessionCookie`, idle/absolut per D-026.                                                                                                    |
| **F1-10**                   | Cookie __Host- + secure flags                              | **ADA, BELUM TERUJI** | `internal/auth/session.go` — `ProdSessionCookieName = "__Host-lumbung_session"`, `Secure: !devMode`, `HttpOnly: true`, `SameSite: Lax`, `Path: "/"`. DEV_MODE memakai nama tanpa prefix (D-028).                                                                                                                                                          |
| **F1-11**                   | Rate limiting + lockout                                    | **ADA, BELUM TERUJI** | `internal/auth/ratelimit.go` — `ComputeRetryAfterSeconds` (D-017, 2^(n-5) capped 900s). Fungsi DB `auth_check_login_rate_limit` ada. `handlers.go::PostLogin` memanggil rate limit dan mengembalikan 429 + `Retry-After`. Ada `auth_test.go::TestRateLimitBackoff`.                                                                                       |
| **F1-12**                   | TOTP 2FA                                                   | **ADA, BELUM TERUJI** | `internal/auth/totp.go` — `GenerateTOTPSecret`, `TOTPProvisioningURI`, `VerifyTOTP` (±30s window), `GenerateRecoveryCodes` (8 kode), `ConsumeRecoveryCode`. `handlers.go` — `Post2FASetup`, `Post2FAConfirm`, `Post2FADisable`. Ada `auth_test.go::TestTOTPRoundTripAndRecoveryCodes`.                                                                    |
| **F1-13**                   | RBAC middleware                                            | **ADA, BELUM TERUJI** | `internal/auth/rbac.go` — `Principal`, `WithPrincipal`, `PrincipalFromContext`, `RequirePermission`, `CanDeactivateOrRemoveMember` (D-040). 4 role + 8 permission. `handlers.go::RequireAuth` inject principal ke context. Ada `auth_test.go::TestRBACAndLastOwnerSafeguard`.                                                                             |
| **F1-14**                   | Bootstrap admin (setup token + CLI)                        | **ADA, BELUM TERUJI** | `handlers.go` — `GetSetup`, `PostSetup` (token 60 menit, advisory lock D-027). `cmd/lumbung/main.go` — subcommand `create-setup-token`, `create-admin`. `EnsureInitialSetupToken` dipanggil saat startup jika belum ada user.                                                                                                                             |
| **F1-15**                   | Audit log helper + middleware                              | **ADA, BELUM TERUJI** | `internal/audit/audit.go` — `Record()` + `sanitizeMap` (whitelist field). `internal/platform/i18n/i18n.go` — `ActionSentence`. Middleware otomatis belum ada — `audit.Record` dipanggil manual dari handler.                                                                                                                                              |
| **F1-16**                   | Font self-hosted                                           | **ADA, BELUM TERUJI** | `web/static/fonts/atkinson-hyperlegible-next.woff2`, `fraunces-600.woff2`, `fraunces-700.woff2` ada. Belum ada `README.txt` (perintah instancing fonttools) dan `LICENSES.txt` (OFL).                                                                                                                                                                     |
| **F1-17**                   | Ikon Lucide SVG sprite self-hosted                         | **ADA, BELUM TERUJI** | `web/static/icons/lucide-sprite.svg` ada. Belum ada `VERSIONS.txt` (versi Lucide + daftar ikon terverifikasi, per rev 4).                                                                                                                                                                                                                                 |
| **F1-18**                   | HTMX + Alpine CSP + uPlot self-hosted                      | **ADA, BELUM TERUJI** | `web/static/js/htmx.min.js`, `alpine-csp.min.js`, `uPlot.iife.min.js`, `app.js` ada. `web/static/css/uPlot.min.css` ada. Belum ada `VERSIONS.txt`.                                                                                                                                                                                                        |
| **F1-19**                   | Layout base.templ                                          | **ADA, BELUM TERUJI** | `web/templates/layout.templ` ada (PageData, UserView, FarmOption). `layout_templ.go` ter-generate. Belum diverifikasi render penuh dengan CSP header.                                                                                                                                                                                                     |
| **F1-20**                   | Navigasi responsif                                         | **SEBAGIAN**          | `layout.templ` ada ✅ — struktur navigasi (sidebar desktop, rail tablet, bottom nav HP per D-037) perlu diverifikasi apakah sudah diimplementasikan di dalam layout atau belum ❌.                                                                                                                                                                          |
| **F1-21**                   | Tema terang/gelap tanpa kedipan                            | **ADA, BELUM TERUJI** | `web/static/css/app.css` ada. Implementasi token terang/gelap perlu diverifikasi terhadap spec `docs/DESIGN.md` (semua pasangan kontras). `make contrast-check` (Go) tersedia.                                                                                                                                                                            |
| **F1-22**                   | Form login template                                        | **ADA, BELUM TERUJI** | `web/templates/auth_pages.templ` ada — `LoginPage` dengan form username/password, CSRF hidden field, tombol "Ingat perangkat". `auth_pages_templ.go` ter-generate.                                                                                                                                                                                        |
| **F1-23**                   | Setup wizard template                                      | **ADA, BELUM TERUJI** | `auth_pages.templ` ada — perlu diverifikasi apakah `SetupPage` dengan 2 langkah (token → data admin) sudah ada di file.                                                                                                                                                                                                                                   |
| **F1-24**                   | ~~Global search bar~~                                      | **DITUNDA KE FASE 2** | Dikonfirmasi dihapus dari Fase 1.                                                                                                                                                                                                                                                                                                                         |
| **F1-25**                   | Tailwind CSS standalone build                              | **SEBAGIAN**          | `web/static/css/input.css` ada ✅. `tailwind.css` ada ✅. Makefile target `css-build` ada ✅. Belum diverifikasi apakah `app.css` di-generate dari Tailwind atau ditulis manual ❌.                                                                                                                                                                           |
| **F1-26**                   | Komponen UI dasar                                          | **SEBAGIAN**          | `web/static/css/app.css` ada ✅ — perlu verifikasi apakah semua komponen dari `docs/DESIGN.md` (button 5 varian, input, badge, alert, toast, stepper, card) ada ❌.                                                                                                                                                                                         |
| **F1-27**                   | CSP headers middleware                                     | **ADA, BELUM TERUJI** | `internal/platform/middleware/security.go` — `SecurityHeaders` dengan CSP lengkap per D-018 (tanpa unsafe-inline, tanpa unsafe-eval). Semua direktif sesuai spec.                                                                                                                                                                                         |
| **F1-28**                   | CSRF middleware                                            | **SELESAI**           | `security.go` — `CSRF(devMode)` double-submit cookie `__Host-lumbung_csrf` (HttpOnly, Secure, SameSite=Lax) + Sec-Fetch-Site + Origin check. `RotateCSRFToken` dipanggil di `PostLogin` dan `PostChangePassword` (D-048, Opsi A). `go build`, `gosec`, `lint` lulus.                                                                                      |
| **F1-29**                   | Security headers                                           | **ADA, BELUM TERUJI** | `security.go` — `SecurityHeaders`: `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`. Caddy menambahkan HSTS. Tidak ada duplikasi.                                                                                                                                                                               |
| **F1-30**                   | Request ID middleware                                      | **ADA, BELUM TERUJI** | `security.go` — `RequestID` (8 byte random, base64url, `X-Request-ID` header + context key).                                                                                                                                                                                                                                                              |
| **F1-31**                   | Recovery middleware                                        | **ADA, BELUM TERUJI** | `security.go` — `Recover(log, onError)` menangkap panic, log dengan request_id, panggil `onError`.                                                                                                                                                                                                                                                        |
| **F1-32**                   | Static file handler                                        | **ADA, BELUM TERUJI** | `cmd/lumbung/main.go` — `/static/*` via `http.FileServer(http.FS(static.FS))` dengan `Cache-Control: public, max-age=86400`. `web/static/embed.go` ada.                                                                                                                                                                                                   |
| **F1-33**                   | /healthz & /readyz endpoint                                | **ADA, BELUM TERUJI** | `main.go` — `GET /healthz` (200 ok), `GET /readyz` (DB ping, 503 jika gagal). Subcommand `healthcheck` menghit `/readyz` lokal. Docker `HEALTHCHECK` memanggil `lumbung healthcheck`.                                                                                                                                                                     |
| **F1-34**                   | Makefile lengkap                                           | **ADA, BELUM TERUJI** | `Makefile` ada dengan 25+ target: `build`, `dev`, `migrate-up/down/status`, `sqlc-generate`, `seed`, `templ-generate`, `css-build`, `contrast-check` (Go), `test`, `test-integration`, `lint`, `vuln`, `sec`, `up`, `down`, `backup`, `restore`, `create-setup-token`, `tools-install`, `tools-verify`. Belum diuji di clean checkout.                    |
| **F1-35**                   | Unit test platform layer                                   | **SEBAGIAN**          | `internal/auth/auth_test.go` ada — Argon2id, TOTP, rate limit, RBAC. Belum ada test untuk `config`, `logger`, `aesgcm`, `session`, `csrf`.                                                                                                                                                                                                                |
| **F1-36**                   | Integration test RLS/session/rate limit                    | **BELUM**             | Belum ada file `*_integration_test.go`.                                                                                                                                                                                                                                                                                                                   |
| **F1-37**                   | Lint + govulncheck + gosec                                 | **SELESAI**           | `golangci-lint` v2.15.0: 0 issues ✅. `govulncheck`: no vulnerabilities ✅. `gosec` v2.30.0 `--exclude-generated`: 0 issues ✅. G304/G703 di `cmd/contrast-check` diperbaiki dengan `os.Root` (Go ≥1.24). G101 di sqlc generated files dikecualikan via flag (false positive, didokumentasikan D-048).                                                       |
| **F1-38**                   | Screenshot + walkthrough                                   | **BELUM**             | `docs/WALKTHROUGH-FASE1.md` belum ada. `docs/screenshots/fase1/` belum ada.                                                                                                                                                                                                                                                                               |
| **5b: Halaman Akun**        | Ganti password, setup 2FA, keluar semua perangkat          | **ADA, BELUM TERUJI** | `handlers.go` — `GetAccount`, `PostChangePassword`, `Post2FASetup`, `Post2FAConfirm`, `Post2FADisable`, `PostLogoutAll`. Template perlu diverifikasi.                                                                                                                                                                                                     |
| **5b: Manajemen Pengguna**  | Buat, reset, nonaktifkan user                              | **ADA, BELUM TERUJI** | `handlers.go` — `GetUsers`, `PostCreateUser`, `PostToggleUser`. `rbac.go` — `CanDeactivateOrRemoveMember` (D-040). Template perlu diverifikasi.                                                                                                                                                                                                           |
| **5b: Preferensi Tampilan** | POST /preferences/theme, font-size                         | **ADA, BELUM TERUJI** | `handlers.go` — `PostPreferenceTheme`, `PostPreferenceDisplay`. Set cookie + update DB (D-018, D-036).                                                                                                                                                                                                                                                    |
| **5b: Halaman Error**       | 403, 404, 500 bahasa Indonesia                             | **ADA, BELUM TERUJI** | `handlers.go` — `RenderForbidden`, `RenderNotFound`, `RenderServerError`. Template perlu diverifikasi ada di `auth_pages.templ` atau layout.                                                                                                                                                                                                              |
| **5b: i18n Dasar**          | Konstanta teks UI bahasa Indonesia                         | **ADA, BELUM TERUJI** | `internal/platform/i18n/i18n.go` — map `messages` + `T()`, `ActionSentence()`.                                                                                                                                                                                                                                                                            |

---

## Bagian 2 — Kepatuhan docs/DECISIONS.md / docs/ERD.md

### ✅ D-048 (CSRF) — Diselesaikan

Penyimpangan yang sebelumnya dicatat sudah diselesaikan dengan keputusan Opsi A
(D-048, 2026-11-30): pertahankan double-submit cookie `__Host-lumbung_csrf` +
rotasi di `PostLogin` dan `PostChangePassword`. Lihat `docs/DECISIONS.md` D-048
untuk detail lengkap.

---

### ✅ Keputusan Lain yang Terpenuhi

| Keputusan                                         | Verifikasi                                                                              |
| ------------------------------------------------- | --------------------------------------------------------------------------------------- |
| D-016 Argon2id m=47104,t=2,p=1 + semaphore=2      | `password.go` konstanta `argonMemory=47104`, `sem: make(chan struct{}, 2)`              |
| D-017 Rate limit 2^(n-5) capped 900s, tanpa sleep | `ratelimit.go` `ComputeRetryAfterSeconds`, handler balas 429+Retry-After                |
| D-018 CSP tanpa unsafe-inline/eval                | `security.go` `SecurityHeaders` CSP sesuai spesifikasi penuh                            |
| D-026 Idle 12h/14d, absolut 90h                   | `session.go` `SessionIdleShort=12h`, `SessionIdleLong=14*24h`, `SessionAbsolute=90*24h` |
| D-028 Cookie __Host- + DEV_MODE fallback          | `session.go` `ProdSessionCookieName="__Host-lumbung_session"`, `Secure: !devMode`       |
| D-040 Proteksi owner terakhir                     | `rbac.go` `CanDeactivateOrRemoveMember`, `handlers.go::PostToggleUser`                  |
| D-I Contrast checker Go (`cmd/contrast-check`)    | **SELESAI** — `cmd/contrast-check/main.go` menggantikan `scripts/contrast_check.py`     |

---

## Bagian 3 — Batch yang Tersisa

> Aturan (D-M): Kiro tidak mulai batch berikutnya sebelum pemilik menulis **"Lanjut Batch N"**.

---

### Batch 2 — Go Dependencies & Platform Verification
**Dependensi:** Batch 1 selesai. ✅
**Status:** Menunggu "Lanjut Batch 2".
**Keputusan yang dibutuhkan:** D-C.

| Task                   | Pekerjaan                                                                                                                                                                                                                                      |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **F1-01 (go.sum)**     | Jalankan `go mod tidy` di WSL untuk mengunduh dependensi dan membuat `go.sum`.                                                                                                                                                                 |
| **F1-05 (selesaikan)** | Baca dan verifikasi `deploy/postgres/postgresql.conf` — lengkapi tuning RAM 2–4 GB jika belum ada: `shared_buffers`, `work_mem`, `max_connections`, `effective_cache_size`, `random_page_cost`, `wal_buffers`, `checkpoint_completion_target`. |
| **Verifikasi build**   | Jalankan `go build ./...` dan `go vet ./...` setelah `go mod tidy`. Pastikan bersih.                                                                                                                                                           |

---

### Batch 3 — Verifikasi & Kelengkapan Frontend Assets
**Dependensi:** Batch 2 selesai.
**Status:** Menunggu "Lanjut Batch 3".

| Task                   | Pekerjaan                                                                                                                                                                                                              |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **F1-16 (lengkapi)**   | Buat `web/static/fonts/README.txt` (perintah instancing fonttools untuk Fraunces SOFT=0 WONK=0 + subset Latin) dan `LICENSES.txt` (OFL).                                                                               |
| **F1-17 (lengkapi)**   | Buat `web/static/icons/VERSIONS.txt` — kunci versi Lucide + daftar 20 ikon yang terverifikasi ada di sprite (nama sesuai versi yang dipilih: `triangle-alert` bukan `alert-triangle`, `loader-circle` bukan `loader`). |
| **F1-18 (lengkapi)**   | Buat `web/static/js/VERSIONS.txt` — versi HTMX, Alpine CSP, uPlot beserta URL sumber.                                                                                                                                  |
| **F1-25 (verifikasi)** | Jalankan `make css-build` dan pastikan menghasilkan `app.min.css` dari `input.css` via Tailwind CLI. Jika `app.css` saat ini ditulis manual, migrasi ke output Tailwind.                                               |
| **F1-26 (verifikasi)** | Jalankan `make contrast-check` dan pastikan lolos. Verifikasi semua komponen dari `docs/DESIGN.md` (button 5 varian, input, badge, alert, toast, stepper, card) ada di CSS.                                            |

---

### Batch 4 — Verifikasi Template & Navigasi
**Dependensi:** Batch 3 selesai.
**Status:** Menunggu "Lanjut Batch 4".

| Task                                 | Pekerjaan                                                                                                                                                                                                                    |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **F1-19 (verifikasi)**               | Baca `layout.templ` secara penuh — pastikan `<head>` lengkap: meta CSP-ready, font preload, theme cookie detection (server render `data-theme` per D-018), `color-scheme` meta, `hx-headers` di `<body>` untuk X-CSRF-Token. |
| **F1-20 (selesaikan)**               | Verifikasi `layout.templ` sudah mengandung sidebar desktop (15rem), rail tablet (4rem), bottom nav HP (5 slot adaptif per D-037 `business_focus`). Tambahkan bagian yang belum ada.                                          |
| **F1-22 (verifikasi)**               | Baca `auth_pages.templ` — pastikan `LoginPage` selesai dengan tombol "Ingat perangkat ini", pesan error bahasa Indonesia.                                                                                                    |
| **F1-23 (verifikasi/lengkapi)**      | Pastikan `SetupPage` ada di `auth_pages.templ` dengan 2 langkah (token → data admin + farm). Tambahkan jika belum ada.                                                                                                       |
| **5b: Error pages (verifikasi)**     | Pastikan template 403, 404, 500 ada dan berisi teks bahasa Indonesia dari `i18n.T`.                                                                                                                                          |
| **5b: Account & Users (verifikasi)** | Pastikan template halaman akun dan manajemen pengguna ada dan fungsional.                                                                                                                                                    |
| **F1-34 (Makefile verifikasi)**      | Perbarui target `tools-install` di Makefile: ganti versi golangci-lint ke v2.15.0, perbarui semua versi sesuai `docs/TOOLCHAIN.md` rev 2.                                                                                    |

---

### Batch 5 — CSRF: Keputusan & Implementasi Final
**Dependensi:** Batch 4 selesai.
**Status:** ~~Menunggu keputusan D-L~~ — **F1-28 sudah selesai (D-048, Opsi A)**. Batch 5 digabung ke Batch 4 (tidak ada pekerjaan tersisa).

> Batch 5 ditutup: D-048 sudah ditulis ke `docs/DECISIONS.md`, ERD v0.6 tidak diperlukan
> (Opsi A tidak mengubah skema DB).

---

### Batch 6 — Testing
**Dependensi:** Batch 5 selesai.
**Status:** Menunggu "Lanjut Batch 6".
**Keputusan yang dibutuhkan:** D-H.

| Task                         | Pekerjaan                                                                                                                                                                                                                                                                                        |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **F1-35 (lengkapi)**         | Tambah unit test yang belum ada: `config_test.go`, `logger_test.go`, `aesgcm_test.go`, `session_test.go`, `csrf_test.go`.                                                                                                                                                                        |
| **F1-36**                    | Tulis integration test dengan Postgres (D-H: `TEST_DATABASE_URL` di `.env`): RLS isolation (D-013), rate limit (D-017), session idle/absolut (D-026), `audit_log` append-only (D-043), `jobs` RLS FOR ALL (D-043), `lots.remaining_qty` trigger (D-015), `flocks.current_count` trigger (D-042). |
| **F1-37**                    | Jalankan `make lint` (golangci-lint v2.15.0), `make vuln` (govulncheck v1.10.0), `make sec` (gosec v2.30.0). Semua harus lulus tanpa temuan severity tinggi.                                                                                                                                     |
| **F1-34 (verifikasi akhir)** | Semua target Makefile berjalan tanpa error di clean checkout.                                                                                                                                                                                                                                    |

---

### Batch 7 — Dokumentasi & Gate Fase 1
**Dependensi:** Batch 6 lolos semua.
**Status:** Menunggu "Lanjut Batch 7".

| Task                         | Pekerjaan                                                                                                                                                                                                                                            |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **F1-38**                    | Buat `docs/WALKTHROUGH-FASE1.md`: daftar semua halaman, checklist per halaman (layout, kontras, navigasi, form, error state, responsivitas 360px/768px/1366px × tema terang/gelap). Buat `docs/screenshots/fase1/README.md` dengan instruksi manual. |
| **docs/SECURITY.md**         | Draf: fungsi SECURITY DEFINER + hak akses, kebijakan cookie, Argon2id, AES-GCM key versioning, rotasi kunci, CSRF final, IndexedDB offline (D-026), safeguard pemilik terakhir (D-040), re-auth aksi sensitif.                                       |
| **docs/INSTALL-HOMELAB.md**  | Draf: prasyarat, instalasi step-by-step, generate-secrets.sh, Cloudflare Tunnel, uji restore per kuartal (D-025), cek CGNAT.                                                                                                                         |
| **docs/PANDUAN-PENGGUNA.md** | Draf: login, setup 2FA, ganti password, tambah pengguna, ganti tema/ukuran huruf, risiko IndexedDB (D-026).                                                                                                                                          |
| **Gate**                     | Berhenti dan tunggu persetujuan pemilik sebelum lanjut ke Fase 2.                                                                                                                                                                                    |

---

## Bagian 4 — Keputusan Terbuka

| ID        | Pertanyaan                                                           | Default / Status                         |
| --------- | -------------------------------------------------------------------- | ---------------------------------------- |
| **D-C**   | `postgresql.conf` sudah lengkap tuning RAM 2–4 GB?                   | Belum diverifikasi — Kiro cek di Batch 2 |
| **D-H**   | Integration test: Postgres lokal di WSL (`TEST_DATABASE_URL`)        | [x] Postgres lokal WSL                   |
| **D-048** | CSRF — ~~Terbuka~~ **SELESAI**: Opsi A, double-submit cookie (D-048) | ✅ Dikonfirmasi dan diimplementasikan     |

---

*Setiap batch dimulai hanya setelah pemilik menulis "Lanjut Batch N" (D-M).*
