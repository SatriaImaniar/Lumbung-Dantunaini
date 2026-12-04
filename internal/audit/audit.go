package audit

import (
	"context"
	"encoding/json"
	"net/netip"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	sqlc "github.com/satriaimaniar/lumbung/internal/platform/db/sqlc"
)

// allowedFields restricts which keys may be persisted in audit_log JSONB
// snapshots so secrets, password hashes, or tokens are never recorded.
var allowedFields = map[string]struct{}{
	"username":       {},
	"display_name":   {},
	"role":           {},
	"is_active":      {},
	"theme":          {},
	"font_size":      {},
	"simple_mode":    {},
	"farm_name":      {},
	"business_focus": {},
	"has_2fa":        {},
}

// Entry represents an append-only audit log event.
type Entry struct {
	FarmID     *uuid.UUID
	UserID     *uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	OldValues  map[string]any
	NewValues  map[string]any
	IPAddress  *netip.Addr
	UserAgent  string
}

// sanitizeMap returns a JSON-encoded map containing only whitelisted keys.
func sanitizeMap(m map[string]any) []byte {
	if len(m) == 0 {
		return nil
	}
	clean := make(map[string]any)
	for k, v := range m {
		if _, ok := allowedFields[k]; ok {
			clean[k] = v
		}
	}
	if len(clean) == 0 {
		return nil
	}
	b, err := json.Marshal(clean)
	if err != nil {
		return nil
	}
	return b
}

// Record inserts an append-only audit log row using the provided sqlc Queries
// (which should run inside the active RLS transaction).
func Record(ctx context.Context, q sqlc.Querier, e Entry) error {
	var farmID uuid.NullUUID
	if e.FarmID != nil {
		farmID = uuid.NullUUID{UUID: *e.FarmID, Valid: true}
	}
	var userID uuid.NullUUID
	if e.UserID != nil {
		userID = uuid.NullUUID{UUID: *e.UserID, Valid: true}
	}
	var entityID uuid.NullUUID
	if e.EntityID != nil {
		entityID = uuid.NullUUID{UUID: *e.EntityID, Valid: true}
	}

	var entityType pgtype.Text
	if e.EntityType != "" {
		entityType = pgtype.Text{String: e.EntityType, Valid: true}
	}
	var ua pgtype.Text
	if e.UserAgent != "" {
		ua = pgtype.Text{String: e.UserAgent, Valid: true}
	}

	return q.InsertAuditLog(ctx, sqlc.InsertAuditLogParams{
		FarmID:     farmID,
		UserID:     userID,
		Action:     e.Action,
		EntityType: entityType,
		EntityID:   entityID,
		OldValues:  sanitizeMap(e.OldValues),
		NewValues:  sanitizeMap(e.NewValues),
		IpAddress:  e.IPAddress,
		UserAgent:  ua,
	})
}
