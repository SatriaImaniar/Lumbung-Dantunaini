---
inclusion: always
---

# Aturan Wajib Proyek Lumbung

> Status: **Always On**
> Berlaku untuk seluruh pengembangan proyek Lumbung.

## a. Sederhana Dulu
Jangan menambah teknologi di luar tech stack yang sudah ditentukan tanpa alasan
kuat yang ditulis di implementation plan.

## b. Keamanan Bukan Fitur Tambahan
Ikuti panduan keamanan (OWASP ASVS) di setiap fase. Lihat docs/SECURITY.md.

## c. Query Database Aman
Semua query database memakai parameter (sqlc/pgx). **DILARANG** menyusun SQL
dari string input pengguna.

## d. Tidak Ada Rahasia di Kode
Tidak ada password, key, token di dalam kode atau git. Semuanya lewat
environment variable atau Docker secrets.

## e. Tidak Ada Ketergantungan Internet saat Runtime
Tidak memakai CDN atau layanan luar saat runtime (font, ikon, script, peta tile
opsional). Semua aset di-host sendiri agar aplikasi tetap jalan tanpa internet.

## f. Soft Delete dan Audit
Data penting tidak pernah dihapus permanen oleh pengguna biasa: gunakan soft
delete + tombol "Urungkan" + tercatat di audit log.

## g. Stok Berbasis Ledger
Stok barang TIDAK diedit langsung. Stok selalu hasil jumlah dari tabel
pergerakan stok (ledger), supaya bisa ditelusuri.

## h. Uang sebagai Bilangan Bulat
Uang disimpan sebagai bilangan bulat (Rupiah, BIGINT). **DILARANG** memakai
float untuk uang.

## i. Standar Kualitas Fitur
Setiap fitur wajib punya:
- Validasi input di server
- Pesan error dalam bahasa manusia (Indonesia)
- Tampilan loading
- Tampilan kosong (empty state) yang membantu
- Teks bantuan

## j. Test dan Pemindaian Keamanan
Setiap fase wajib punya test otomatis dan lolos lint, govulncheck, dan gosec
sebelum dianggap selesai.

## k. Desain Natural
Jangan membuat tampilan yang terlihat seperti template AI. Ikuti aturan desain
di docs/DESIGN.md. Lihat daftar larangan dan keharusan di spesifikasi proyek
Bagian 9.

## l. Tidak Mengarang
Jangan mengarang fitur atau data. Jika tidak yakin, tanyakan.

## Tambahan
- Semua teks yang dilihat pengguna memakai **Bahasa Indonesia** yang sederhana.
- Nama variabel, fungsi, tabel, dan komentar kode memakai **bahasa Inggris**.
- Bekerja per fase. Di akhir setiap fase: build, test, screenshot (tema terang
  dan gelap, lebar 360px/768px/1366px), walkthrough artifact, lalu berhenti
  dan tunggu persetujuan.
- Keputusan dan asumsi dicatat di docs/DECISIONS.md.

## m. Catat Progres
Setiap kali satu task atau batch selesai dikerjakan, atau statusnya
berubah, WAJIB mencatatnya di docs/Progres-lumbung.md sebelum berhenti:
apa yang baru selesai, apa yang masih tertunda, dan langkah berikutnya.
Baca file ini di awal setiap sesi baru sebelum mulai bekerja.
