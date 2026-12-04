-- +goose Up
-- ==============================================================================
-- Lumbung — Migrasi 00003: Tabel Domain (Fasilitas, Peternakan, Pertanian,
-- Inventori, Keuangan, Tugas & Notifikasi) + Trigger & Index (ERD v0.5)
-- ==============================================================================

-- 1. Fasilitas
CREATE TABLE facilities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    parent_id UUID REFERENCES facilities(id),
    type TEXT NOT NULL CHECK (type IN ('barn','coop','pond','field','plot','greenhouse','warehouse','other')),
    name TEXT NOT NULL,
    code TEXT,
    capacity INTEGER,
    area_value NUMERIC(12,2),
    area_unit TEXT DEFAULT 'm2',
    description TEXT,
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    status TEXT NOT NULL DEFAULT 'active',
    custom_fields JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

-- 2. Inventori: Kategori, Supplier, Barang, Konversi, Lot, Pergerakan Stok, Opname
CREATE TABLE item_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    icon TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE suppliers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    contact_person TEXT,
    phone_encrypted BYTEA,
    address TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    category_id UUID REFERENCES item_categories(id),
    name TEXT NOT NULL,
    sku TEXT,
    base_unit TEXT NOT NULL,
    min_stock NUMERIC(12,3),
    warehouse_id UUID REFERENCES facilities(id),
    qr_code TEXT,
    description TEXT,
    is_perishable BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ,
    FOREIGN KEY (farm_id, base_unit) REFERENCES units(farm_id, symbol)
);

CREATE UNIQUE INDEX uq_items_qr ON items (farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL;

CREATE TABLE unit_conversions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    item_id UUID NOT NULL REFERENCES items(id),
    from_unit TEXT NOT NULL,
    to_unit TEXT NOT NULL,
    factor NUMERIC(15,6) NOT NULL CHECK (factor > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    UNIQUE (item_id, from_unit, to_unit),
    FOREIGN KEY (farm_id, from_unit) REFERENCES units(farm_id, symbol),
    FOREIGN KEY (farm_id, to_unit) REFERENCES units(farm_id, symbol)
);

CREATE TABLE lots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    item_id UUID NOT NULL REFERENCES items(id),
    warehouse_id UUID NOT NULL REFERENCES facilities(id),
    transferred_from_lot_id UUID REFERENCES lots(id),
    lot_number TEXT,
    expiry_date DATE,
    initial_qty NUMERIC(12,3) NOT NULL CHECK (initial_qty >= 0),
    remaining_qty NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (remaining_qty >= 0),
    total_cost BIGINT NOT NULL DEFAULT 0,
    unit_price NUMERIC(14,4) NOT NULL DEFAULT 0,
    supplier_id UUID REFERENCES suppliers(id),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','depleted','expired','damaged')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_lots_fefo ON lots (item_id, warehouse_id, expiry_date ASC NULLS LAST, created_at ASC)
    WHERE status = 'active' AND deleted_at IS NULL;

REVOKE UPDATE ON lots FROM lumbung_app;
GRANT UPDATE (status, updated_at) ON lots TO lumbung_app;

CREATE TABLE stock_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    item_id UUID NOT NULL REFERENCES items(id),
    lot_id UUID NOT NULL REFERENCES lots(id),
    movement_type TEXT NOT NULL CHECK (movement_type IN ('opening_balance','purchase','use','sell','production','transfer_in','transfer_out','adjustment','damaged','lost','stocktake')),
    quantity NUMERIC(12,3) NOT NULL,
    unit TEXT NOT NULL,
    display_quantity NUMERIC(12,3),
    display_unit TEXT,
    reference_type TEXT,
    reference_id UUID,
    warehouse_id UUID REFERENCES facilities(id),
    reason TEXT NOT NULL,
    cost BIGINT NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (movement_type IN ('opening_balance','purchase','production','transfer_in') AND quantity > 0)
        OR (movement_type IN ('use','sell','transfer_out','damaged','lost') AND quantity < 0)
        OR movement_type IN ('adjustment','stocktake')
    ),
    FOREIGN KEY (farm_id, unit) REFERENCES units(farm_id, symbol),
    FOREIGN KEY (farm_id, display_unit) REFERENCES units(farm_id, symbol)
);

