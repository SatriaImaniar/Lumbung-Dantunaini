# Lumbung — Design System

> Versi: 0.3 (Fase 0 — Final)
> Status: Final untuk Fase 1

---

## 1. Filosofi Desain

Lumbung terasa seperti **buku catatan kebun/kandang yang rapi** — hangat,
membumi, dan fungsional. Bukan dashboard startup. Bukan template AI.

Prinsip:
1. **Jelas lebih penting dari cantik.** Hierarki visual tegas, satu aksi utama
   per halaman, pesan error yang membantu.
2. **Sentuh-ramah.** Tombol minimal `3rem × 3rem` (`48 × 48 px` pada ukuran
   huruf Normal), jarak antar elemen cukup, bisa dipakai satu tangan di HP.
3. **Ringan.** Halaman < 100 KB gzip (tanpa gambar), JS < 150 KB gzip, TTFB < 100 ms.
4. **Inklusif.** Kontras WCAG AA (minimal `4.5:1` untuk teks, `3.0:1` untuk border
   komponen UI dan ikon informatif), label form jelas, focus visible, ukuran
   huruf bisa diatur (`16px` / `18px` / `20px`), `prefers-reduced-motion` dihormati.
5. **Konsisten & Aman CSP.** Tanpa inline script maupun atribut `style="..."` di HTML.

---

## 2. Palet Warna & Kontras (Terverifikasi WCAG AA)

Semua warna didefinisikan sebagai CSS custom property. Tema mengikuti **default
perangkat secara otomatis tanpa JavaScript dan tanpa kedipan** (lihat Bagian 3).

### Tema Terang (Default & `[data-theme="light"]`)

| Token | Nilai | Fungsi & Catatan Kontras |
|-------|-------|--------------------------|
| `--color-bg` | `#F6F3EC` | Latar belakang halaman (krem hangat) |
| `--color-surface` | `#FFFFFF` | Permukaan kartu, modal, dropdown |
| `--color-surface-alt` | `#EDE9E0` | Permukaan sekunder (sidebar, header tabel, pill non-aktif) |
| `--color-text` | `#1F2A1F` | Teks utama (`12.3–14.9:1` terhadap semua latar) |
| `--color-text-secondary` | `#4E5E4E` | Teks pendukung, **placeholder, dan helper text** (`5.71–6.92:1`) |
| `--color-text-tertiary` | `#7A8A7A` | **DILARANG untuk teks.** Hanya untuk garis dekoratif/ikon nonaktif |
| `--color-primary` | `#2F6B3A` | Aksi utama, link, item aktif (`5.77:1` di bg, `6.39:1` di surface) |
| `--color-primary-hover` | `#245A2E` | Hover tombol utama |
| `--color-on-primary` | `#FFFFFF` | Teks di atas `--color-primary` (`6.39:1`) & hover (`8.15:1`) |
| `--color-primary-light` | `#E8F0E9` | Latar badge/tag sukses & item aktif |
| `--color-accent` | `#C28622` | Aksen hangat (oker/kuning gabah, `3.12:1` di surface) |
| `--color-accent-hover` | `#C28622` | Hover tombol aksen (warna tetap sama; penekanan lewat border `2px` agar konsisten tanpa menjadi lebih terang) |
| `--color-on-accent` | `#1F2A1F` | Teks gelap di atas `--color-accent` (`4.77:1`) & hover (`6.16:1`) |
| `--color-accent-light` | `#FDF5E8` | Latar badge aksen |
| `--color-accent-text` | `#85580A` | Teks aksen di atas `--color-accent-light` / latar terang (`5.58–6.19:1`) |
| `--color-danger` | `#B3392F` | Bahaya, error, hapus (`5.35–5.93:1` di latar terang) |
| `--color-danger-hover` | `#942D25` | Hover tombol bahaya |
| `--color-on-danger` | `#FFFFFF` | Teks di atas `--color-danger` (`5.93:1`) & hover (`7.89:1`) |
| `--color-danger-light` | `#FDF0EF` | Latar alert/badge bahaya |
| `--color-warning` | `#C57E11` | Ikon & border peringatan (`3.11:1` di `warning-light`) |
| `--color-warning-text` | `#855300` | Teks peringatan di atas `warning-light`/terang (`5.86–6.49:1`) |
| `--color-warning-light` | `#FEF8E8` | Latar alert/badge peringatan |
| `--color-success` | `#2F6B3A` | Sukses (selaras dengan primary) |
| `--color-success-light` | `#E8F0E9` | Latar alert/badge sukses |
| `--color-info` | `#2D6A8C` | Informasi (`5.27–5.91:1`) |
| `--color-on-info` | `#FFFFFF` | Teks di atas `--color-info` (`5.91:1`) |
| `--color-info-light` | `#E8F4F8` | Latar alert/badge informasi |
| `--color-border` | `#C8BFA8` | Border dekoratif kartu & pemisah |
| `--color-border-light` | `#E4DDD0` | Border halus dalam kartu/tabel |
| `--color-border-input` | `#847D69` | Border kontrol interaktif: input, select, checkbox, radio (`3.39–4.10:1` vs semua permukaan) |
| `--color-shadow` | `rgba(45, 40, 30, 0.08)` | Warna bayangan lembut untuk tema terang |

