-- +goose Up
-- ==============================================================================
-- Lumbung — Migrasi 00002: Tabel Sistem (attachments, settings, jobs, units,
-- transaction_categories) & Fungsi SECURITY DEFINER Pra-Auth / Admin
-- ==============================================================================

-- 1. attachments
CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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

ALTER TABLE attachments ENABLE ROW LEVEL SECURITY;
ALTER TABLE attachments FORCE ROW LEVEL SECURITY;
CREATE POLICY attachments_farm_isolation ON attachments
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));

-- 2. settings
CREATE TABLE settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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

ALTER TABLE settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE settings FORCE ROW LEVEL SECURITY;
CREATE POLICY settings_farm_isolation ON settings
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));

-- 3. jobs (farm_id NULLABLE untuk tugas lintas-farm; kebijakan FOR ALL per ERD v0.5)
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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

CREATE INDEX idx_jobs_next_run ON jobs (next_run_at) WHERE status = 'active' AND deleted_at IS NULL;

ALTER TABLE jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE jobs FORCE ROW LEVEL SECURITY;
CREATE POLICY jobs_isolation ON jobs
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL)
    WITH CHECK (farm_id = (SELECT app_current_farm_id()) OR farm_id IS NULL);

-- 4. units (Master satuan per farm; non-partial UNIQUE untuk target FK)
CREATE TABLE units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    symbol TEXT NOT NULL,
    dimension TEXT NOT NULL CHECK (dimension IN ('mass','volume','count','area','length','other')),
    is_system BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    UNIQUE (farm_id, symbol)
);

ALTER TABLE units ENABLE ROW LEVEL SECURITY;
ALTER TABLE units FORCE ROW LEVEL SECURITY;
CREATE POLICY units_farm_isolation ON units
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));

-- 5. transaction_categories
CREATE TABLE transaction_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    farm_id UUID NOT NULL REFERENCES farms(id),
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('income','expense')),
    is_system BOOLEAN NOT NULL DEFAULT false,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID REFERENCES users(id),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_tx_cat_name ON transaction_categories (farm_id, name, type) WHERE deleted_at IS NULL;

ALTER TABLE transaction_categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE transaction_categories FORCE ROW LEVEL SECURITY;
CREATE POLICY transaction_categories_farm_isolation ON transaction_categories
    FOR ALL
    USING (farm_id = (SELECT app_current_farm_id()))
    WITH CHECK (farm_id = (SELECT app_current_farm_id()));

-- ==============================================================================
-- Fungsi SECURITY DEFINER (dimiliki lumbung_migrator, SET search_path = pg_catalog, public)
-- ==============================================================================

-- +goose StatementBegin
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
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT u.id, u.username, u.display_name, u.password_hash,
           u.totp_secret_enc, u.recovery_codes, u.is_active,
           u.must_change_password, u.font_size, u.theme, u.simple_mode, u.language
    FROM users u
    WHERE u.username = p_username AND u.deleted_at IS NULL
    LIMIT 1;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_get_user_secrets(p_user_id UUID)
