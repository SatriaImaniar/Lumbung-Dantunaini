# Lumbung — Entity Relationship Diagram (ERD) Final

> Versi: **0.5 (Fase 0 Final)**
> Tanggal: 2026-11-27
> Referensi Keputusan: `docs/DECISIONS.md`

---

## 1. Daftar Perubahan

### v0.4 → v0.5

1. **Kebijakan RLS `audit_log` INSERT (`D-043`):**
   - Tambah `audit_log_insert` (`FOR INSERT`) dengan `WITH CHECK (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL)` agar `lumbung_app` hanya bisa menyisipkan log milik farm aktif atau event sistem (`farm_id IS NULL`).
2. **Kebijakan RLS `jobs` `FOR ALL` (`D-043`):**
   - Ganti `jobs_read` (`FOR SELECT`) menjadi `jobs_isolation` (`FOR ALL`) dengan `USING` dan `WITH CHECK`: `farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL`.
   - Integration test wajib untuk `INSERT` ke `audit_log` dan `jobs` sebagai `lumbung_app` pada konteks `farm_id` ter-set dan `farm_id IS NULL`.
3. **CHECK constraint `event_type` (`D-044`):**
   - `animal_events.event_type`: `CHECK (event_type IN ('weigh','vaccine','medication','move','note','photo','status_change'))`.
   - `flock_events.event_type`: `CHECK (event_type IN ('mortality','cull','harvest','sell','transfer_out','transfer_in','adjustment','count','weigh_sample','vaccine','medication','move'))`.
4. **Trigger `update_flock_count()` menangani event `'count'` (`D-044`):**
   - Jika `event_type = 'count'`: SET `current_count = NEW.quantity` (absolut, bukan delta), dan simpan `previous_count` serta `diff` di `data JSONB`.
   - Event non-pengaruh jumlah (`'weigh_sample'`, `'vaccine'`, `'medication'`, `'move'`) di-whitelist eksplisit; tipe lain melempar `RAISE EXCEPTION`.
5. **Trigger `update_lot_remaining()` auto-depleted (`D-045`):**
   - Otomatis SET `status = 'depleted'` saat `remaining_qty = 0`, dan kembali `'active'` bila `adjustment` positif menambah stok lagi.

*(Riwayat v0.3 → v0.4: `lots` per gudang & jejak transfer, proteksi `flocks.current_count`, immutability `items.base_unit`, `jobs.farm_id` NULLABLE, constraint nominal hutang/piutang & opname.)*

*(Riwayat v0.2 → v0.3: 4 role DB termasuk `lumbung_backup`/`lumbung_migrator` `BYPASSRLS`, column-level `SELECT` pada `users`, `users_team_read`, `memberships_self_read`, `audit_log_read`, lot per pembelian tanpa `is_default`, `stock_movements` sign `CHECK`, template statis Go `embed`.)*

---

## 2. Konvensi Umum

- **Primary Key:** `UUID` (UUIDv7 dibuat di lapisan aplikasi / client offline; `DEFAULT gen_random_uuid()` hanya fallback).
- **Idempotency:** operasi tulis dari antrian offline memakai `INSERT ... ON CONFLICT (id) DO NOTHING` dengan validasi kepemilikan & payload (mengembalikan `409 Conflict` bila tidak cocok).
- **Kolom Standar Tabel Data:** kecuali disebut lain, setiap tabel data memiliki:
  - `id UUID PRIMARY KEY`
  - `farm_id UUID NOT NULL REFERENCES farms(id)`
  - `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`
  - `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`
  - `created_by UUID REFERENCES users(id)`
  - `deleted_at TIMESTAMPTZ` (soft delete; retensi Tempat Sampah 30 hari)
- **Uang:** `BIGINT` (Rupiah bulat), kecuali `unit_price` / `unit_cost` bernilai `NUMERIC(14,4)` untuk mencegah error pembulatan satuan kecil.

---

## 3. Diagram Relasi Utama (Mermaid)

```mermaid
erDiagram
    farms ||--o{ memberships : has
    users ||--o{ memberships : has
    users ||--o{ sessions : owns
    farms ||--o{ facilities : contains
    farms ||--o{ units : defines
    farms ||--o{ transaction_categories : defines
    farms ||--o{ species : defines
    farms ||--o{ crop_types : defines
    farms ||--o{ item_categories : defines
    farms ||--o{ items : stores
    farms ||--o{ suppliers : works_with
    farms ||--o{ customers : sells_to
    farms ||--o{ transactions : records
    farms ||--o{ tasks : schedules

    species ||--o{ breeds : has
    species ||--o{ animals : categorizes
    species ||--o{ flocks : categorizes
    species ||--o{ vaccine_schedules : has

    animals ||--o{ animal_events : logs
    animals ||--o{ health_records : has
    animals ||--o{ breeding_records : participates
    animals ||--o{ feeding_logs : eats
    animals ||--o{ production_logs : yields

    flocks ||--o{ flock_events : logs
    flocks ||--o{ health_records : has
    flocks ||--o{ feeding_logs : eats
    flocks ||--o{ production_logs : yields

    crop_types ||--o{ varieties : has
    crop_types ||--o{ crop_cycles : planted_as
    facilities ||--o{ crop_cycles : hosts
    crop_cycles ||--o{ crop_activities : has
    crop_cycles ||--o{ harvests : yields
    crop_cycles ||--o{ pest_records : affected_by

    units ||--o{ items : base_unit
    units ||--o{ stock_movements : unit_ref
    items ||--o{ unit_conversions : converts
    items ||--o{ lots : stocked_in
    items ||--o{ stock_movements : moves
    lots ||--o{ stock_movements : allocates
    stocktakes ||--o{ stocktake_items : details

    transaction_categories ||--o{ transactions : categorizes
    customers ||--o{ sales : buys
    sales ||--o{ sale_items : contains
    suppliers ||--o{ payables : owed
    customers ||--o{ receivables : owes

    users ||--o{ tasks : assigned_to
    users ||--o{ notifications : receives
```