### Tema Gelap (`:root:not([data-theme])` pada `prefers-color-scheme: dark` & `[data-theme="dark"]`)

Abu-hijau hangat, **bukan hitam pekat**. Tombol berwarna cerah wajib memakai
teks gelap (`#141815`) agar memenuhi WCAG AA.

| Token | Nilai | Fungsi & Catatan Kontras |
|-------|-------|--------------------------|
| `--color-bg` | `#141815` | Latar belakang |
| `--color-surface` | `#1C221D` | Permukaan kartu |
| `--color-surface-alt` | `#252C26` | Permukaan sekunder |
| `--color-text` | `#E6EBE3` | Teks utama (`11.83–14.82:1`) |
| `--color-text-secondary` | `#A3B1A3` | Teks pendukung, **placeholder, dan helper text** (`6.39–8.00:1`) |
| `--color-text-tertiary` | `#626E62` | **DILARANG untuk teks.** Hanya elemen dekoratif/nonaktif |
| `--color-primary` | `#6FBF7E` | Aksi utama, link (`6.42–8.05:1`) |
| `--color-primary-hover` | `#83CB90` | Hover tombol utama |
| `--color-on-primary` | `#141815` | Teks gelap di atas `--color-primary` (`8.05:1`) & hover (`9.32:1`) |
| `--color-primary-light` | `#1E2E21` | Latar badge/item aktif |
| `--color-accent` | `#D9A441` | Aksen |
| `--color-accent-hover` | `#D9A441` | Hover tombol aksen (warna tetap sama; penekanan lewat border `2px`) |
| `--color-on-accent` | `#141815` | Teks gelap di atas `--color-accent` (`7.97:1`) & hover (`9.35:1`) |
| `--color-accent-light` | `#2C2518` | Latar badge aksen |
| `--color-accent-text` | `#E5B85C` | Teks aksen di atas latar gelap (`8.19–9.68:1`) |
| `--color-danger` | `#E07A6E` | Bahaya (`5.48–6.13:1`) |
| `--color-danger-hover` | `#EA9187` | Hover tombol bahaya |
| `--color-on-danger` | `#141815` | Teks gelap di atas `--color-danger` (`6.13:1`) & hover (`7.60:1`) |
| `--color-danger-light` | `#2C1E1C` | Latar badge bahaya |
| `--color-warning` | `#E5B84C` | Ikon & border peringatan |
| `--color-warning-text` | `#F0C65E` | Teks peringatan di atas `warning-light`/gelap (`9.35–11.05:1`) |
| `--color-warning-light` | `#2C2518` | Latar badge peringatan |
| `--color-success` | `#6FBF7E` | Sukses |
| `--color-success-light` | `#1E2E21` | Latar badge sukses |
| `--color-info` | `#5AABB5` | Informasi (`5.92–6.77:1`) |
| `--color-on-info` | `#141815` | Teks gelap di atas `--color-info` (`7.62:1`) |
| `--color-info-light` | `#1A2528` | Latar badge informasi |
| `--color-border` | `#3A453C` | Border dekoratif |
| `--color-border-light` | `#2A3329` | Border halus |
| `--color-border-input` | `#728072` | Border kontrol interaktif (`3.44–4.31:1` vs semua permukaan gelap) |
| `--color-shadow` | `rgba(0, 0, 0, 0.30)` | Warna bayangan (hanya untuk komponen mengambang bila diperlukan) |

