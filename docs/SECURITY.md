# Lumbung — Dokumentasi Keamanan (SECURITY.md)

> Referensi Arsitektur: `docs/DECISIONS.md` & `docs/ERD.md` (v0.5)

---

## 1. Model Peran & Izin (RBAC)

Setiap pengguna memiliki peran per lokasi usaha (`memberships.role`):

| Kemampuan | Pemilik (`owner`) | Manajer (`manager`) | Pekerja (`worker`) | Pengamat (`viewer`) |
|---|:---:|:---:|:---:|:---:|
| Melihat data usaha | Ya | Ya | Ya | Ya |
| Catat kegiatan harian (telur, pakan, panen, stok pakai) | Ya | Ya | Ya | Tidak |
| Kelola data induk (kandang, spesies, barang, supplier) | Ya | Ya | Tidak | Tidak |
| Kelola keuangan, penjualan, HPP | Ya | Ya | Tidak | Tidak |
| Pulihkan data dari Tempat Sampah | Ya | Ya | Tidak | Tidak |
| Kelola pengguna & hak akses | Ya | Tidak | Tidak | Tidak |
| Kelola backup & unduh arsip | Ya | Tidak | Tidak | Tidak |

**Safeguard Pemilik Terakhir (`D-040`):** Aplikasi menolak penonaktifan atau penghapusan membership `'owner'` aktif terakhir pada suatu farm.

---

## 2. Role Database & Row-Level Security (RLS)

| Role | `BYPASSRLS` | Fungsi |
|---|---|---|
| `lumbung_migrator` | Ya | Pemilik skema, migrasi `goose`, dan seed awal. **Tidak dipakai runtime aplikasi.** |
| `lumbung_backup` | Ya | Khusus `pg_dump` pada container backup (`SELECT` saja). |
| `lumbung_app` | **Tidak** | Runtime aplikasi web dan scheduler in-process. Tunduk penuh pada `FORCE ROW LEVEL SECURITY`. |
| `lumbung_readonly` | **Tidak** | Laporan dalam konteks `farm_id` tertentu (`SELECT` tunduk RLS). |

- Setiap transaksi HTTP men-set `app.current_user_id` dan `app.current_farm_id` secara lokal transaksi (`set_config(..., true)`).
- Tanpa `set_config`, `app_current_farm_id()` mengembalikan `NULL` dan seluruh query mengembalikan **0 baris** (default-deny).

---

## 3. Daftar Fungsi `SECURITY DEFINER`

Seluruh fungsi di bawah dimiliki oleh `lumbung_migrator`, memakai `SET search_path = pg_catalog, public`, dicabut hak `EXECUTE` dari `PUBLIC`, dan diberikan hanya kepada `lumbung_app`:

- **Pra-Auth & Sesi:** `auth_get_credentials_for_login`, `auth_get_user_secrets`, `auth_update_user_secrets`, `auth_create_session`, `auth_get_session_by_token`, `auth_touch_session`, `auth_delete_session`, `auth_cleanup_expired_sessions`
- **Rate Limit (`login_attempts`):** `auth_record_login_attempt`, `auth_check_login_rate_limit`, `auth_cleanup_login_attempts`
- **Bootstrap (`setup_tokens`):** `setup_has_users`, `setup_create_token`, `setup_has_active_token`, `setup_create_initial_admin`
- **Admin:** `admin_create_user`, `admin_update_user_status`, `admin_reset_user_password`
- **Scheduler Lintas-Farm:** `jobs_get_due_system_wide`
- **Integritas Ledger & Ternak:** `update_lot_remaining`, `update_flock_count`

---

## 4. Manajemen Kunci Enkripsi & Backup

1. **Kunci AES-256-GCM (`ENCRYPTION_KEYS`):**
   - Dipakai untuk `users.totp_secret_enc`, `users.recovery_codes`, `users.phone_encrypted`, `suppliers.phone_encrypted`, dan `customers.phone_encrypted`.
   - Setiap ciphertext diawali **1 byte versi kunci** (`0x01`, `0x02`, ...).
   - **WAJIB backup `ENCRYPTION_KEYS` terpisah dari database.** Jika hilang, kode 2FA dan nomor telepon tidak dapat didekripsi.
2. **Kunci Backup `age`:**
   - Server **hanya** menyimpan `AGE_PUBLIC_KEY`.
   - **Private Key `age` wajib disimpan di luar server** (password manager / cetak kertas).

---

## 5. Catatan Risiko Antrian Offline (IndexedDB)

- Catatan offline di browser HP diikat ke pasangan `(user_id, farm_id)` dan hanya dikirim saat pengguna & farm yang sama login.
- **Risiko perangkat bersama:** Data di IndexedDB browser tidak terenkripsi. Pada HP yang dipakai bergantian oleh beberapa orang, gunakan tombol **"Hapus antrian di perangkat ini"** sebelum berganti pengguna, dan perhatikan peringatan saat logout bila masih ada catatan tertunda.