RETURNS TABLE (
    password_hash TEXT,
    totp_secret_enc BYTEA,
    recovery_codes BYTEA
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT password_hash, totp_secret_enc, recovery_codes
    FROM users
    WHERE id = p_user_id AND deleted_at IS NULL
    LIMIT 1;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_update_user_secrets(
    p_user_id UUID,
    p_password_hash TEXT,
    p_totp_secret_enc BYTEA,
    p_recovery_codes BYTEA,
    p_must_change_password BOOLEAN
) RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
BEGIN
    UPDATE users
    SET password_hash = COALESCE(p_password_hash, password_hash),
        totp_secret_enc = p_totp_secret_enc,
        recovery_codes = p_recovery_codes,
        must_change_password = COALESCE(p_must_change_password, must_change_password),
        updated_at = now()
    WHERE id = p_user_id AND deleted_at IS NULL;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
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
) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    INSERT INTO sessions (
        id, user_id, token_hash, ip_address, user_agent,
        farm_id, remember, expires_at, absolute_expires_at
    ) VALUES (
        p_id, p_user_id, p_token_hash, p_ip, p_user_agent,
        p_farm_id, p_remember, p_expires_at, p_absolute_expires_at
    );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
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
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT s.id, s.user_id, s.farm_id, s.remember, s.expires_at, s.absolute_expires_at,
           u.username, u.display_name, u.is_active, u.must_change_password,
           u.font_size, u.theme, u.simple_mode, u.language,
           (u.totp_secret_enc IS NOT NULL) AS has_2fa
    FROM sessions s
    JOIN users u ON u.id = s.user_id
    WHERE s.token_hash = p_token_hash
      AND s.expires_at > now()
      AND s.absolute_expires_at > now()
      AND u.deleted_at IS NULL
    LIMIT 1;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_touch_session(p_session_id UUID, p_new_expires_at TIMESTAMPTZ) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    UPDATE sessions
    SET last_seen_at = now(), expires_at = p_new_expires_at
    WHERE id = p_session_id;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_delete_session(p_token_hash BYTEA) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    DELETE FROM sessions WHERE token_hash = p_token_hash;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_cleanup_expired_sessions() RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM sessions WHERE expires_at <= now() OR absolute_expires_at <= now();
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_record_login_attempt(
    p_username TEXT,
    p_ip INET,
    p_was_successful BOOLEAN
) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    INSERT INTO login_attempts (username, ip_address, was_successful)
    VALUES (p_username, p_ip, p_was_successful);
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_check_login_rate_limit(
    p_username TEXT,
    p_ip INET
) RETURNS TABLE (
    failed_count BIGINT,
    last_attempt_at TIMESTAMPTZ
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    WITH last_ok AS (
        SELECT COALESCE(MAX(attempted_at), now() - interval '15 minutes') AS since_ts
        FROM login_attempts
        WHERE username = p_username AND ip_address = p_ip AND was_successful = true
          AND attempted_at > now() - interval '15 minutes'
    )
    SELECT COUNT(*)::BIGINT, MAX(la.attempted_at)
    FROM login_attempts la, last_ok
    WHERE la.username = p_username
      AND la.ip_address = p_ip
      AND la.was_successful = false
      AND la.attempted_at > GREATEST(last_ok.since_ts, now() - interval '15 minutes');
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION auth_cleanup_login_attempts() RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM login_attempts WHERE attempted_at < now() - interval '24 hours';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION setup_has_users() RETURNS BOOLEAN
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT EXISTS (SELECT 1 FROM users WHERE deleted_at IS NULL);
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION setup_create_token(p_id UUID, p_token_hash BYTEA, p_expires_at TIMESTAMPTZ) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    INSERT INTO setup_tokens (id, token_hash, expires_at) VALUES (p_id, p_token_hash, p_expires_at);
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION setup_has_active_token() RETURNS BOOLEAN
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT EXISTS (
        SELECT 1 FROM setup_tokens WHERE used_at IS NULL AND expires_at > now()
    );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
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
) RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
    v_token_id UUID;
BEGIN
    -- Advisory lock mencegah race condition pembuatan admin ganda (D-027)
    PERFORM pg_advisory_xact_lock(739102485);

    IF EXISTS (SELECT 1 FROM users WHERE deleted_at IS NULL) THEN
        RETURN false;
    END IF;

    IF p_token_hash IS NOT NULL THEN
        SELECT id INTO v_token_id
        FROM setup_tokens
        WHERE token_hash = p_token_hash AND used_at IS NULL AND expires_at > now()
        LIMIT 1;

        IF v_token_id IS NULL THEN
            RETURN false;
        END IF;

        UPDATE setup_tokens SET used_at = now() WHERE id = v_token_id;
    END IF;

    INSERT INTO users (id, username, display_name, password_hash, is_active)
    VALUES (p_user_id, p_username, p_display_name, p_password_hash, true);

    INSERT INTO farms (id, name, slug, business_focus)
    VALUES (p_farm_id, p_farm_name, p_farm_slug, p_business_focus);

    INSERT INTO memberships (id, user_id, farm_id, role, is_default)
    VALUES (p_membership_id, p_user_id, p_farm_id, 'owner', true);

    RETURN true;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION admin_create_user(
    p_farm_id UUID,
    p_user_id UUID,
    p_membership_id UUID,
    p_username TEXT,
    p_display_name TEXT,
    p_password_hash TEXT,
    p_role TEXT
) RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
BEGIN
    INSERT INTO users (id, username, display_name, password_hash, must_change_password, is_active)
    VALUES (p_user_id, p_username, p_display_name, p_password_hash, true, true);

    INSERT INTO memberships (id, user_id, farm_id, role, is_default)
    VALUES (p_membership_id, p_user_id, p_farm_id, p_role, true);
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION admin_update_user_status(p_user_id UUID, p_is_active BOOLEAN) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    UPDATE users SET is_active = p_is_active, updated_at = now()
    WHERE id = p_user_id AND deleted_at IS NULL;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION admin_reset_user_password(p_user_id UUID, p_password_hash TEXT) RETURNS VOID
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    UPDATE users
    SET password_hash = p_password_hash, must_change_password = true, updated_at = now()
    WHERE id = p_user_id AND deleted_at IS NULL;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION jobs_get_due_system_wide()