### Aturan Warna & Verifikasi Otomatis

- **Terlarang:** `--color-text-tertiary` tidak boleh dipakai untuk teks apa pun
  (termasuk placeholder, catatan, atau label nav tidak aktif). Gunakan
  `--color-text-secondary` untuk teks sekunder/placeholder/helper.
- Warna tidak boleh menjadi satu-satunya penanda status; selalu sertakan ikon dan teks.
- Jalankan **`make contrast-check`** di setiap perubahan token/CSS. Skrip wajib
  memeriksa semua pasangan teks/latar (`>= 4.5:1`) dan border kontrol/latar
  (`>= 3.0:1`) pada kedua tema dan gagal apabila ada yang di bawah ambang AA.

---

## 3. Tema Tanpa Kedipan & Tanpa JavaScript (`prefers-color-scheme`)

Agar pilihan *"Ikuti perangkat"* bekerja mulus di bawah CSP ketat tanpa JS inline:

1. **Atribut `<html>`:**
   - Cookie `theme` kosong atau bernilai `system` → server merender `<html>`
     **TANPA** atribut `data-theme`.
   - Cookie `theme=light` → `<html data-theme="light">`.
   - Cookie `theme=dark` → `<html data-theme="dark">`.
2. **Aturan CSS:**
   - `:root` mendefinisikan token terang + `color-scheme: light dark;`.
   - `@media (prefers-color-scheme: dark)` membungkus `:root:not([data-theme])`
     dengan seluruh token gelap + `color-scheme: dark;`.
   - `[data-theme="light"]` menegaskan token terang + `color-scheme: light;`.
   - `[data-theme="dark"]` menegaskan token gelap + `color-scheme: dark;`.
3. **Meta Tag di `<head>`:**
   ```html
   <meta name="color-scheme" content="light dark">
   <meta name="theme-color" content="#F6F3EC" media="(prefers-color-scheme: light)">
   <meta name="theme-color" content="#141815" media="(prefers-color-scheme: dark)">
   ```
   *(Jika `data-theme` dipilih manual, server cukup merender satu `<meta name="theme-color">` sesuai tema tersebut).*
4. **Cara Tombol Tema Menulis Cookie:**
   - Tombol ganti tema mengirim `POST /preferences/theme` (dengan nilai `light`,
     `dark`, atau `system`) via form POST atau HTMX (`hx-post`). Server membalas
     `Set-Cookie: theme=...; Path=/; SameSite=Lax` (plus update `users.theme`
     di database) dan melakukan redirect/refresh atau update fragmen.
   - File JS eksternal (`theme.js`) boleh menjadi *progressive enhancement* untuk
     menyetel atribut `data-theme` langsung di klien agar transisi terasa instan
     sebelum POST selesai, tanpa menyentuh inline script.

---

## 4. Tipografi & Ukuran Huruf

### Font Family

| Fungsi | Font | Fallback | Catatan |
|--------|------|----------|---------|
| Body & UI | **Atkinson Hyperlegible Next** | `system-ui, sans-serif` | Variable font (bobot 200–800), dukungan tabular numerals (`tnum`) |
| Heading | **Fraunces** | `Georgia, serif` | Subset Latin, `SOFT=0`, `WONK=0`, bobot 500–700 |

- Kedua font di-host mandiri di `/static/fonts/` dengan `font-display: swap`.
- Bobot yang digunakan: `400` (isi), `600` (label form, subjudul), `700` (judul
  kartu, tombol, header tabel). Tidak memakai bobot yang tidak tersedia.
