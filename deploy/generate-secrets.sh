#!/usr/bin/env sh
# ==============================================================================
# Lumbung — Generator Kunci & Rahasia Awal (D-024, D-025)
# HANYA age PUBLIC KEY yang disimpan di server.
# PRIVATE KEY wajib dicatat Pemilik di luar server (password manager / kertas).
# ==============================================================================
set -eu

if ! command -v age-keygen >/dev/null 2>&1 || ! command -v age >/dev/null 2>&1; then
  echo "ERROR: 'age' dan 'age-keygen' belum terpasang."
  echo "Instal terlebih dahulu (mis. apt install age / brew install age)."
  exit 1
fi

if ! command -v openssl >/dev/null 2>&1; then
  echo "ERROR: 'openssl' belum terpasang."
  exit 1
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

AGE_KEY_FILE="$TMP_DIR/age.key"
age-keygen -o "$AGE_KEY_FILE" 2>/dev/null
AGE_PUBLIC="$(grep '^# public key:' "$AGE_KEY_FILE" | awk '{print $4}')"
AGE_SECRET="$(grep '^AGE-SECRET-KEY-' "$AGE_KEY_FILE")"

AES_KEY="$(openssl rand -hex 32)"
PG_SUPER="$(openssl rand -base64 24 | tr -d '/+=')"
PG_MIGRATOR="$(openssl rand -base64 24 | tr -d '/+=')"
PG_APP="$(openssl rand -base64 24 | tr -d '/+=')"
PG_BACKUP="$(openssl rand -base64 24 | tr -d '/+=')"
PG_READONLY="$(openssl rand -base64 24 | tr -d '/+=')"

echo "========================================================================"
echo "  PERINGATAN PENTING: SIMPAN KUNCI DI BAWAH INI DI LUAR SERVER!"
echo "  Server HANYA menyimpan Public Key. Tanpa Private Key di bawah,"
echo "  backup terenkripsi TIDAK DAPAT dibuka jika server rusak."
echo "========================================================================"
echo ""
echo "AGE PRIVATE KEY (JANGAN SIMPAN DI .env SERVER):"
echo "  $AGE_SECRET"
echo ""
echo "ENCRYPTION_KEYS (backup terpisah juga! Hilang = 2FA & no HP tidak terbaca):"
echo "  1:$AES_KEY"
echo ""
echo "------------------------------------------------------------------------"
echo "VERIFIKASI DEKRIPSI CONTOH (D-025)"
echo "Membuat berkas uji terenkripsi verify.txt.age ..."
echo "lumbung-verify-ok" | age -r "$AGE_PUBLIC" -o "$TMP_DIR/verify.txt.age"
DECRYPTED="$(age -d -i "$AGE_KEY_FILE" "$TMP_DIR/verify.txt.age")"
if [ "$DECRYPTED" != "lumbung-verify-ok" ]; then
  echo "ERROR: Verifikasi dekripsi age gagal!"
  exit 1
fi
echo "Verifikasi dekripsi age BERHASIL."
echo "------------------------------------------------------------------------"
echo ""
echo "Salin nilai berikut ke file .env di server:"
echo "AGE_PUBLIC_KEY=$AGE_PUBLIC"
echo "ENCRYPTION_KEYS=1:$AES_KEY"
echo "POSTGRES_SUPERUSER_PASSWORD=$PG_SUPER"
echo "LUMBUNG_MIGRATOR_PASSWORD=$PG_MIGRATOR"
echo "LUMBUNG_APP_PASSWORD=$PG_APP"
echo "LUMBUNG_BACKUP_PASSWORD=$PG_BACKUP"
echo "LUMBUNG_READONLY_PASSWORD=$PG_READONLY"
echo "DATABASE_URL=postgres://lumbung_app:${PG_APP}@postgres:5432/lumbung?sslmode=disable"
echo "MIGRATOR_DATABASE_URL=postgres://lumbung_migrator:${PG_MIGRATOR}@postgres:5432/lumbung?sslmode=disable"
echo "BACKUP_DATABASE_URL=postgres://lumbung_backup:${PG_BACKUP}@postgres:5432/lumbung?sslmode=disable"