---

## 4. Spesifikasi Lengkap Tabel (38 Tabel)

### 4.1 Grup System & Auth

#### `farms` (Root tenant; tanpa `farm_id`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `UUID` | PK |
| `name` | `TEXT` | `NOT NULL` |
| `slug` | `TEXT` | `UNIQUE NOT NULL` |
| `business_focus` | `TEXT` | `NOT NULL DEFAULT 'mixed' CHECK (business_focus IN ('livestock','crops','mixed'))` |
| `description` | `TEXT` | |
| `timezone` | `TEXT` | `NOT NULL DEFAULT 'Asia/Jakarta'` |
| `settings` | `JSONB` | `NOT NULL DEFAULT '{}'` |
| `created_at`, `updated_at`, `deleted_at` | `TIMESTAMPTZ` | |

#### `users` (Tanpa `farm_id`; RLS via `app_current_user_id()`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `UUID` | PK |
| `username` | `TEXT` | `UNIQUE NOT NULL` |
| `display_name` | `TEXT` | `NOT NULL` |
| `email` | `TEXT` | |
| `phone_encrypted` | `BYTEA` | AES-256-GCM + 1-byte key version prefix |
| `password_hash` | `TEXT` | `NOT NULL` (Argon2id m=46MiB, t=2, p=1) |
| `totp_secret_enc` | `BYTEA` | AES-256-GCM + 1-byte version; `NULL` = nonaktif |
| `recovery_codes` | `BYTEA` | AES-256-GCM, JSON hashed codes |
| `is_active` | `BOOLEAN` | `NOT NULL DEFAULT true` |
| `must_change_password` | `BOOLEAN` | `NOT NULL DEFAULT false` |
| `font_size` | `TEXT` | `NOT NULL DEFAULT 'normal' CHECK (font_size IN ('normal','large','xlarge'))` |
| `theme` | `TEXT` | `NOT NULL DEFAULT 'system' CHECK (theme IN ('light','dark','system'))` |
| `simple_mode` | `BOOLEAN` | `NOT NULL DEFAULT true` |
| `language` | `TEXT` | `NOT NULL DEFAULT 'id'` |
| `created_at`, `updated_at`, `deleted_at` | `TIMESTAMPTZ` | |

#### `memberships` (Tanpa `deleted_at` di unique: partial index)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `UUID` | PK |
| `user_id` | `UUID` | `NOT NULL REFERENCES users(id)` |
| `farm_id` | `UUID` | `NOT NULL REFERENCES farms(id)` |
| `role` | `TEXT` | `NOT NULL CHECK (role IN ('owner','manager','worker','viewer'))` |
| `is_default` | `BOOLEAN` | `NOT NULL DEFAULT false` |
| `created_at`, `updated_at`, `deleted_at` | `TIMESTAMPTZ` | `UNIQUE(user_id, farm_id) WHERE deleted_at IS NULL` |

#### `sessions` (Tanpa `deleted_at`; RLS via `app_current_user_id()`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `UUID` | PK |
| `user_id` | `UUID` | `NOT NULL REFERENCES users(id)` |
| `token_hash` | `BYTEA` | `NOT NULL UNIQUE` (SHA-256) |
| `ip_address` | `INET` | |
| `user_agent` | `TEXT` | |
| `farm_id` | `UUID` | `REFERENCES farms(id)` (farm terakhir aktif) |
| `remember` | `BOOLEAN` | `NOT NULL DEFAULT false` (14 hari idle vs 12 jam) |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT now()` |
| `expires_at` | `TIMESTAMPTZ` | `NOT NULL` (idle timeout) |
| `absolute_expires_at` | `TIMESTAMPTZ` | `NOT NULL` (`created_at + 90 days`) |
| `last_seen_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT now()` |

#### `login_attempts` (Tanpa `farm_id`; akses eksklusif lewat `SECURITY DEFINER`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `BIGSERIAL` | PK |
| `username` | `TEXT` | `NOT NULL` |
| `ip_address` | `INET` | `NOT NULL` |
| `attempted_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT now()` |
| `was_successful` | `BOOLEAN` | `NOT NULL DEFAULT false` |

> **Akses `login_attempts`:** Tabel mengaktifkan `FORCE ROW LEVEL SECURITY` dengan
> policy default-deny (`USING (false)`). Aplikasi hanya mencatat dan mengecek batas
> percobaan lewat fungsi `SECURITY DEFINER` (`auth_record_login_attempt`,
> `auth_check_login_rate_limit`, `auth_cleanup_login_attempts`) sehingga `lumbung_app`
> tidak dapat melakukan `SELECT` bebas terhadap daftar username/IP percobaan login.

#### `setup_tokens` (Bootstrap admin sekali pakai; akses via `SECURITY DEFINER`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `UUID` | PK |
| `token_hash` | `BYTEA` | `NOT NULL` (SHA-256) |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT now()` |
| `used_at` | `TIMESTAMPTZ` | `NULL` jika belum dipakai |
| `expires_at` | `TIMESTAMPTZ` | `NOT NULL` (`created_at + 60 minutes`) |

