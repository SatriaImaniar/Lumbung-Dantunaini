#!/usr/bin/env sh
# ==============================================================================
# Lumbung — Inisialisasi 4 Role Database (D-030 & ERD v0.5)
# 1. lumbung_migrator : BYPASSRLS, pemilik skema (migrasi goose & seed)
# 2. lumbung_backup   : BYPASSRLS, hanya SELECT (khusus pg_dump)
# 3. lumbung_app      : Tanpa BYPASSRLS, tunduk penuh pada RLS
# 4. lumbung_readonly : Tanpa BYPASSRLS, hanya SELECT sesuai RLS (laporan)
# ==============================================================================
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE ROLE lumbung_migrator WITH LOGIN PASSWORD '${LUMBUNG_MIGRATOR_PASSWORD}' BYPASSRLS;
    CREATE ROLE lumbung_backup   WITH LOGIN PASSWORD '${LUMBUNG_BACKUP_PASSWORD}'   BYPASSRLS;
    CREATE ROLE lumbung_app      WITH LOGIN PASSWORD '${LUMBUNG_APP_PASSWORD}'      NOBYPASSRLS;
    CREATE ROLE lumbung_readonly WITH LOGIN PASSWORD '${LUMBUNG_READONLY_PASSWORD}' NOBYPASSRLS;

    GRANT ALL PRIVILEGES ON DATABASE ${POSTGRES_DB} TO lumbung_migrator;
    GRANT USAGE, CREATE ON SCHEMA public TO lumbung_migrator;

    GRANT CONNECT ON DATABASE ${POSTGRES_DB} TO lumbung_backup, lumbung_app, lumbung_readonly;
    GRANT USAGE ON SCHEMA public TO lumbung_backup, lumbung_app, lumbung_readonly;

    -- Hak default untuk objek yang dibuat oleh lumbung_migrator
    ALTER DEFAULT PRIVILEGES FOR ROLE lumbung_migrator IN SCHEMA public
        GRANT SELECT ON TABLES TO lumbung_backup, lumbung_readonly;
    ALTER DEFAULT PRIVILEGES FOR ROLE lumbung_migrator IN SCHEMA public
        GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO lumbung_app;
    ALTER DEFAULT PRIVILEGES FOR ROLE lumbung_migrator IN SCHEMA public
        GRANT USAGE, SELECT ON SEQUENCES TO lumbung_app;
EOSQL
