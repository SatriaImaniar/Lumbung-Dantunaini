# Lumbung — Toolchain Dev

> Versi dipin per 2026-11-30 (rev 2: versi aktual diisi setelah verifikasi).
> Perbarui dokumen ini setiap kali versi tool dinaikkan.

## Prasyarat Sistem

- **Go 1.27.4** (di WSL Ubuntu)
- **PostgreSQL 16.15** (server aktif di WSL, digunakan untuk integration test)
- **WSL2** Ubuntu (direkomendasikan)
- **Docker Desktop** dengan integrasi WSL2

## Dev Tools yang Diperlukan

| Tool            | Versi dipin              | Fungsi                                          |
| --------------- | ------------------------ | ----------------------------------------------- |
| `go`            | 1.27.4                   | Kompilasi, test, tooling                        |
| `postgresql`    | 16.15                    | Database server (di WSL untuk integration test) |
| `templ`         | v0.3.1118                | Kompilasi file `.templ` → `_templ.go`           |
| `tailwindcss`   | v3.4.17 (standalone CLI) | Build CSS                                       |
| `goose`         | v3.30.2                  | Migrasi database PostgreSQL                     |
| `sqlc`          | v1.31.1                  | Generate kode Go dari query SQL                 |
| `golangci-lint` | v2.15.0                  | Linter Go (v2.x, bukan v1.x)                    |
| `govulncheck`   | v1.10.0                  | Pemindai kerentanan dependensi                  |
| `gosec`         | v2.30.0                  | Pemindai keamanan kode                          |

## Instalasi

> **Catatan:** Langkah yang membutuhkan `sudo` dijalankan oleh pemilik sendiri.
> Setelah instalasi, verifikasi dengan `make tools-verify`.

### 1. templ

```sh
go install github.com/a-h/templ/cmd/templ@v0.3.1118
```

### 2. Tailwind CSS Standalone CLI

```sh
curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v3.4.17/tailwindcss-linux-x64
chmod +x tailwindcss-linux-x64
sudo mv tailwindcss-linux-x64 /usr/local/bin/tailwindcss
```

### 3. goose

```sh
go install github.com/pressly/goose/v3/cmd/goose@v3.30.2
```

### 4. sqlc

```sh
curl -sSfL https://raw.githubusercontent.com/sqlc-dev/sqlc/main/scripts/install.sh \
  | sh -s -- -b /usr/local/bin v1.31.1
```

### 5. golangci-lint (v2.x)

```sh
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh \
  | sh -s -- -b /usr/local/bin v2.15.0
```

### 6. govulncheck

```sh
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
```

### 7. gosec

```sh
curl -sfL https://raw.githubusercontent.com/securego/gosec/master/install.sh \
  | sh -s -- -b /usr/local/bin v2.30.0
```

## Verifikasi

Setelah instalasi selesai:

```sh
make tools-verify
```

## Versi Aktual (diisi setelah instalasi)

> Isi bagian ini setelah menjalankan `make tools-verify`.

| Tool            | Versi aktual | Tanggal verifikasi |
| --------------- | ------------ | ------------------ |
| `go`            | 1.27.4       |                    |
| `postgresql`    | 16.15        |                    |
| `templ`         | v0.3.1118    |                    |
| `tailwindcss`   | v3.4.17      |                    |
| `goose`         | v3.30.2      |                    |
| `sqlc`          | v1.31.1      |                    |
| `golangci-lint` | v2.15.0      |                    |
| `govulncheck`   | v1.10.0      |                    |
| `gosec`         | v2.30.0      |                    |
