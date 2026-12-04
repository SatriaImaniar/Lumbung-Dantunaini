-- =============================================================================
-- Lumbung — Schema untuk sqlc (db/schema/schema.sql)
--
-- File ini adalah SATU-SATUNYA sumber skema yang dibaca sqlc.
-- Goose menggunakan db/migrations/ secara terpisah.
--
-- Perbarui file ini setiap kali ada migrasi baru yang menambah/mengubah
-- tabel atau fungsi yang di-query oleh sqlc.
-- =============================================================================

-- ==================== Helper Functions ====================

CREATE FUNCTION app_current_user_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$ SELECT NULL::UUID; $$;

CREATE FUNCTION app_current_farm_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$ SELECT NULL::UUID; $$;

-- ==================== Tabel Auth & System ====================

CREATE TABLE farms (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    business_focus TEXT NOT NULL DEFAULT 'mixed',
    description TEXT,
    timezone TEXT NOT NULL DEFAULT 'Asia/Jakarta',
    settings JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE users (
    id UUID PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    email TEXT,
    phone_encrypted BYTEA,
    password_hash TEXT NOT NULL,
    totp_secret_enc BYTEA,
    recovery_codes BYTEA,
    is_active BOOLEAN NOT NULL DEFAULT true,
    must_change_password BOOLEAN NOT NULL DEFAULT false,
    font_size TEXT NOT NULL DEFAULT 'normal',
    theme TEXT NOT NULL DEFAULT 'system',
    simple_mode BOOLEAN NOT NULL DEFAULT true,
    language TEXT NOT NULL DEFAULT 'id',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE memberships (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    farm_id UUID NOT NULL REFERENCES farms(id),
    role TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    token_hash BYTEA NOT NULL UNIQUE,
    ip_address INET,
    user_agent TEXT,
    farm_id UUID REFERENCES farms(id),
    remember BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    absolute_expires_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE login_attempts (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL,
    ip_address INET NOT NULL,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    was_successful BOOLEAN NOT NULL DEFAULT false
);

CREATE TABLE setup_tokens (
    id UUID PRIMARY KEY,
    token_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE audit_log (
    id BIGSERIAL PRIMARY KEY,
    farm_id UUID REFERENCES farms(id),
    user_id UUID,
    action TEXT NOT NULL,
    entity_type TEXT,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ==================== Tabel System ====================

CREATE TABLE units (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    symbol TEXT NOT NULL,
    dimension TEXT NOT NULL,
    is_system BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    UNIQUE (farm_id, symbol)
);

CREATE TABLE attachments (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms(id),
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    filename TEXT NOT NULL,
    stored_name TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE settings (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms(id),
    key TEXT NOT NULL,
    value JSONB NOT NULL,
    updated_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ,
    UNIQUE (farm_id, key)
);

CREATE TABLE jobs (
    id UUID PRIMARY KEY,
    farm_id UUID REFERENCES farms(id),
    type TEXT NOT NULL,
    schedule TEXT,
    payload JSONB,
    status TEXT NOT NULL DEFAULT 'active',
    last_run_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE transaction_categories (
    id UUID PRIMARY KEY,
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    is_system BOOLEAN NOT NULL DEFAULT false,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

-- ==================== SECURITY DEFINER function stubs (untuk inferensi tipe sqlc) ====================

CREATE FUNCTION auth_get_credentials_for_login(p_username TEXT)
RETURNS TABLE (
    id UUID,
    username TEXT,
    display_name TEXT,
    password_hash TEXT,
    totp_secret_enc BYTEA,
    recovery_codes BYTEA,
    is_active BOOLEAN,
    must_change_password BOOLEAN,
    font_size TEXT,
    theme TEXT,
    simple_mode BOOLEAN,
    language TEXT
) LANGUAGE sql AS $$ SELECT NULL::UUID, NULL::TEXT, NULL::TEXT, NULL::TEXT, NULL::BYTEA, NULL::BYTEA, NULL::BOOLEAN, NULL::BOOLEAN, NULL::TEXT, NULL::TEXT, NULL::BOOLEAN, NULL::TEXT; $$;

CREATE FUNCTION auth_get_user_secrets(p_user_id UUID)
RETURNS TABLE (
    password_hash TEXT,
    totp_secret_enc BYTEA,
    recovery_codes BYTEA
) LANGUAGE sql AS $$ SELECT NULL::TEXT, NULL::BYTEA, NULL::BYTEA; $$;

CREATE FUNCTION auth_update_user_secrets(
    p_user_id UUID,
    p_password_hash TEXT,
    p_totp_secret_enc BYTEA,
    p_recovery_codes BYTEA,
    p_must_change_password BOOLEAN
) RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION auth_create_session(
    p_id UUID,
    p_user_id UUID,
    p_token_hash BYTEA,
    p_ip INET,
    p_user_agent TEXT,
    p_farm_id UUID,
    p_remember BOOLEAN,
    p_expires_at TIMESTAMPTZ,
    p_absolute_expires_at TIMESTAMPTZ
) RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION auth_get_session_by_token(p_token_hash BYTEA)
RETURNS TABLE (
    session_id UUID,
    user_id UUID,
    farm_id UUID,
    remember BOOLEAN,
    expires_at TIMESTAMPTZ,
    absolute_expires_at TIMESTAMPTZ,
    username TEXT,
    display_name TEXT,
    is_active BOOLEAN,
    must_change_password BOOLEAN,
    font_size TEXT,
    theme TEXT,
    simple_mode BOOLEAN,
    language TEXT,
    has_2fa BOOLEAN
) LANGUAGE sql AS $$ SELECT NULL::UUID, NULL::UUID, NULL::UUID, NULL::BOOLEAN, NULL::TIMESTAMPTZ, NULL::TIMESTAMPTZ, NULL::TEXT, NULL::TEXT, NULL::BOOLEAN, NULL::BOOLEAN, NULL::TEXT, NULL::TEXT, NULL::BOOLEAN, NULL::TEXT, NULL::BOOLEAN; $$;

CREATE FUNCTION auth_touch_session(p_session_id UUID, p_new_expires_at TIMESTAMPTZ)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION auth_delete_session(p_token_hash BYTEA)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION auth_record_login_attempt(p_username TEXT, p_ip INET, p_was_successful BOOLEAN)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION auth_check_login_rate_limit(p_username TEXT, p_ip INET)
RETURNS TABLE (
    failed_count BIGINT,
    last_attempt_at TIMESTAMPTZ
) LANGUAGE sql AS $$ SELECT NULL::BIGINT, NULL::TIMESTAMPTZ; $$;

CREATE FUNCTION setup_has_users()
RETURNS BOOLEAN LANGUAGE sql AS $$ SELECT NULL::BOOLEAN; $$;

CREATE FUNCTION setup_has_active_token()
RETURNS BOOLEAN LANGUAGE sql AS $$ SELECT NULL::BOOLEAN; $$;

CREATE FUNCTION setup_create_token(p_id UUID, p_token_hash BYTEA, p_expires_at TIMESTAMPTZ)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION setup_create_initial_admin(
    p_token_hash BYTEA,
    p_user_id UUID,
    p_username TEXT,
    p_display_name TEXT,
    p_password_hash TEXT,
    p_farm_id UUID,
    p_farm_name TEXT,
    p_farm_slug TEXT,
    p_business_focus TEXT,
    p_membership_id UUID
) RETURNS BOOLEAN LANGUAGE sql AS $$ SELECT NULL::BOOLEAN; $$;

CREATE FUNCTION admin_create_user(
    p_farm_id UUID,
    p_user_id UUID,
    p_membership_id UUID,
    p_username TEXT,
    p_display_name TEXT,
    p_password_hash TEXT,
    p_role TEXT
) RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION admin_update_user_status(p_user_id UUID, p_is_active BOOLEAN)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;

CREATE FUNCTION admin_reset_user_password(p_user_id UUID, p_password_hash TEXT)
RETURNS VOID LANGUAGE sql AS $$ SELECT NULL; $$;
