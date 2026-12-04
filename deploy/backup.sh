#!/usr/bin/env sh
# ==============================================================================
# Lumbung — Skrip Backup Harian Terenkripsi (age + SHA-256)
# Berjalan sebagai role lumbung_backup (BYPASSRLS + SELECT only)
# ==============================================================================
set -eu

: "${BACKUP_DATABASE_URL:?BACKUP_DATABASE_URL wajib diisi}"
: "${AGE_PUBLIC_KEY:?AGE_PUBLIC_KEY wajib diisi}"
BACKUP_DIR="${BACKUP_DIR:-/backups}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"

mkdir -p "$BACKUP_DIR"

STAMP="$(date -u +%Y%m%d-%H%M%S)"
OUT_FILE="$BACKUP_DIR/lumbung-${STAMP}.sql.gz.age"
SHA_FILE="${OUT_FILE}.sha256"

# Dump seluruh database lalu kompres & enkripsi dengan age public key
pg_dump "$BACKUP_DATABASE_URL" --no-owner --no-privileges \
  | gzip -c \
  | age -r "$AGE_PUBLIC_KEY" -o "$OUT_FILE"

sha256sum "$OUT_FILE" > "$SHA_FILE"

# Uji integritas otomatis (D-025): header age valid, ukuran > 100 byte, sha256 cocok
FILE_SIZE="$(wc -c < "$OUT_FILE")"
if [ "$FILE_SIZE" -lt 100 ]; then
  echo "ERROR: Ukuran backup terlalu kecil ($FILE_SIZE bytes)"
  exit 1
fi
head -n 1 "$OUT_FILE" | grep -q "^age-encryption.org/"
sha256sum -c "$SHA_FILE" >/dev/null

# Bersihkan backup lebih lama dari RETENTION_DAYS
find "$BACKUP_DIR" -name "lumbung-*.sql.gz.age*" -mtime "+${RETENTION_DAYS}" -delete

echo "Backup selesai dan terverifikasi: $OUT_FILE ($FILE_SIZE bytes)"