- **Tabular numerals:** `font-variant-numeric: tabular-nums;` aktif pada tabel
  data (`.data-table`), nominal Rupiah (`.money`), kuantitas stok, tanggal,
  badge hitungan, dan input stepper.

### Skala Tipografi (Semua dalam `rem`)

Base default = `16px` (`1rem`). Skala `--text-xs` minimal `13px` (`0.8125rem`).

| Token | Ukuran (`rem`) | Setara di Normal | Line Height | Penggunaan |
|-------|-----------------|------------------|-------------|------------|
| `--text-xs` | `0.8125rem` | 13px | 1.45 | Caption, badge, label bottom nav |
| `--text-sm` | `0.875rem` | 14px | 1.5 | Helper text, label form, metadata |
| `--text-base` | `1rem` | 16px | 1.6 | Body text, input, tombol |
| `--text-lg` | `1.125rem` | 18px | 1.45 | Subjudul, nama item kartu |
| `--text-xl` | `1.25rem` | 20px | 1.35 | Judul kartu, judul form bagian |
| `--text-2xl` | `1.5rem` | 24px | 1.3 | Judul halaman |
| `--text-3xl` | `1.875rem` | 30px | 1.2 | Judul besar (beranda/login) |

### Pilihan Ukuran Huruf Pengguna

| Pilihan | `font-size` pada `<html>` | Tinggi tombol (`3rem`) |
|---------|---------------------------|------------------------|
| **Normal** (default) | `16px` (`100%`) | 48px |
| **Besar** | `18px` (`112.5%`) | 54px |
| **Sangat besar** | `20px` (`125%`) | 60px |

Seluruh ukuran komponen (tinggi tombol, input, spacing, radius, padding) memakai
**`rem`**, sehingga area sentuh otomatis ikut membesar saat pengguna memilih
ukuran huruf **Besar** atau **Sangat besar**. Disimpan di `users.font_size` dan
cookie `font_size`.

---

## 5. Spacing, Grid, Radius, & Shadow (Berbasis `rem`)

### Spacing (kelipatan `0.25rem` = 4px pada skala Normal)

| Token | Nilai | Setara Normal |
|-------|-------|---------------|
| `--space-1` | `0.25rem` | 4px |
| `--space-2` | `0.5rem` | 8px |
| `--space-3` | `0.75rem` | 12px |
| `--space-4` | `1rem` | 16px |
| `--space-5` | `1.25rem` | 20px |
| `--space-6` | `1.5rem` | 24px |
| `--space-8` | `2rem` | 32px |
| `--space-12` | `3rem` | 48px |
| `--space-16` | `4rem` | 64px |

### Breakpoint

| Nama | Min-width | Target |
|------|-----------|--------|
| (default) | `0` | HP (360px+) |
| `sm` | `480px` | HP lebar |
| `md` | `768px` | Tablet (rail ikon `4rem`) |
| `lg` | `1024px` | Laptop (sidebar penuh `15rem`) |
| `xl` | `1366px` | Desktop |

### Radius & Shadow

- `--radius-sm`: `0.375rem` (6px) — badge, tag, chip
- `--radius-md`: `0.5rem` (8px) — kartu, input, tombol
- `--radius-lg`: `0.625rem` (10px) — modal, sheet
- `--radius-full`: `9999px` — avatar, pill, FAB `+`
- `--shadow-sm`: `0 1px 3px var(--color-shadow)` (aktif di terang; `none` di gelap)
- `--shadow-md`: `0 2px 8px var(--color-shadow)`

---

## 6. Komponen UI

### 6.1 Tombol
- **Min height:** `3rem` (48px pada skala Normal). Padding `0 1.25rem`.
- **Varian:**
  - **Primer:** background `--color-primary`, teks `--color-on-primary`
  - **Sekunder:** background transparent, teks `--color-primary`, border `1.5px solid --color-primary`
  - **Aksen:** background `--color-accent`, teks `--color-on-accent`. Hover mempertahankan warna latar yang sama dengan penekanan border `2px solid var(--color-on-accent)` (atau `scale(0.99)` saat ditekan) agar tidak berlawanan arah menjadi lebih terang dan kontras tetap terjaga.
  - **Danger:** background `--color-danger`, teks `--color-on-danger`
  - **Ghost:** background transparent, teks `--color-text-secondary`