CREATE INDEX idx_stock_movements_item ON stock_movements (item_id, created_at DESC);
CREATE INDEX idx_stock_movements_farm ON stock_movements (farm_id, created_at DESC);
CREATE INDEX idx_stock_movements_lot ON stock_movements (lot_id);

REVOKE UPDATE, DELETE ON stock_movements FROM lumbung_app;

CREATE TABLE stocktakes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    warehouse_id UUID REFERENCES facilities(id),
    stocktake_date DATE NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','in_progress','completed','cancelled')),
    notes TEXT,
    completed_by UUID REFERENCES users(id),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE stocktake_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    stocktake_id UUID NOT NULL REFERENCES stocktakes(id),
    item_id UUID NOT NULL REFERENCES items(id),
    lot_id UUID REFERENCES lots(id),
    system_qty NUMERIC(12,3) NOT NULL,
    actual_qty NUMERIC(12,3),
    difference NUMERIC(12,3) GENERATED ALWAYS AS (actual_qty - system_qty) STORED,
    adjustment_id UUID REFERENCES stock_movements(id),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id)
);

-- 3. Peternakan
CREATE TABLE species (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    tracking_mode TEXT NOT NULL CHECK (tracking_mode IN ('individual','flock')),
    gestation_days INTEGER,
    icon TEXT,
    default_fields JSONB NOT NULL DEFAULT '[]',
    custom_fields JSONB NOT NULL DEFAULT '[]',
    is_template BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE breeds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    species_id UUID NOT NULL REFERENCES species(id),
    name TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE animals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    species_id UUID NOT NULL REFERENCES species(id),
    breed_id UUID REFERENCES breeds(id),
    facility_id UUID REFERENCES facilities(id),
    tag_number TEXT,
    name TEXT,
    sex TEXT CHECK (sex IN ('male','female','unknown')),
    birth_date DATE,
    acquisition_type TEXT CHECK (acquisition_type IN ('born','bought','gift','other')),
    acquisition_date DATE,
    acquisition_cost BIGINT,
    sire_id UUID REFERENCES animals(id),
    dam_id UUID REFERENCES animals(id),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','sick','quarantine','sold','dead','slaughtered','culled')),
    qr_code TEXT,
    custom_fields JSONB NOT NULL DEFAULT '{}',
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_animals_tag ON animals (farm_id, tag_number) WHERE deleted_at IS NULL AND tag_number IS NOT NULL;
CREATE UNIQUE INDEX uq_animals_qr ON animals (farm_id, qr_code) WHERE deleted_at IS NULL AND qr_code IS NOT NULL;
CREATE INDEX idx_animals_species ON animals (farm_id, species_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_animals_status ON animals (farm_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_animals_custom ON animals USING GIN (custom_fields) WHERE deleted_at IS NULL;

CREATE TABLE flocks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    species_id UUID NOT NULL REFERENCES species(id),
    breed_id UUID REFERENCES breeds(id),
    facility_id UUID REFERENCES facilities(id),
    name TEXT NOT NULL,
    initial_count INTEGER NOT NULL CHECK (initial_count > 0),
    current_count INTEGER NOT NULL CHECK (current_count >= 0),
    entry_date DATE NOT NULL,
    acquisition_cost BIGINT NOT NULL DEFAULT 0,
    unit_cost NUMERIC(14,4),
    status TEXT NOT NULL DEFAULT 'active',
    custom_fields JSONB NOT NULL DEFAULT '{}',
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

REVOKE UPDATE ON flocks FROM lumbung_app;
GRANT UPDATE (name, facility_id, status, custom_fields, notes, updated_at) ON flocks TO lumbung_app;

CREATE TABLE animal_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    animal_id UUID NOT NULL REFERENCES animals(id),
    event_type TEXT NOT NULL CHECK (event_type IN ('weigh','vaccine','medication','move','note','photo','status_change')),
    event_date TIMESTAMPTZ NOT NULL,
    data JSONB NOT NULL DEFAULT '{}',
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_animal_events_date ON animal_events (animal_id, event_date DESC) WHERE deleted_at IS NULL;

CREATE TABLE flock_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    flock_id UUID NOT NULL REFERENCES flocks(id),
    event_type TEXT NOT NULL CHECK (event_type IN ('mortality','cull','harvest','sell','transfer_out','transfer_in','adjustment','count','weigh_sample','vaccine','medication','move')),
    event_date TIMESTAMPTZ NOT NULL,
    quantity INTEGER,
    data JSONB NOT NULL DEFAULT '{}',
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_flock_events_date ON flock_events (flock_id, event_date DESC) WHERE deleted_at IS NULL;

CREATE TABLE health_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    animal_id UUID REFERENCES animals(id),
    flock_id UUID REFERENCES flocks(id),
    record_type TEXT NOT NULL,
    record_date TIMESTAMPTZ NOT NULL,
    diagnosis TEXT,
    treatment TEXT,
    medication_name TEXT,
    dosage TEXT,
    withdrawal_days INTEGER,
    withdrawal_until DATE,
    vet_name TEXT,
    cost BIGINT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ,
    CHECK (animal_id IS NOT NULL OR flock_id IS NOT NULL)
);

CREATE TABLE breeding_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    animal_id UUID NOT NULL REFERENCES animals(id),
    sire_id UUID REFERENCES animals(id),
    method TEXT CHECK (method IN ('natural','ai')),
    breed_date DATE NOT NULL,
    expected_birth DATE,
    actual_birth DATE,
    offspring_count INTEGER,
    status TEXT NOT NULL DEFAULT 'bred' CHECK (status IN ('bred','confirmed','failed','born')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE feeding_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    animal_id UUID REFERENCES animals(id),
    flock_id UUID REFERENCES flocks(id),
    facility_id UUID REFERENCES facilities(id),
    feed_date DATE NOT NULL,
    item_id UUID REFERENCES items(id),
    quantity NUMERIC(12,3) NOT NULL,
    unit TEXT NOT NULL,
    cost BIGINT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE production_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    animal_id UUID REFERENCES animals(id),
    flock_id UUID REFERENCES flocks(id),
    product_type TEXT NOT NULL,
    production_date DATE NOT NULL,
    quantity NUMERIC(12,3) NOT NULL,
    unit TEXT NOT NULL,
    quality_grade TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE vaccine_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    species_id UUID NOT NULL REFERENCES species(id),
    vaccine_name TEXT NOT NULL,
    age_days INTEGER,
    interval_days INTEGER,
    is_mandatory BOOLEAN NOT NULL DEFAULT true,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

-- 4. Pertanian
CREATE TABLE crop_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    icon TEXT,
    growth_days INTEGER,
    default_fields JSONB NOT NULL DEFAULT '[]',
    custom_fields JSONB NOT NULL DEFAULT '[]',
    is_template BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE varieties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    crop_type_id UUID NOT NULL REFERENCES crop_types(id),
    name TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE crop_cycles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    facility_id UUID NOT NULL REFERENCES facilities(id),
    crop_type_id UUID NOT NULL REFERENCES crop_types(id),
    variety_id UUID REFERENCES varieties(id),
    name TEXT,
    plant_date DATE NOT NULL,
    expected_harvest DATE,
    actual_harvest DATE,
    area_value NUMERIC(12,2),
    area_unit TEXT DEFAULT 'ha',
    seed_quantity NUMERIC(12,3),
    seed_unit TEXT,
    seed_cost BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('planning','active','harvested','failed','cancelled')),
    custom_fields JSONB NOT NULL DEFAULT '{}',
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE crop_activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    crop_cycle_id UUID NOT NULL REFERENCES crop_cycles(id),
    activity_type TEXT NOT NULL,
    activity_date DATE NOT NULL,
    item_id UUID REFERENCES items(id),
    quantity_used NUMERIC(12,3),
    unit TEXT,
    cost BIGINT,
    worker_id UUID REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE harvests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    crop_cycle_id UUID NOT NULL REFERENCES crop_cycles(id),
    harvest_date DATE NOT NULL,
    quantity NUMERIC(12,3) NOT NULL,
    unit TEXT NOT NULL,
    quality_grade TEXT,
    yield_per_area NUMERIC(12,3),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE pest_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    crop_cycle_id UUID REFERENCES crop_cycles(id),
    facility_id UUID REFERENCES facilities(id),
    pest_name TEXT NOT NULL,
    severity TEXT CHECK (severity IN ('low','medium','high','critical')),
    found_date DATE NOT NULL,
    action_taken TEXT,
    item_id UUID REFERENCES items(id),
    quantity_used NUMERIC(12,3),
    unit TEXT,
    resolved_date DATE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE weather_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    log_date DATE NOT NULL,
    temperature_c NUMERIC(4,1),
    humidity_pct NUMERIC(4,1),
    rainfall_mm NUMERIC(6,1),
    condition TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    UNIQUE (farm_id, log_date)
);

-- 5. Keuangan
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    type TEXT NOT NULL CHECK (type IN ('income','expense')),
    cost_kind TEXT NOT NULL DEFAULT 'general' CHECK (cost_kind IN ('revenue','stock_purchase','direct_cogs','labor','overhead','capex','other','general')),
    category_id UUID REFERENCES transaction_categories(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    transaction_date DATE NOT NULL,
    description TEXT,
    reference_type TEXT,
    reference_id UUID,
    facility_id UUID REFERENCES facilities(id),
    flock_id UUID REFERENCES flocks(id),
    crop_cycle_id UUID REFERENCES crop_cycles(id),
    payment_method TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_transactions_farm_date ON transactions (farm_id, transaction_date DESC) WHERE deleted_at IS NULL;

CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    phone_encrypted BYTEA,
    address TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE sales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    invoice_number TEXT,
    customer_id UUID REFERENCES customers(id),
    sale_date DATE NOT NULL,
    total_amount BIGINT NOT NULL,
    paid_amount BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid','cancelled')),
    due_date DATE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_sales_invoice ON sales (farm_id, invoice_number) WHERE deleted_at IS NULL AND invoice_number IS NOT NULL;

CREATE TABLE sale_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    sale_id UUID NOT NULL REFERENCES sales(id),
    item_type TEXT NOT NULL,
    item_id UUID,
    description TEXT NOT NULL,
    quantity NUMERIC(12,3) NOT NULL,
    unit TEXT NOT NULL,
    unit_price BIGINT NOT NULL,
    total_price BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id)
);