#### `audit_log` (Append-only; `REVOKE UPDATE, DELETE FROM lumbung_app`)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| `id` | `BIGSERIAL` | PK |
| `farm_id` | `UUID` | Nullable (event akun/sistem) |
| `user_id` | `UUID` | |
| `action` | `TEXT` | `NOT NULL` (mis. `'animal.create'`, `'user.login'`) |
| `entity_type` | `TEXT` | |
| `entity_id` | `UUID` | |
| `old_values` | `JSONB` | Whitelist field saja (tanpa secret/password/token) |
| `new_values` | `JSONB` | Whitelist field saja |
| `ip_address` | `INET` | |
| `user_agent` | `TEXT` | |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT now()` |

#### `attachments`, `settings`, `jobs`
- **`attachments`**: *(standar + `farm_id`)* + `entity_type TEXT NOT NULL`, `entity_id UUID NOT NULL`, `filename TEXT NOT NULL`, `stored_name TEXT NOT NULL`, `content_type TEXT NOT NULL`, `size_bytes BIGINT NOT NULL`.
- **`settings`**: *(standar + `farm_id`)* + `key TEXT NOT NULL`, `value JSONB NOT NULL`, `updated_by UUID REFERENCES users(id)`, `UNIQUE(farm_id, key)`.
- **`jobs`**: *(dikecualikan dari `farm_id NOT NULL`: `farm_id UUID REFERENCES farms(id)` **NULLABLE** untuk tugas lintas-farm)* + `type TEXT NOT NULL`, `schedule TEXT`, `payload JSONB`, `status TEXT NOT NULL DEFAULT 'active'`, `last_run_at TIMESTAMPTZ`, `next_run_at TIMESTAMPTZ`, `created_at`, `updated_at`, `deleted_at`.

#### `units` (Master satuan per farm; target FK kolom stok)
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| *(standar)* | | `id, farm_id, created_at, updated_at, created_by` (tanpa `deleted_at`; nonaktifkan lewat `is_active`) |
| `name` | `TEXT` | `NOT NULL` (mis. `"kilogram"`, `"liter"`, `"sak"`) |
| `symbol` | `TEXT` | `NOT NULL` (mis. `"kg"`, `"L"`, `"sak"`) |
| `dimension` | `TEXT` | `NOT NULL CHECK (dimension IN ('mass','volume','count','area','length','other'))` |
| `is_system` | `BOOLEAN` | `NOT NULL DEFAULT false` |
| `is_active` | `BOOLEAN` | `NOT NULL DEFAULT true` |
| `sort_order` | `INTEGER` | `NOT NULL DEFAULT 0` |
| *Constraint* | | `UNIQUE(farm_id, symbol)` (non-parsial untuk target FK) |

#### `transaction_categories`
| Kolom | Tipe | Constraint / Keterangan |
|-------|------|-------------------------|
| *(standar)* | | `id, farm_id, created_at, updated_at, created_by, deleted_at` |
| `name` | `TEXT` | `NOT NULL` |
| `type` | `TEXT` | `NOT NULL CHECK (type IN ('income','expense'))` |
| `is_system` | `BOOLEAN` | `NOT NULL DEFAULT false` |
| `sort_order` | `INTEGER` | `NOT NULL DEFAULT 0` |
| *Index* | | `UNIQUE(farm_id, name, type) WHERE deleted_at IS NULL` |

---

### 4.2 Grup Farm & Fasilitas

#### `facilities` (Kandang, kolam, lahan, bedeng, gudang)
- *(standar)* + `parent_id UUID REFERENCES facilities(id)`, `type TEXT NOT NULL CHECK (type IN ('barn','coop','pond','field','plot','greenhouse','warehouse','other'))`, `name TEXT NOT NULL`, `code TEXT`, `capacity INTEGER`, `area_value NUMERIC(12,2)`, `area_unit TEXT DEFAULT 'm2'`, `description TEXT`, `latitude NUMERIC(10,7)`, `longitude NUMERIC(10,7)`, `status TEXT NOT NULL DEFAULT 'active'`, `custom_fields JSONB NOT NULL DEFAULT '{}'`.

---

### 4.3 Grup Peternakan

- **`species`**: *(standar)* + `name TEXT NOT NULL`, `tracking_mode TEXT NOT NULL CHECK (tracking_mode IN ('individual','flock'))`, `gestation_days INTEGER`, `icon TEXT`, `default_fields JSONB NOT NULL DEFAULT '[]'`, `custom_fields JSONB NOT NULL DEFAULT '[]'`, `is_template BOOLEAN NOT NULL DEFAULT false` *(penanda salinan dari embed Go untuk Mode Coba-coba)*.
- **`breeds`**: *(standar)* + `species_id UUID NOT NULL REFERENCES species(id)`, `name TEXT NOT NULL`, `description TEXT`.
- **`animals`**: *(standar)* + `species_id UUID NOT NULL REFERENCES species(id)`, `breed_id UUID REFERENCES breeds(id)`, `facility_id UUID REFERENCES facilities(id)`, `tag_number TEXT`, `name TEXT`, `sex TEXT CHECK (sex IN ('male','female','unknown'))`, `birth_date DATE`, `acquisition_type TEXT CHECK (acquisition_type IN ('born','bought','gift','other'))`, `acquisition_date DATE`, `acquisition_cost BIGINT`, `sire_id UUID REFERENCES animals(id)`, `dam_id UUID REFERENCES animals(id)`, `status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','sick','quarantine','sold','dead','slaughtered','culled'))`, `qr_code TEXT`, `custom_fields JSONB NOT NULL DEFAULT '{}'`, `notes TEXT`.
  - Partial unique: `UNIQUE(farm_id, tag_number) WHERE deleted_at IS NULL AND tag_number IS NOT NULL`
  - Partial unique: `UNIQUE(farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL`
