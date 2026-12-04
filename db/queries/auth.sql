-- name: GetCredentialsForLogin :one
SELECT * FROM auth_get_credentials_for_login(sqlc.arg(username));

-- name: GetUserSecrets :one
SELECT * FROM auth_get_user_secrets(sqlc.arg(user_id));

-- name: UpdateUserSecrets :exec
SELECT auth_update_user_secrets(
    sqlc.arg(user_id),
    sqlc.narg(password_hash),
    sqlc.narg(totp_secret_enc),
    sqlc.narg(recovery_codes),
    sqlc.narg(must_change_password)
);

-- name: CreateSession :exec
SELECT auth_create_session(
    sqlc.arg(id),
    sqlc.arg(user_id),
    sqlc.arg(token_hash),
    sqlc.narg(ip_address),
    sqlc.narg(user_agent),
    sqlc.narg(farm_id),
    sqlc.arg(remember),
    sqlc.arg(expires_at),
    sqlc.arg(absolute_expires_at)
);

-- name: GetSessionByToken :one
SELECT * FROM auth_get_session_by_token(sqlc.arg(token_hash));

-- name: TouchSession :exec
SELECT auth_touch_session(sqlc.arg(session_id), sqlc.arg(new_expires_at));

-- name: DeleteSessionByToken :exec
SELECT auth_delete_session(sqlc.arg(token_hash));

-- name: DeleteAllUserSessions :exec
DELETE FROM sessions WHERE user_id = sqlc.arg(user_id);

-- name: UpdateSessionFarm :exec
UPDATE sessions SET farm_id = sqlc.arg(farm_id) WHERE id = sqlc.arg(session_id) AND user_id = sqlc.arg(user_id);

-- name: RecordLoginAttempt :exec
SELECT auth_record_login_attempt(sqlc.arg(username), sqlc.arg(ip_address), sqlc.arg(was_successful));

-- name: CheckLoginRateLimit :one
SELECT * FROM auth_check_login_rate_limit(sqlc.arg(username), sqlc.arg(ip_address));

-- name: SetupHasUsers :one
SELECT setup_has_users();

-- name: SetupHasActiveToken :one
SELECT setup_has_active_token();

-- name: SetupCreateToken :exec
SELECT setup_create_token(sqlc.arg(id), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- name: SetupCreateInitialAdmin :one
SELECT setup_create_initial_admin(
    sqlc.narg(token_hash),
    sqlc.arg(user_id),
    sqlc.arg(username),
    sqlc.arg(display_name),
    sqlc.arg(password_hash),
    sqlc.arg(farm_id),
    sqlc.arg(farm_name),
    sqlc.arg(farm_slug),
    sqlc.arg(business_focus),
    sqlc.arg(membership_id)
);

-- name: ListUserMemberships :many
SELECT m.id, m.farm_id, m.role, m.is_default, f.name AS farm_name, f.business_focus, f.timezone
FROM memberships m
JOIN farms f ON f.id = m.farm_id
WHERE m.user_id = sqlc.arg(user_id)
  AND m.deleted_at IS NULL
  AND f.deleted_at IS NULL
ORDER BY m.is_default DESC, f.name ASC;

-- name: GetUserMembershipForFarm :one
SELECT m.id, m.role, f.name AS farm_name, f.business_focus, f.timezone
FROM memberships m
JOIN farms f ON f.id = m.farm_id
WHERE m.user_id = sqlc.arg(user_id)
  AND m.farm_id = sqlc.arg(farm_id)
  AND m.deleted_at IS NULL
  AND f.deleted_at IS NULL;

-- name: UpdateUserPreferences :exec
UPDATE users
SET theme = COALESCE(sqlc.narg(theme), theme),
    font_size = COALESCE(sqlc.narg(font_size), font_size),
    simple_mode = COALESCE(sqlc.narg(simple_mode), simple_mode),
    updated_at = now()
WHERE id = sqlc.arg(user_id) AND deleted_at IS NULL;

-- name: ListFarmTeamUsers :many
SELECT u.id, u.username, u.display_name, u.is_active, u.must_change_password,
       m.role, u.created_at
FROM users u
JOIN memberships m ON m.user_id = u.id
WHERE m.farm_id = sqlc.arg(farm_id)
  AND m.deleted_at IS NULL
  AND u.deleted_at IS NULL
ORDER BY u.display_name ASC;

-- name: AdminCreateUser :exec
SELECT admin_create_user(
    sqlc.arg(farm_id),
    sqlc.arg(user_id),
    sqlc.arg(membership_id),
    sqlc.arg(username),
    sqlc.arg(display_name),
    sqlc.arg(password_hash),
    sqlc.arg(role)
);

-- name: AdminUpdateUserStatus :exec
SELECT admin_update_user_status(sqlc.arg(user_id), sqlc.arg(is_active));

-- name: AdminResetUserPassword :exec
SELECT admin_reset_user_password(sqlc.arg(user_id), sqlc.arg(password_hash));

-- name: InsertAuditLog :exec
INSERT INTO audit_log (farm_id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent)
VALUES (sqlc.narg(farm_id), sqlc.narg(user_id), sqlc.arg(action), sqlc.narg(entity_type), sqlc.narg(entity_id), sqlc.narg(old_values), sqlc.narg(new_values), sqlc.narg(ip_address), sqlc.narg(user_agent));