CREATE TABLE payables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    paid_amount BIGINT NOT NULL DEFAULT 0,
    due_date DATE,
    reference_type TEXT,
    reference_id UUID,
    status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE receivables (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    customer_id UUID REFERENCES customers(id),
    sale_id UUID REFERENCES sales(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    paid_amount BIGINT NOT NULL DEFAULT 0,
    due_date DATE,
    status TEXT NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid')),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

-- 6. Tugas & Notifikasi
CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    title TEXT NOT NULL,
    description TEXT,
    assigned_to UUID REFERENCES users(id),
    facility_id UUID REFERENCES facilities(id),
    due_date DATE,
    due_time TIME,
    is_recurring BOOLEAN NOT NULL DEFAULT false,
    recurrence_rule TEXT,
    priority TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','in_progress','done','cancelled')),
    completed_at TIMESTAMPTZ,
    completed_by UUID REFERENCES users(id),
    checklist JSONB DEFAULT '[]',
    source_type TEXT,
    source_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_tasks_due ON tasks (farm_id, due_date) WHERE status IN ('pending','in_progress') AND deleted_at IS NULL;

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    user_id UUID NOT NULL REFERENCES users(id),
    type TEXT NOT NULL,
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    reference_type TEXT,
    reference_id UUID,
    is_read BOOLEAN NOT NULL DEFAULT false,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id)
);