- **`flocks`**: *(standar)* + `species_id UUID NOT NULL REFERENCES species(id)`, `breed_id UUID REFERENCES breeds(id)`, `facility_id UUID REFERENCES facilities(id)`, `name TEXT NOT NULL`, `initial_count INTEGER NOT NULL CHECK (initial_count > 0)`, `current_count INTEGER NOT NULL CHECK (current_count >= 0)`, `entry_date DATE NOT NULL`, **`acquisition_cost BIGINT NOT NULL DEFAULT 0`**, **`unit_cost NUMERIC(14,4)`**, `status TEXT NOT NULL DEFAULT 'active'`, `custom_fields JSONB NOT NULL DEFAULT '{}'`, `notes TEXT`.
  - Kolom `current_count`, `initial_count`, `acquisition_cost`, dan `unit_cost` **tidak boleh di-UPDATE oleh `lumbung_app`**; `current_count` hanya diubah oleh trigger `SECURITY DEFINER` `update_flock_count()`.
- **`animal_events`**: *(standar)* + `animal_id UUID NOT NULL REFERENCES animals(id)`, `event_type TEXT NOT NULL CHECK (event_type IN ('weigh','vaccine','medication','move','note','photo','status_change'))`, `event_date TIMESTAMPTZ NOT NULL`, `data JSONB NOT NULL DEFAULT '{}'`, `notes TEXT`.
- **`flock_events`**: *(standar)* + `flock_id UUID NOT NULL REFERENCES flocks(id)`, `event_type TEXT NOT NULL CHECK (event_type IN ('mortality','cull','harvest','sell','transfer_out','transfer_in','adjustment','count','weigh_sample','vaccine','medication','move'))`, `event_date TIMESTAMPTZ NOT NULL`, `quantity INTEGER`, `data JSONB NOT NULL DEFAULT '{}'`, `notes TEXT`.
- **`health_records`**: *(standar)* + `animal_id UUID REFERENCES animals(id)`, `flock_id UUID REFERENCES flocks(id)`, `record_type TEXT NOT NULL`, `record_date TIMESTAMPTZ NOT NULL`, `diagnosis TEXT`, `treatment TEXT`, `medication_name TEXT`, `dosage TEXT`, `withdrawal_days INTEGER`, `withdrawal_until DATE`, `vet_name TEXT`, `cost BIGINT`, `notes TEXT`, `CHECK (animal_id IS NOT NULL OR flock_id IS NOT NULL)`.
- **`breeding_records`**: *(standar)* + `animal_id UUID NOT NULL REFERENCES animals(id)`, `sire_id UUID REFERENCES animals(id)`, `method TEXT CHECK (method IN ('natural','ai'))`, `breed_date DATE NOT NULL`, `expected_birth DATE`, `actual_birth DATE`, `offspring_count INTEGER`, `status TEXT NOT NULL DEFAULT 'bred' CHECK (status IN ('bred','confirmed','failed','born'))`, `notes TEXT`.
- **`feeding_logs`**: *(standar)* + `animal_id UUID REFERENCES animals(id)`, `flock_id UUID REFERENCES flocks(id)`, `facility_id UUID REFERENCES facilities(id)`, `feed_date DATE NOT NULL`, `item_id UUID REFERENCES items(id)`, `quantity NUMERIC(12,3) NOT NULL`, `unit TEXT NOT NULL`, `cost BIGINT`, `notes TEXT`.
- **`production_logs`**: *(standar)* + `animal_id UUID REFERENCES animals(id)`, `flock_id UUID REFERENCES flocks(id)`, `product_type TEXT NOT NULL`, `production_date DATE NOT NULL`, `quantity NUMERIC(12,3) NOT NULL`, `unit TEXT NOT NULL`, `quality_grade TEXT`, `notes TEXT`.
- **`vaccine_schedules`**: *(standar)* + `species_id UUID NOT NULL REFERENCES species(id)`, `vaccine_name TEXT NOT NULL`, `age_days INTEGER`, `interval_days INTEGER`, `is_mandatory BOOLEAN NOT NULL DEFAULT true`, `notes TEXT`.

---

### 4.4 Grup Pertanian

