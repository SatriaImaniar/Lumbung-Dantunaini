# Lumbung — Catatan Progres Proyek

> **ATURAN WAJIB:** File ini diperbarui setiap kali satu task/batch selesai
> atau statusnya berubah — oleh AI tool apa pun yang sedang dipakai (Kiro,
> Antigravity, dll). Baca file ini di awal SETIAP sesi baru sebelum mulai
> bekerja. Jangan percaya ringkasan dari ingatan chat sebelumnya — isi file
> ini dan file docs/FASE1-RENCANA.md adalah sumber kebenaran, diverifikasi
> langsung dari repo, bukan dari klaim lisan.

## Ringkasan Proyek
Lumbung: web manajemen peternakan, pertanian, dan stok barang. Stack: Go +
chi + templ + HTMX/Alpine (CSP) + Tailwind standalone + PostgreSQL
(pgx+sqlc+goose) + Caddy. Deploy rencana ke home server sendiri lewat
Cloudflare Tunnel (subdomain lumbung.satriaimaniar.my.id, di belakang
Cloudflare Access). Dokumen acuan: docs/DECISIONS.md, docs/ERD.md,
docs/DESIGN.md, docs/FASE1-RENCANA.md.

## Linimasa & Riwayat Tool
- Fase 0 (perencanaan): ERD, DECISIONS.md (D-001 s/d D-048), DESIGN.md
  (kontras WCAG AA terverifikasi tema terang/gelap) — selesai di Antigravity.
- Fase 1 dimulai di Antigravity, terhenti di tengah Batch 1 karena kuota
  gratis habis (±27-28 Nov 2026).
- Pindah ke Kiro (Claude Sonnet 4.5, tier Free). Batch 1 diaudit ulang dan
  diselesaikan: struktur proyek, Makefile, migrasi 47 tabel, RLS, auth
  (Argon2id, sesi, TOTP, RBAC, rate limit, CSRF), frontend assets, template,
  middleware keamanan, healthz/readyz.
- Repo di-push ke GitHub (privat): SatriaImaniar/Lumbung-Dantunaini.
- 8 Des 2026: kredit gratis Kiro bulan ini habis. Pindah sementara ke
  Antigravity untuk melanjutkan, di repo yang SAMA.
- Ditemukan sesi Antigravity lama yang mengklaim Fase 1 selesai dengan 38
  tabel (kontradiksi dengan 47 tabel hasil rekonsiliasi di Kiro) — BELUM
  diverifikasi, jangan dipercaya sebelum dicek lewat git log/status.

## Status Saat Ini
- Batch 1 (fondasi): SELESAI dan terverifikasi mandiri (go build, go vet,
  go test, golangci-lint 0 issues, govulncheck bersih, gosec 0 issues
  setelah perbaikan os.Root + exclude-generated).
- CSRF: diputuskan Opsi A (D-048) — double-submit cookie `__Host-` dengan
  rotasi saat login & ganti password. Catatan `**Merevisi:** D-L` ditambahkan
  pada `D-048` di `docs/DECISIONS.md` (catatan: `D-L` belum pernah punya entri
  terpisah di `DECISIONS.md`).
- `scripts/contrast_check.py` telah dihapus (digantikan `cmd/contrast-check`,
  D-I ditandai **SELESAI** di `docs/FASE1-RENCANA.md` Bagian 2).
- `docs/FASE1-RENCANA.md` rev 6: ringkasan Bagian 1 dihitung ulang secara
  literal dari tabel: 33 `ADA, BELUM TERUJI` (28 `F1-*` + 5 `5b:*`), 5
  `SEBAGIAN` (`F1-05, 20, 25, 26, 35`), 2 `SELESAI` (`F1-28, F1-37`), 2 `BELUM`
  (`F1-36, F1-38`), 1 `DITUNDA` (`F1-24`), total 43 baris (37 `F1-*` aktif).

## Hal yang Masih Menggantung (belum dikerjakan)
1. Verifikasi dan selesaikan tuning `deploy/postgres/postgresql.conf`
   (RAM 2-4 GB) — ini isi Batch 2.
2. Verifikasi diff Antigravity "29 files changed" (lihat Linimasa di atas)
   sebelum diterima atau dibuang.

## Langkah Berikutnya
- Menunggu perintah **"Lanjut Batch 2"** dari pemilik proyek (`postgresql.conf`
  + `go build`/`go vet`), lalu Batch 3 (frontend assets), Batch 4 (template
  & navigasi), Batch 6 (testing: unit+integration+lint/vuln/sec), Batch 7
  (dokumentasi + gate sebelum Fase 2). Satu batch, satu persetujuan
  eksplisit dari pemilik proyek — jangan mulai batch berikutnya tanpa itu.

## Catatan untuk Tool Berikutnya
- Jangan merancang ulang skema atau keputusan yang sudah final di
  docs/DECISIONS.md dan docs/ERD.md — hanya teruskan implementasinya.
- Jangan percaya klaim "semua lolos" tanpa menunjukkan output perintah
  yang sebenarnya; pemilik proyek memverifikasi sendiri di WSL sebelum
  menyetujui.