CREATE INDEX idx_notifications_user ON notifications (user_id, is_read, created_at DESC);

-- ==============================================================================
-- Aktifkan RLS & Kebijakan Isolasi Farm untuk Semua Tabel Domain
-- ==============================================================================
-- +goose StatementBegin
DO $$
DECLARE
    tbl TEXT;
    domain_tables TEXT[] := ARRAY[
        'facilities', 'item_categories', 'suppliers', 'items', 'unit_conversions',
        'lots', 'stock_movements', 'stocktakes', 'stocktake_items',
        'species', 'breeds', 'animals', 'flocks', 'animal_events', 'flock_events',
        'health_records', 'breeding_records', 'feeding_logs', 'production_logs', 'vaccine_schedules',
        'crop_types', 'varieties', 'crop_cycles', 'crop_activities', 'harvests', 'pest_records', 'weather_logs',
        'transactions', 'customers', 'sales', 'sale_items', 'payables', 'receivables',
        'tasks', 'notifications'
    ];
BEGIN
    FOREACH tbl IN ARRAY domain_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY;', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY;', tbl);
        EXECUTE format(
            'CREATE POLICY %I ON %I FOR ALL USING (farm_id = (SELECT app_current_farm_id())) WITH CHECK (farm_id = (SELECT app_current_farm_id()));',
            tbl || '_farm_isolation', tbl
        );
    END LOOP;