- **`crop_types`**: *(standar)* + `name TEXT NOT NULL`, `icon TEXT`, `growth_days INTEGER`, `default_fields JSONB NOT NULL DEFAULT '[]'`, `custom_fields JSONB NOT NULL DEFAULT '[]'`, `is_template BOOLEAN NOT NULL DEFAULT false` *(penanda salinan dari embed Go untuk Mode Coba-coba)*.
- **`varieties`**: *(standar)* + `crop_type_id UUID NOT NULL REFERENCES crop_types(id)`, `name TEXT NOT NULL`, `description TEXT`.
- **`crop_cycles`**: *(standar)* + `facility_id UUID NOT NULL REFERENCES facilities(id)`, `crop_type_id UUID NOT NULL REFERENCES crop_types(id)`, `variety_id UUID REFERENCES varieties(id)`, `name TEXT`, `plant_date DATE NOT NULL`, `expected_harvest DATE`, `actual_harvest DATE`, `area_value NUMERIC(12,2)`, `area_unit TEXT DEFAULT 'ha'`, `seed_quantity NUMERIC(12,3)`, `seed_unit TEXT`, `seed_cost BIGINT NOT NULL DEFAULT 0`, `status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('planning','active','harvested','failed','cancelled'))`, `custom_fields JSONB NOT NULL DEFAULT '{}'`, `notes TEXT`. *(HST dihitung di query/view, bukan generated column).*
- **`crop_activities`**: *(standar)* + `crop_cycle_id UUID NOT NULL REFERENCES crop_cycles(id)`, `activity_type TEXT NOT NULL`, `activity_date DATE NOT NULL`, `item_id UUID REFERENCES items(id)`, `quantity_used NUMERIC(12,3)`, `unit TEXT`, `cost BIGINT`, `worker_id UUID REFERENCES users(id)`, `notes TEXT`.
- **`harvests`**: *(standar)* + `crop_cycle_id UUID NOT NULL REFERENCES crop_cycles(id)`, `harvest_date DATE NOT NULL`, `quantity NUMERIC(12,3) NOT NULL`, `unit TEXT NOT NULL`, `quality_grade TEXT`, `yield_per_area NUMERIC(12,3)`, `notes TEXT`.
- **`pest_records`**: *(standar)* + `crop_cycle_id UUID REFERENCES crop_cycles(id)`, `facility_id UUID REFERENCES facilities(id)`, `pest_name TEXT NOT NULL`, `severity TEXT CHECK (severity IN ('low','medium','high','critical'))`, `found_date DATE NOT NULL`, `action_taken TEXT`, `item_id UUID REFERENCES items(id)`, `quantity_used NUMERIC(12,3)`, `unit TEXT`, `resolved_date DATE`, `notes TEXT`.
- **`weather_logs`**: *(tanpa `deleted_at`)* + `log_date DATE NOT NULL`, `temperature_c NUMERIC(4,1)`, `humidity_pct NUMERIC(4,1)`, `rainfall_mm NUMERIC(6,1)`, `condition TEXT`, `notes TEXT`, `UNIQUE(farm_id, log_date)`.

---

### 4.5 Grup Inventori

- **`item_categories`**: *(standar)* + `name TEXT NOT NULL`, `icon TEXT`, `sort_order INTEGER NOT NULL DEFAULT 0`.
- **`items`**: *(standar)* + `category_id UUID REFERENCES item_categories(id)`, `name TEXT NOT NULL`, `sku TEXT`, `base_unit TEXT NOT NULL` *(immutable setelah ada `stock_movements`)*, `min_stock NUMERIC(12,3)`, `warehouse_id UUID REFERENCES facilities(id)`, `qr_code TEXT`, `description TEXT`, `is_perishable BOOLEAN NOT NULL DEFAULT false`.
  - Composite FK: `FOREIGN KEY (farm_id, base_unit) REFERENCES units(farm_id, symbol)`
  - Partial unique: `UNIQUE(farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL`
- **`unit_conversions`**: *(standar tanpa `deleted_at`)* + `item_id UUID NOT NULL REFERENCES items(id)`, `from_unit TEXT NOT NULL`, `to_unit TEXT NOT NULL`, `factor NUMERIC(15,6) NOT NULL CHECK (factor > 0)`.
  - Composite FK: `FOREIGN KEY (farm_id, from_unit) REFERENCES units(farm_id, symbol)` & `FOREIGN KEY (farm_id, to_unit) REFERENCES units(farm_id, symbol)`
  - `UNIQUE(item_id, from_unit, to_unit)`
- **`lots`**: *(standar)* + `item_id UUID NOT NULL REFERENCES items(id)`, **`warehouse_id UUID NOT NULL REFERENCES facilities(id)`** *(satu lot = satu gudang)*, `transferred_from_lot_id UUID REFERENCES lots(id)` *(jejak transfer antar gudang)*, `lot_number TEXT`, `expiry_date DATE` *(nullable untuk barang non-kedaluwarsa)*, `initial_qty NUMERIC(12,3) NOT NULL CHECK (initial_qty >= 0)`, `remaining_qty NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (remaining_qty >= 0)`, `total_cost BIGINT NOT NULL DEFAULT 0`, `unit_price NUMERIC(14,4) NOT NULL DEFAULT 0`, `supplier_id UUID REFERENCES suppliers(id)`, `status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','depleted','expired','damaged'))`.
  - Setiap stok masuk (`purchase`, `opening_balance`, `production`, dan `transfer_in` di gudang tujuan) **selalu membuat baris `lots` baru** (tidak ada lot umum bersama).
  - Kolom `remaining_qty` **tidak boleh di-UPDATE oleh role `lumbung_app`** (hanya oleh trigger `SECURITY DEFINER`).