RETURNS TABLE (id UUID, type TEXT, schedule TEXT, payload JSONB)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
    SELECT id, type, schedule, payload
    FROM jobs
    WHERE farm_id IS NULL AND status = 'active' AND deleted_at IS NULL
      AND (next_run_at IS NULL OR next_run_at <= now());
$$;
-- +goose StatementEnd

-- Cabut EXECUTE dari PUBLIC, beri hanya kepada lumbung_app (D-014)
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA public FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app_current_user_id() TO lumbung_app, lumbung_readonly;
GRANT EXECUTE ON FUNCTION app_current_farm_id() TO lumbung_app, lumbung_readonly;
GRANT EXECUTE ON FUNCTION auth_get_credentials_for_login(TEXT) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_get_user_secrets(UUID) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_update_user_secrets(UUID, TEXT, BYTEA, BYTEA, BOOLEAN) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_create_session(UUID, UUID, BYTEA, INET, TEXT, UUID, BOOLEAN, TIMESTAMPTZ, TIMESTAMPTZ) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_get_session_by_token(BYTEA) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_touch_session(UUID, TIMESTAMPTZ) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_delete_session(BYTEA) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_cleanup_expired_sessions() TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_record_login_attempt(TEXT, INET, BOOLEAN) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_check_login_rate_limit(TEXT, INET) TO lumbung_app;
GRANT EXECUTE ON FUNCTION auth_cleanup_login_attempts() TO lumbung_app;
GRANT EXECUTE ON FUNCTION setup_has_users() TO lumbung_app;
GRANT EXECUTE ON FUNCTION setup_create_token(UUID, BYTEA, TIMESTAMPTZ) TO lumbung_app;
GRANT EXECUTE ON FUNCTION setup_has_active_token() TO lumbung_app;
GRANT EXECUTE ON FUNCTION setup_create_initial_admin(BYTEA, UUID, TEXT, TEXT, TEXT, UUID, TEXT, TEXT, TEXT, UUID) TO lumbung_app;
GRANT EXECUTE ON FUNCTION admin_create_user(UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT) TO lumbung_app;
GRANT EXECUTE ON FUNCTION admin_update_user_status(UUID, BOOLEAN) TO lumbung_app;
GRANT EXECUTE ON FUNCTION admin_reset_user_password(UUID, TEXT) TO lumbung_app;
GRANT EXECUTE ON FUNCTION jobs_get_due_system_wide() TO lumbung_app;

-- +goose Down
DROP FUNCTION IF EXISTS jobs_get_due_system_wide();
DROP FUNCTION IF EXISTS admin_reset_user_password(UUID, TEXT);
DROP FUNCTION IF EXISTS admin_update_user_status(UUID, BOOLEAN);
DROP FUNCTION IF EXISTS admin_create_user(UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT);
DROP FUNCTION IF EXISTS setup_create_initial_admin(BYTEA, UUID, TEXT, TEXT, TEXT, UUID, TEXT, TEXT, TEXT, UUID);
DROP FUNCTION IF EXISTS setup_has_active_token();
DROP FUNCTION IF EXISTS setup_create_token(UUID, BYTEA, TIMESTAMPTZ);
DROP FUNCTION IF EXISTS setup_has_users();
DROP FUNCTION IF EXISTS auth_cleanup_login_attempts();
DROP FUNCTION IF EXISTS auth_check_login_rate_limit(TEXT, INET);
DROP FUNCTION IF EXISTS auth_record_login_attempt(TEXT, INET, BOOLEAN);
DROP FUNCTION IF EXISTS auth_cleanup_expired_sessions();
DROP FUNCTION IF EXISTS auth_delete_session(BYTEA);
DROP FUNCTION IF EXISTS auth_touch_session(UUID, TIMESTAMPTZ);
DROP FUNCTION IF EXISTS auth_get_session_by_token(BYTEA);
DROP FUNCTION IF EXISTS auth_create_session(UUID, UUID, BYTEA, INET, TEXT, UUID, BOOLEAN, TIMESTAMPTZ, TIMESTAMPTZ);
DROP FUNCTION IF EXISTS auth_update_user_secrets(UUID, TEXT, BYTEA, BYTEA, BOOLEAN);
DROP FUNCTION IF EXISTS auth_get_user_secrets(UUID);
DROP FUNCTION IF EXISTS auth_get_credentials_for_login(TEXT);
DROP TABLE IF EXISTS transaction_categories CASCADE;
DROP TABLE IF EXISTS units CASCADE;
DROP TABLE IF EXISTS jobs CASCADE;
DROP TABLE IF EXISTS settings CASCADE;
DROP TABLE IF EXISTS attachments CASCADE;
