# Lumbung — Toolchain Dev

> Versi dipin per 2026-11-30.
> Perbarui dokumen ini setiap kali versi tool dinaikkan.

## Prasyarat Sistem

- **Go 1.24+** (sudah tercantum di `go.mod`)
- **WSL2** (Ubuntu 22.04 / 24.04 direkomendasikan)
- **Docker Desktop** dengan integrasi WSL2

## Dev Tools yang Diperlukan

| Tool            | Versi dipin              | Fungsi                                |
| --------------- | ------------------------ | ------------------------------------- |
| `templ`         | v0.3.819                 | Kompilasi file `.templ` → `_templ.go` |
| `tailwindcss`   | v3.4.17 (standalone CLI) | Build CSS                             |
| `goose`         | v3.24.3                  | Migrasi database PostgreSQL           |
| `sqlc`          | v1.29.0                  | Generate kode Go dari query SQL       |
| `golangci-lint` | v1.64.8                  | Linter Go                             |
| `govulncheck`   | latest                   | Pemindai kerentanan dependensi        |
| `gosec`         | v2.22.4                  | Pemindai keamanan kode                |

## Instalasi

> **Catatan:** Langkah yang membutuhkan `sudo` dijalankan oleh pemilik sendiri.
> Setelah instalasi, verifikasi dengan `make tools-verify`.

### 1. templ

```sh
go install github.com/a-h/templ/cmd/templ@v0.3.819
```

### 2. Tailwind CSS Standalone CLI

```sh
curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v3.4.17/tailwindcss-linux-x64
chmod +x tailwindcss-linux-x64
sudo mv tailwindcss-linux-x64 /usr/local/bin/tailwindcss
```

### 3. goose

```sh
go install github.com/pressly/goose/v3/cmd/goose@v3.24.3
```

### 4. sqlc

```sh
curl -sSfL https://raw.githubusercontent.com/sqlc-dev/sqlc/main/scripts/install.sh \
  | sh -s -- -b /usr/local/bin v1.29.0
```

### 5. golangci-lint

```sh
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh \
  | sh -s -- -b /usr/local/bin v1.64.8
```

### 6. govulncheck

```sh
go install golang.org/x/vuln/cmd/govulncheck@latest
```

### 7. gosec

```sh
curl -sfL https://raw.githubusercontent.com/securego/gosec/master/install.sh \
  | sh -s -- -b /usr/local/bin v2.22.4
```

## Verifikasi

Setelah instalasi selesai:

```sh
make tools-verify
```

Output yang diharapkan:

```
=== Verifikasi Dev Tools ===
templ:         v0.3.819
tailwindcss:   3.4.17
goose:         v3.24.3
sqlc:          v1.29.0
golangci-lint: golangci-lint has version v1.64.8 ...
govulncheck:   v0.x.x
gosec:         v2.22.4
go:            go version go1.24.x linux/amd64
```

## Versi Aktual (diisi setelah instalasi)

> Isi bagian ini setelah menjalankan `make tools-verify`.

| Tool            | Versi aktual | Tanggal verifikasi |
| --------------- | ------------ | ------------------ |
| `templ`         |              |                    |
| `tailwindcss`   |              |                    |
| `goose`         |              |                    |
| `sqlc`          |              |                    |
| `golangci-lint` |              |                    |
| `govulncheck`   |              |                    |
| `gosec`         |              |                    |
| `go`            |              |                    |