- Focus ring: `outline: 0.125rem solid var(--color-primary); outline-offset: 0.125rem;`
- Tombol aksi cepat (dashboard): tinggi minimal `4rem`, ikon + label jelas.

### 6.2 Input, Select, Checkbox, Radio
- Label di atas input (`font-weight: 600`, `--text-sm`).
- Input/select tinggi minimum `3rem`, border `1.5px solid var(--color-border-input)`
  (kontras `>= 3:1` terhadap permukaan & latar).
- Checkbox dan radio: ukuran sentuh minimum `1.5rem × 1.5rem` dalam wadah `3rem`
  tinggi, border `--color-border-input`.
- Placeholder & helper text memakai `--color-text-secondary` (bukan tertiary).
- Input angka: `inputmode="decimal"` atau `inputmode="numeric"`.

### 6.3 Stepper Angka Besar (`+` / `-`)
Untuk pencatatan cepat jumlah telur, ekor, kg di HP tanpa mengetik lama:
- Tiga bagian sejajar dengan total tinggi `3.25rem` (52px+):
  - Tombol **`-`** (`min-width: 3.5rem`, tinggi `3.25rem`, `aria-label="Kurangi"`)
  - Input angka di tengah (`tabular-nums`, font `1.25rem`, bold, rata tengah)
  - Tombol **`+`** (`min-width: 3.5rem`, tinggi `3.25rem`, `aria-label="Tambah"`)
- Bisa disertai tombol lompat cepat di bawahnya (mis. `+10`, `+30` untuk satu rak telur).

### 6.4 Pilihan Tanggal Cepat
Untuk form pencatatan harian:
- Tiga pilihan kartu/pill sejajar (`min-height: 3rem`):
  - **Hari ini** (aktif default, menampilkan tanggal ringkas mis. `"27 Nov"`)
  - **Kemarin** (`"26 Nov"`)
  - **Pilih tanggal** (membuka input `<input type="date">` saat dipilih)

### 6.5 Banner Status Koneksi & Antrian Sinkronisasi
Ditampilkan di bagian atas konten utama (atau menempel di bawah top bar):
- **Online:** indikator titik/ikon hijau + teks `"Online · Semua catatan tersimpan"`
  (ringkas di desktop/HP, atau tampil penuh saat baru kembali online / ada antrian).
- **Offline:** background `--color-warning-light`, border `--color-warning`,
  teks `--color-warning-text` + ikon awan terputus + teks jelas:
  `"Offline — 3 catatan menunggu dikirim"` + tombol lihat/kelola antrian.
- **Sedang mengirim:** indikator sync + `"Mengirim 3 catatan..."`.

### 6.6 Kartu (Card)
- **Latar:** `--color-surface` (putih di terang, `#1C221D` di gelap).
- **Border:** `1px solid var(--color-border-light)`.
- **Radius:** `--radius-md` (`0.5rem`).
- **Shadow:** `--shadow-sm` di tema terang; `none` di tema gelap.
- **Padding:** `--space-4` (ringkas) atau `--space-6` (isi lebih luas).
- Kartu di dalam kartu (sub-section) memakai `--color-surface-alt` tanpa shadow.

### 6.7 Badge & Tag
- **Ukuran:** `font-size: --text-xs`, padding `--space-1 --space-2`, `border-radius: --radius-sm`.
- **Varian warna:**
  - **Sukses:** teks `--color-primary`, latar `--color-primary-light`.
  - **Peringatan:** teks `--color-warning-text`, latar `--color-warning-light`.
  - **Bahaya:** teks `--color-danger`, latar `--color-danger-light`.
  - **Info:** teks `--color-info`, latar `--color-info-light`.
  - **Aksen:** teks `--color-accent-text`, latar `--color-accent-light`.
  - **Netral:** teks `--color-text-secondary`, latar `--color-surface-alt`.