- **`stock_movements`** *(Ledger append-only; tanpa `updated_at`, tanpa `deleted_at`; `REVOKE UPDATE, DELETE FROM lumbung_app`)*:
  - `id UUID PK`, `farm_id UUID NOT NULL REFERENCES farms(id)`, `item_id UUID NOT NULL REFERENCES items(id)`, **`lot_id UUID NOT NULL REFERENCES lots(id)`**, `movement_type TEXT NOT NULL CHECK (movement_type IN ('opening_balance','purchase','use','sell','production','transfer_in','transfer_out','adjustment','damaged','lost','stocktake'))`, `quantity NUMERIC(12,3) NOT NULL` *(selalu dalam `base_unit`)*, `unit TEXT NOT NULL`, `display_quantity NUMERIC(12,3)`, `display_unit TEXT`, `reference_type TEXT`, `reference_id UUID`, `warehouse_id UUID REFERENCES facilities(id)`, `reason TEXT NOT NULL`, `cost BIGINT NOT NULL DEFAULT 0` *(snapshot biaya HPP)*, `created_by UUID NOT NULL REFERENCES users(id)`, `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
  - Sign constraint:
    `CHECK ((movement_type IN ('opening_balance','purchase','production','transfer_in') AND quantity > 0) OR (movement_type IN ('use','sell','transfer_out','damaged','lost') AND quantity < 0) OR movement_type IN ('adjustment','stocktake'))`
  - Composite FK: `FOREIGN KEY (farm_id, unit) REFERENCES units(farm_id, symbol)` & `FOREIGN KEY (farm_id, display_unit) REFERENCES units(farm_id, symbol)`
- **`suppliers`**: *(standar)* + `name TEXT NOT NULL`, `contact_person TEXT`, `phone_encrypted BYTEA`, `address TEXT`, `notes TEXT`.
- **`stocktakes`**: *(standar)* + `warehouse_id UUID REFERENCES facilities(id)`, `stocktake_date DATE NOT NULL`, `status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','in_progress','completed','cancelled'))`, `notes TEXT`, `completed_by UUID REFERENCES users(id)`, `completed_at TIMESTAMPTZ`.
- **`stocktake_items`**: *(tanpa `deleted_at`)* + `stocktake_id UUID NOT NULL REFERENCES stocktakes(id)`, `item_id UUID NOT NULL REFERENCES items(id)`, `lot_id UUID REFERENCES lots(id)`, `system_qty NUMERIC(12,3) NOT NULL`, `actual_qty NUMERIC(12,3)`, `difference NUMERIC(12,3) GENERATED ALWAYS AS (actual_qty - system_qty) STORED`, `adjustment_id UUID REFERENCES stock_movements(id)`, `notes TEXT`.

---

### 4.6 Grup Keuangan

- **`transactions`** *(Arus kas nyata)*: *(standar)* + `type TEXT NOT NULL CHECK (type IN ('income','expense'))`, **`cost_kind TEXT NOT NULL DEFAULT 'general' CHECK (cost_kind IN ('revenue','stock_purchase','direct_cogs','labor','overhead','capex','other'))`**, `category_id UUID REFERENCES transaction_categories(id)`, `amount BIGINT NOT NULL CHECK (amount > 0)`, `transaction_date DATE NOT NULL`, `description TEXT`, `reference_type TEXT`, `reference_id UUID`, `facility_id UUID REFERENCES facilities(id)`, `flock_id UUID REFERENCES flocks(id)`, `crop_cycle_id UUID REFERENCES crop_cycles(id)`, `payment_method TEXT`, `notes TEXT`.
- **`customers`**: *(standar)* + `name TEXT NOT NULL`, `phone_encrypted BYTEA`, `address TEXT`, `notes TEXT`.
- **`sales`**: *(standar)* + `invoice_number TEXT`, `customer_id UUID REFERENCES customers(id)`, `sale_date DATE NOT NULL`, `total_amount BIGINT NOT NULL`, `paid_amount BIGINT NOT NULL DEFAULT 0`, `status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid','cancelled'))`, `due_date DATE`, `notes TEXT`.
  - Partial unique: `UNIQUE(farm_id, invoice_number) WHERE deleted_at IS NULL AND invoice_number IS NOT NULL`
- **`sale_items`**: *(tanpa `deleted_at`)* + `sale_id UUID NOT NULL REFERENCES sales(id)`, `item_type TEXT NOT NULL`, `item_id UUID`, `description TEXT NOT NULL`, `quantity NUMERIC(12,3) NOT NULL`, `unit TEXT NOT NULL`, `unit_price BIGINT NOT NULL`, `total_price BIGINT NOT NULL`.
- **`payables`**: *(standar)* + `supplier_id UUID NOT NULL REFERENCES suppliers(id)`, `amount BIGINT NOT NULL CHECK (amount > 0)`, `paid_amount BIGINT NOT NULL DEFAULT 0`, `due_date DATE`, `reference_type TEXT`, `reference_id UUID`, `status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid'))`, `notes TEXT`.
- **`receivables`**: *(standar)* + `customer_id UUID REFERENCES customers(id)`, `sale_id UUID REFERENCES sales(id)`, `amount BIGINT NOT NULL CHECK (amount > 0)`, `paid_amount BIGINT NOT NULL DEFAULT 0`, `due_date DATE`, `status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid'))`, `notes TEXT`.

