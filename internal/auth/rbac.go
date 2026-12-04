package auth

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// Role constants matching memberships.role CHECK constraint.
const (
	RoleOwner   = "owner"
	RoleManager = "manager"
	RoleWorker  = "worker"
	RoleViewer  = "viewer"
)

// Permission represents a capability checked by RBAC middleware/handlers.
type Permission string

const (
	PermViewData        Permission = "view_data"
	PermRecordDaily     Permission = "record_daily"
	PermManageMaster    Permission = "manage_master"
	PermManageFinance   Permission = "manage_finance"
	PermManageUsers     Permission = "manage_users"
	PermManageBackup    Permission = "manage_backup"
	PermRestoreTrash    Permission = "restore_trash"
	PermManageFarmPrefs Permission = "manage_farm_prefs"
)

var rolePermissions = map[string]map[Permission]bool{
	RoleOwner: {
		PermViewData:        true,
		PermRecordDaily:     true,
		PermManageMaster:    true,
		PermManageFinance:   true,
		PermManageUsers:     true,
		PermManageBackup:    true,
		PermRestoreTrash:    true,
		PermManageFarmPrefs: true,
	},
	RoleManager: {
		PermViewData:        true,
		PermRecordDaily:     true,
		PermManageMaster:    true,
		PermManageFinance:   true,
		PermRestoreTrash:    true,
		PermManageFarmPrefs: true,
	},
	RoleWorker: {
		PermViewData:    true,
		PermRecordDaily: true,
	},
	RoleViewer: {
		PermViewData: true,
	},
}

// HasPermission returns true if role grants perm.
func HasPermission(role string, perm Permission) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	return perms[perm]
}

// Principal represents the authenticated user and active farm context.
type Principal struct {
	SessionID          uuid.UUID
	UserID             uuid.UUID
	FarmID             uuid.UUID
	FarmName           string
	BusinessFocus      string
	Timezone           string
	Role               string
	Username           string
	DisplayName        string
	MustChangePassword bool
	FontSize           string
	Theme              string
	SimpleMode         bool
	Language           string
	Has2FA             bool
}

type contextKey int

const principalKey contextKey = 1

// WithPrincipal attaches p to ctx.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

// PrincipalFromContext retrieves the authenticated Principal or nil.
func PrincipalFromContext(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey).(*Principal)
	return p
}

// RequirePermission returns HTTP middleware that enforces perm on the active Principal.
func RequirePermission(perm Permission, onForbidden func(http.ResponseWriter, *http.Request)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil || !HasPermission(p.Role, perm) {
				onForbidden(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// CanDeactivateOrRemoveMember checks D-040: a farm must never lose its last active owner.
func CanDeactivateOrRemoveMember(targetRole string, activeOwnerCount int) bool {
	if targetRole == RoleOwner && activeOwnerCount <= 1 {
		return false
	}
	return true
}