- Selalu disertai ikon atau teks deskriptif — warna bukan satu-satunya penanda.
- **Konsistensi status lintas halaman (checklist review Fase 1):** badge/status yang merepresentasikan kondisi yang sama (mis. *"masa henti obat belum selesai"*) **wajib memakai token warna status yang sama** di seluruh tempat kemunculannya (Beranda, Daftar, dan Detail), tidak boleh berbeda karena konteks kartu/tabel.

### 6.8 Tabel & Kartu Daftar Mobile (Dengan Aksi Terlihat)
- **Desktop (`>= lg`):** tabel dengan `<caption>`, `<th scope="col">`,
  kolom angka memakai `tabular-nums`.
- **Tablet (`md`–`lg`):** kartu daftar **2 kolom** agar kolom dan tombol aksi
  tidak terpotong pada lebar `768px`.
- **HP (`< md`):** kartu daftar **1 kolom** vertikal.
- **Aksi utama langsung terlihat:** setiap kartu menampilkan **1–2 tombol aksi
  utama** secara langsung (mis. `Catat Bobot` + `Lihat`) dengan tinggi minimal
  `2.75rem–3rem`, **tanpa menyembunyikan aksi penting di balik menu titik-tiga (`...`)**.

### 6.9 Progress, Kapasitas, & Stok (Tanpa Inline Style)
Karena CSP `style-src 'self'` **melarang atribut `style="..."` pada elemen HTML**:
- Bar kapasitas kandang / sisa stok / progres siklus tanam **DILARANG** memakai
  `style="width: 40%"`.
- Gunakan elemen HTML native **`<meter>`** atau **`<progress>`** yang di-style
  lewat CSS eksternal, ATAU kelas bertingkat (`.bar-fill--20`, `.bar-fill--40`, dst.).

### 6.10 Toast, Konfirmasi, & Halaman "Tempat Sampah"
Aturan waktu tampil toast & aksesibilitas:
1. **Toast Sukses / Info:** hilang otomatis setelah **5 detik**.
   Atribut: `role="status" aria-live="polite"`.
2. **Toast Urungkan (setelah hapus lunak/soft delete):** tampil **10 detik**
   dengan bar/angka hitung mundur (`<progress>`) yang **berhenti otomatis saat
   pointer hover atau keyboard focus** masuk ke toast, disertai tombol besar
   `"Urungkan"`. Atribut: `role="status" aria-live="polite"`.
3. **Toast Error:** **TIDAK hilang otomatis**; hanya hilang saat pengguna menekan
   tombol `"Tutup"`. Atribut: `role="alert" aria-live="assertive"`.
4. **Posisi di HP (`< md`):** muncul di **atas bottom navigation** dan
   menghormati `env(safe-area-inset-bottom)` (`bottom: calc(4.75rem + env(safe-area-inset-bottom))`).
5. **Halaman "Tempat Sampah":** selain toast Urungkan 10 detik, setiap data yang
   dihapus lunak masuk ke satu halaman terpusat **Pengaturan > Tempat Sampah**
   (`/settings/trash`) dan disimpan **30 hari** sebelum dibersihkan otomatis.
   Tombol **"Sampah (N)"** di setiap halaman daftar (Daftar Hewan, Daftar Barang,
   dll.) adalah **tautan** ke `/settings/trash?entity=<jenis>` dengan filter
   jenis entitas terisi otomatis (satu halaman, satu query, filter berbeda —
   bukan implementasi Tempat Sampah terpisah per modul). Pengguna (Pemilik/Manajer)
   dapat memulihkan data kapan saja dalam 30 hari tersebut.

### 6.11 Alert, Empty State, & Loading State
- **Alert:** border kiri `0.25rem`, ikon + judul/teks (mis. `--color-warning-text`
  di atas `--color-warning-light`).
- **Empty State:** ilustrasi SVG garis sederhana + penjelasan singkat + satu tombol aksi utama.
- **Loading State:** kelas `htmx-request` menampilkan indikator/spinner sederhana tanpa animasi berlebihan.

---

## 7. Navigasi Responsif

