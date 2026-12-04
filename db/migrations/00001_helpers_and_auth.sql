-- +goose Up
-- ==============================================================================
-- Lumbung — Migrasi 00001: Fungsi Helper RLS, Auth, Sesi, Audit, & Setup
-- Dijalankan oleh lumbung_migrator (BYPASSRLS)
-- ==============================================================================

-- 1. Fungsi Helper Konteks RLS (D-013, D-014)
-- +goose StatementBegin
CREATE FUNCTION app_current_user_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$
        SELECT NULLIF(current_setting('app.current_user_id', true), '')::uuid;
    $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION app_current_farm_id() RETURNS UUID
    LANGUAGE sql STABLE AS $$
        SELECT NULLIF(current_setting('app.current_farm_id', true), '')::uuid;
    $$;
-- +goose StatementEnd

-- 2. Tabel farms (Root tenant)
CREATE TABLE farms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    business_focus TEXT NOT NULL DEFAULT 'mixed' CHECK (business_focus IN ('livestock','crops','mixed')),
    description TEXT,
    timezone TEXT NOT NULL DEFAULT 'Asia/Jakarta',
    settings JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

ALTER TABLE farms ENABLE ROW LEVEL SECURITY;
ALTER TABLE farms FORCE ROW LEVEL SECURITY;

-- 3. Tabel users (Column-level SELECT protection + team read)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    email TEXT,
    phone_encrypted BYTEA,
    password_hash TEXT NOT NULL,
    totp_secret_enc BYTEA,
    recovery_codes BYTEA,
    is_active BOOLEAN NOT NULL DEFAULT true,
    must_change_password BOOLEAN NOT NULL DEFAULT false,
    font_size TEXT NOT NULL DEFAULT 'normal' CHECK (font_size IN ('normal','large','xlarge')),
    theme TEXT NOT NULL DEFAULT 'system' CHECK (theme IN ('light','dark','system')),
    simple_mode BOOLEAN NOT NULL DEFAULT true,
    language TEXT NOT NULL DEFAULT 'id',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;

-- 4. Tabel memberships
CREATE TABLE memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    farm_id UUID NOT NULL REFERENCES farms(id),
    role TEXT NOT NULL CHECK (role IN ('owner','manager','worker','viewer')),
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_memberships_user_farm ON memberships (user_id, farm_id) WHERE deleted_at IS NULL;

ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships FORCE ROW LEVEL SECURITY;

-- Kebijakan farms: user hanya melihat farm di mana ia punya membership aktif
CREATE POLICY farms_member_read ON farms
    FOR SELECT
    USING (
        id = (SELECT app_current_farm_id())
        OR id IN (
            SELECT farm_id FROM memberships
            WHERE user_id = (SELECT app_current_user_id())
              AND deleted_at IS NULL
        )
    );

CREATE POLICY farms_owner_update ON farms
    FOR UPDATE
    USING (id = (SELECT app_current_farm_id()))
    WITH CHECK (id = (SELECT app_current_farm_id()));

-- Kebijakan users: column-level SELECT (D-031)
REVOKE SELECT ON users FROM lumbung_app;
GRANT SELECT (
    id, username, display_name, email, is_active,
    must_change_password, font_size, theme, simple_mode, language,
    created_at, updated_at, deleted_at
) ON users TO lumbung_app;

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

-- Kebijakan memberships (D-031)
CREATE POLICY memberships_self_read ON memberships
    FOR SELECT
    USING (user_id = (SELECT app_current_user_id()));

CREATE POLICY memberships_farm_isolation ON memberships
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));

-- 5. Tabel sessions (D-026)
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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

CREATE INDEX idx_sessions_token_hash ON sessions (token_hash);
CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);

ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions FORCE ROW LEVEL SECURITY;

CREATE POLICY sessions_self_isolation ON sessions
    FOR ALL
    USING (user_id = (SELECT app_current_user_id()))
    WITH CHECK (user_id = (SELECT app_current_user_id()));

-- 6. Tabel login_attempts (default-deny; akses eksklusif via SECURITY DEFINER)
CREATE TABLE login_attempts (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL,
    ip_address INET NOT NULL,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    was_successful BOOLEAN NOT NULL DEFAULT false
);

CREATE INDEX idx_login_attempts_lookup ON login_attempts (username, ip_address, attempted_at DESC);

ALTER TABLE login_attempts ENABLE ROW LEVEL SECURITY;
ALTER TABLE login_attempts FORCE ROW LEVEL SECURITY;

CREATE POLICY login_attempts_deny_all ON login_attempts
    FOR ALL
    USING (false)
    WITH CHECK (false);

-- 7. Tabel setup_tokens (default-deny; akses eksklusif via SECURITY DEFINER)
CREATE TABLE setup_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE setup_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE setup_tokens FORCE ROW LEVEL SECURITY;

CREATE POLICY setup_tokens_deny_all ON setup_tokens
    FOR ALL
    USING (false)
    WITH CHECK (false);

-- 8. Tabel audit_log (Append-only + RLS SELECT & INSERT per ERD v0.5)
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

CREATE INDEX idx_audit_log_farm_created ON audit_log (farm_id, created_at DESC);

REVOKE UPDATE, DELETE ON audit_log FROM lumbung_app;

ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_log FORCE ROW LEVEL SECURITY;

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

-- +goose Down
DROP TABLE IF EXISTS audit_log CASCADE;
DROP TABLE IF EXISTS setup_tokens CASCADE;
DROP TABLE IF EXISTS login_attempts CASCADE;
DROP TABLE IF EXISTS sessions CASCADE;
DROP TABLE IF EXISTS memberships CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS farms CASCADE;
DROP FUNCTION IF EXISTS app_current_farm_id();
DROP FUNCTION IF EXISTS app_current_user_id();