END
$$;
-- +goose StatementEnd

-- ==============================================================================
-- Trigger SECURITY DEFINER & Immutability (ERD v0.5)
-- ==============================================================================

-- +goose StatementBegin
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
-- +goose StatementEnd

CREATE TRIGGER trg_stock_movements_lot_remaining
    AFTER INSERT ON stock_movements
    FOR EACH ROW EXECUTE FUNCTION update_lot_remaining();

-- +goose StatementBegin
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
-- +goose StatementEnd

CREATE TRIGGER trg_flock_events_count
    AFTER INSERT ON flock_events
    FOR EACH ROW EXECUTE FUNCTION update_flock_count();

-- +goose StatementBegin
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
-- +goose StatementEnd

CREATE TRIGGER trg_items_immutable_base_unit
    BEFORE UPDATE ON items
    FOR EACH ROW EXECUTE FUNCTION prevent_base_unit_change();

-- +goose Down
DROP TRIGGER IF EXISTS trg_items_immutable_base_unit ON items;
DROP FUNCTION IF EXISTS prevent_base_unit_change();
DROP TRIGGER IF EXISTS trg_flock_events_count ON flock_events;
DROP FUNCTION IF EXISTS update_flock_count();
DROP TRIGGER IF EXISTS trg_stock_movements_lot_remaining ON stock_movements;
DROP FUNCTION IF EXISTS update_lot_remaining();

DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS tasks CASCADE;
DROP TABLE IF EXISTS receivables CASCADE;
DROP TABLE IF EXISTS payables CASCADE;
DROP TABLE IF EXISTS sale_items CASCADE;
DROP TABLE IF EXISTS sales CASCADE;
DROP TABLE IF EXISTS customers CASCADE;
DROP TABLE IF EXISTS transactions CASCADE;
DROP TABLE IF EXISTS weather_logs CASCADE;
DROP TABLE IF EXISTS pest_records CASCADE;
DROP TABLE IF EXISTS harvests CASCADE;
DROP TABLE IF EXISTS crop_activities CASCADE;
DROP TABLE IF EXISTS crop_cycles CASCADE;
DROP TABLE IF EXISTS varieties CASCADE;
DROP TABLE IF EXISTS crop_types CASCADE;
DROP TABLE IF EXISTS vaccine_schedules CASCADE;
DROP TABLE IF EXISTS production_logs CASCADE;
DROP TABLE IF EXISTS feeding_logs CASCADE;
DROP TABLE IF EXISTS breeding_records CASCADE;
DROP TABLE IF EXISTS health_records CASCADE;
DROP TABLE IF EXISTS flock_events CASCADE;
DROP TABLE IF EXISTS animal_events CASCADE;
DROP TABLE IF EXISTS flocks CASCADE;
DROP TABLE IF EXISTS animals CASCADE;
DROP TABLE IF EXISTS breeds CASCADE;
DROP TABLE IF EXISTS species CASCADE;
DROP TABLE IF EXISTS stocktake_items CASCADE;
DROP TABLE IF EXISTS stocktakes CASCADE;
DROP TABLE IF EXISTS stock_movements CASCADE;
DROP TABLE IF EXISTS lots CASCADE;
DROP TABLE IF EXISTS unit_conversions CASCADE;
DROP TABLE IF EXISTS items CASCADE;
DROP TABLE IF EXISTS suppliers CASCADE;
DROP TABLE IF EXISTS item_categories CASCADE;
DROP TABLE IF EXISTS facilities CASCADE;