### 7.1 Desktop (`>= lg` / `1024px+`)
- Sidebar kiri penuh (`15rem` / 240px): logo + nama app, pemilih farm (farm
  switcher), maksimal 7 menu utama (**Beranda, Ternak, Kebun, Stok, Uang, Tugas,
  Pengaturan**), serta info pengguna di bawah.
- Top bar desktop menampilkan: kolom pencarian (Fase 2), notifikasi (lonceng +
  badge), pemilih ukuran huruf (`Normal` / `Besar` / `Sangat besar`), tombol ganti tema, toggle
  Mode Sederhana/Lengkap, dan menu avatar.

### 7.2 Tablet (`md`–`lg` / `768px–1023px`)
- **Rail ikon `4rem` (64px) di sebelah kiri** yang selalu terlihat agar menu utama
  langsung dapat ditekan satu ketukan (bukan hanya tombol hamburger).
- Setiap item rail menampilkan ikon 24px + label ringkas (`0.75rem–0.8125rem`) atau
  tooltip, plus tombol di atas rail untuk memperluas menjadi drawer label penuh.
- **Konsistensi label menu:** seluruh navigasi (sidebar desktop, rail tablet,
  menu HP, dan dokumentasi) wajib memakai label resmi yang sama: **`Pengaturan`**
  (tidak disingkat menjadi *"Atur"*).

### 7.3 HP (`< md` / `< 768px`)
- **Top bar HP (ringkas, tidak penuh):** **HANYA** menampilkan:
  1. Nama farm aktif (atau pemilih farm ringkas)
  2. Ikon lonceng notifikasi + badge angka
  3. Avatar pengguna (membuka menu akun, pilihan **Tema**, **Ukuran Huruf**, dan
     toggle **Mode Sederhana/Lengkap** — ketiganya juga ada di *Pengaturan > Tampilan*).
- **Bottom Navigation Bar** (tinggi `4.25rem` + `env(safe-area-inset-bottom)`),
  5 slot dengan label `"Menu"` pada slot kanan (menggantikan `"Lainnya"`).
  Slot navigasi menyesuaikan **`farms.business_focus`** dari onboarding:
  - **Usaha Ternak saja:** `[ Beranda ] [ Ternak ] [ + ] [ Stok ] [ Menu ]`
  - **Usaha Tani saja:** `[ Beranda ] [ Kebun ] [ + ] [ Stok ] [ Menu ]`
  - **Usaha Campuran (keduanya):** `[ Beranda ] [ Ternak ] [ + ] [ Kebun ] [ Menu ]`
    *(Stok, Uang, Tugas, Tempat Sampah, dan Pengaturan diakses dari `Menu`)*.
- Tombol tengah **`+`** (`3.5rem × 3.5rem`) membuka sheet aksi cepat satu jempol.

---

## 8. Ikon, Animasi, & Pengujian CSP

- **Ikon:** Lucide SVG sprite di `/static/icons/`, `stroke-width: 2`, selalu
  disertai label teks (atau `aria-label` + label terlihat pada nav).
- **Animasi:** maksimal `150ms ease-out`; `@media (prefers-reduced-motion: reduce)`
  menonaktifkan seluruh transisi.
- **Uji CSP Fase 1:** membuat halaman uji khusus dengan header CSP produksi
  (`default-src 'none'; script-src 'self'; style-src 'self'; ...`) untuk memastikan
  **uPlot**, **HTMX** (`allowEval=false`, `includeIndicatorStyles=false`), dan
  **Alpine CSP** (`Alpine.data()` eksternal) bekerja tanpa error konsol CSP.

---

## 9. Hal yang DILARANG

- ❌ Gradasi ungu-biru, neon, glassmorphism, blob dekoratif.
- ❌ Teks dengan `--color-text-tertiary`.
- ❌ Atribut `style="..."` atau `<script>` inline di HTML.
- ❌ Sudut terlalu bulat (`> 10px` kecuali avatar/pill/FAB) atau shadow berat.
- ❌ Emoji sebagai ikon UI, teks lorem ipsum, sapaan generik, nama fiktif generik.
- ❌ Aksi penting kartu HP disembunyikan di balik menu titik-tiga.