---

### 4.7 Grup Tugas & Notifikasi

- **`tasks`**: *(standar)* + `title TEXT NOT NULL`, `description TEXT`, `assigned_to UUID REFERENCES users(id)`, `facility_id UUID REFERENCES facilities(id)`, `due_date DATE`, `due_time TIME`, `is_recurring BOOLEAN NOT NULL DEFAULT false`, `recurrence_rule TEXT`, `priority TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent'))`, `status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','in_progress','done','cancelled'))`, `completed_at TIMESTAMPTZ`, `completed_by UUID REFERENCES users(id)`, `checklist JSONB DEFAULT '[]'`, `source_type TEXT`, `source_id UUID`.
- **`notifications`**: *(tanpa `deleted_at`; dibersihkan > 90 hari)* + `user_id UUID NOT NULL REFERENCES users(id)`, `type TEXT NOT NULL`, `title TEXT NOT NULL`, `message TEXT NOT NULL`, `reference_type TEXT`, `reference_id UUID`, `is_read BOOLEAN NOT NULL DEFAULT false`, `read_at TIMESTAMPTZ`.

---

## 5. Strategi Role, RLS, Trigger, & Index

### 5.1 Role Database (4 Role)

| Role | `BYPASSRLS` | Hak Utama | Penggunaan |
|---|---|---|---|
| `lumbung_migrator` | Ya | Pemilik skema (DDL) | Migrasi `goose` & seed awal (bukan runtime aplikasi) |
| `lumbung_backup` | Ya | `SELECT` semua tabel | Khusus container backup `pg_dump` |
| `lumbung_app` | Tidak | CRUD sesuai RLS & izin kolom | Runtime aplikasi web & scheduler in-process |
| `lumbung_readonly` | Tidak | `SELECT` sesuai RLS | Laporan dalam konteks `farm_id` tertentu |

### 5.2 Fungsi Konteks RLS & Kebijakan Khusus Auth/Audit

```sql
CREATE FUNCTION app_current_user_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$
        SELECT NULLIF(current_setting('app.current_user_id', true), '')::uuid;
    $$;

CREATE FUNCTION app_current_farm_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$
        SELECT NULLIF(current_setting('app.current_farm_id', true), '')::uuid;
    $$;
```

Semua tabel data ber-`farm_id` memakai:
```sql
ALTER TABLE <tbl> ENABLE ROW LEVEL SECURITY;
ALTER TABLE <tbl> FORCE ROW LEVEL SECURITY;

CREATE POLICY <tbl>_farm_isolation ON <tbl>
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));
```

**Kebijakan khusus `users` (visibilitas rekan satu farm + proteksi kolom sensitif):**
```sql
REVOKE SELECT ON users FROM lumbung_app;
GRANT SELECT (id, username, display_name, email, is_active,
    must_change_password, font_size, theme, simple_mode, language,
    created_at, updated_at, deleted_at) ON users TO lumbung_app;
-- password_hash, totp_secret_enc, recovery_codes, phone_encrypted
-- HANYA dibaca lewat fungsi SECURITY DEFINER (mis. auth_get_credentials_for_login).

CREATE POLICY users_self_write ON users
    FOR UPDATE
    USING (id = (SELECT app_current_user_id()))
    WITH CHECK (id = (SELECT app_current_user_id()));

CREATE POLICY users_team_read ON users
    FOR SELECT
    USING (
        id = (SELECT app_current_user_id())
        OR id IN (
            SELECT user_id FROM memberships
            WHERE farm_id = (SELECT app_current_farm_id())
              AND deleted_at IS NULL
        )
    );
```

**Kebijakan khusus `memberships` (farm switcher sebelum farm dipilih):**
```sql
CREATE POLICY memberships_self_read ON memberships
    FOR SELECT
    USING (user_id = (SELECT app_current_user_id()));
```

**Kebijakan khusus `audit_log` (append-only + event sistem tanpa `farm_id`):**
```sql
REVOKE UPDATE, DELETE ON audit_log FROM lumbung_app;

CREATE POLICY audit_log_read ON audit_log
    FOR SELECT
    USING (
        farm_id = (SELECT app_current_farm_id())
        OR (farm_id IS NULL AND user_id = (SELECT app_current_user_id()))
    );

CREATE POLICY audit_log_insert ON audit_log
    FOR INSERT
    WITH CHECK (
        farm_id = (SELECT app_current_farm_id())
        OR farm_id IS NULL
    );
-- UPDATE dan DELETE tetap diblokir lewat REVOKE yang sudah ada (tidak perlu kebijakan).
```

**Kebijakan khusus `jobs` (`farm_id` nullable):**
```sql
DROP POLICY IF EXISTS jobs_read ON jobs;
CREATE POLICY jobs_isolation ON jobs
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL)
    WITH CHECK (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL);
-- Tugas lintas-farm (farm_id IS NULL) dibaca scheduler lewat fungsi SECURITY DEFINER
-- jobs_get_due_system_wide(); tugas per-farm lewat query biasa setelah set_config.
-- Integration test wajib: INSERT ke audit_log dan jobs sebagai role lumbung_app
-- dalam konteks farm_id ter-set DAN farm_id NULL (tugas sistem).
```

### 5.3 Trigger Inventori, Peternakan, & Master (`SECURITY DEFINER`)

```sql
CREATE FUNCTION update_lot_remaining() RETURNS TRIGGER
    LANGUAGE plpgsql
    SECURITY DEFINER
    SET search_path = pg_catalog, public
AS $$
DECLARE
    new_remaining NUMERIC(12,3);
BEGIN
    UPDATE lots
    SET remaining_qty = remaining_qty + NEW.quantity,
        updated_at = now()
    WHERE id = NEW.lot_id AND farm_id = NEW.farm_id
    RETURNING remaining_qty INTO new_remaining;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Lot tidak ditemukan pada farm ini';
    END IF;

    IF new_remaining = 0 THEN
        UPDATE lots SET status = 'depleted', updated_at = now()
        WHERE id = NEW.lot_id AND status != 'depleted';
    ELSIF new_remaining > 0 THEN
        UPDATE lots SET status = 'active', updated_at = now()
        WHERE id = NEW.lot_id AND status = 'depleted';
    END IF;

    RETURN NEW;
END;
$$;

-- Proteksi flocks.current_count
REVOKE UPDATE ON flocks FROM lumbung_app;
GRANT UPDATE (name, facility_id, status, custom_fields, notes, updated_at) ON flocks TO lumbung_app;

CREATE FUNCTION update_flock_count() RETURNS TRIGGER
    LANGUAGE plpgsql
    SECURITY DEFINER
    SET search_path = pg_catalog, public
AS $$
DECLARE
    delta INTEGER := 0;
    old_count INTEGER;
BEGIN
    IF NEW.event_type IN ('mortality','cull','harvest','sell','transfer_out') THEN
        delta := -ABS(COALESCE(NEW.quantity, 0));
    ELSIF NEW.event_type = 'transfer_in' THEN
        delta := ABS(COALESCE(NEW.quantity, 0));
    ELSIF NEW.event_type = 'adjustment' THEN
        delta := COALESCE(NEW.quantity, 0);
    ELSIF NEW.event_type = 'count' THEN
        SELECT current_count INTO old_count
        FROM flocks WHERE id = NEW.flock_id AND farm_id = NEW.farm_id;

        UPDATE flocks
        SET current_count = COALESCE(NEW.quantity, current_count),
            updated_at = now()
        WHERE id = NEW.flock_id AND farm_id = NEW.farm_id;

        UPDATE flock_events
        SET data = jsonb_set(
            jsonb_set(data, '{previous_count}', to_jsonb(old_count)),
            '{diff}', to_jsonb(COALESCE(NEW.quantity, old_count) - old_count)
        )
        WHERE id = NEW.id;
        RETURN NEW;
    ELSIF NEW.event_type IN ('weigh_sample','vaccine','medication','move') THEN
        RETURN NEW;
    ELSE
        RAISE EXCEPTION 'Tipe event kelompok tidak dikenal: %', NEW.event_type;
    END IF;

    UPDATE flocks
    SET current_count = current_count + delta,
        updated_at = now()
    WHERE id = NEW.flock_id AND farm_id = NEW.farm_id;
    RETURN NEW;
END;
$$;

-- Immutability items.base_unit setelah ada pergerakan stok
CREATE FUNCTION prevent_base_unit_change() RETURNS TRIGGER
    LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.base_unit IS DISTINCT FROM OLD.base_unit
       AND EXISTS (SELECT 1 FROM stock_movements WHERE item_id = OLD.id) THEN
        RAISE EXCEPTION 'Satuan dasar barang tidak dapat diubah karena sudah memiliki riwayat pergerakan stok';
    END IF;
    RETURN NEW;
END;
$$;
```

### 5.4 Index Utama

- Semua tabel data: index parsial `(farm_id)` dengan `WHERE deleted_at IS NULL` untuk tabel besar.
- `animals`: `(farm_id, species_id) WHERE deleted_at IS NULL`, `(farm_id, status) WHERE deleted_at IS NULL`, `GIN (custom_fields) WHERE deleted_at IS NULL`.
- `animal_events`: `(animal_id, event_date DESC) WHERE deleted_at IS NULL`.
- `flock_events`: `(flock_id, event_date DESC) WHERE deleted_at IS NULL`.
- `stock_movements`: `(item_id, created_at DESC)`, `(farm_id, created_at DESC)`, `(lot_id)`.
- `lots`: `(item_id, warehouse_id, expiry_date ASC NULLS LAST, created_at ASC) WHERE status = 'active' AND deleted_at IS NULL`.
- `jobs`: `(next_run_at) WHERE status = 'active' AND deleted_at IS NULL`.
- `transactions`: `(farm_id, transaction_date DESC) WHERE deleted_at IS NULL`.
- `tasks`: `(farm_id, due_date) WHERE status IN ('pending','in_progress') AND deleted_at IS NULL`.
- `notifications`: `(user_id, is_read, created_at DESC)`.
- `login_attempts`: `(username, ip_address, attempted_at DESC)`.
- `sessions`: `(token_hash)`, `(user_id)`, `(expires_at)`.
- `audit_log`: `(farm_id, created_at DESC)`.
