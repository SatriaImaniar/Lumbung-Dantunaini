package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// allowedFields is an explicit whitelist of log attribute keys to prevent
// accidental leakage of passwords, tokens, or PII into structured logs.
var allowedFields = map[string]struct{}{
	"request_id":  {},
	"method":      {},
	"path":        {},
	"status":      {},
	"duration_ms": {},
	"ip":          {},
	"user_id":     {},
	"farm_id":     {},
	"action":      {},
	"entity_type": {},
	"entity_id":   {},
	"error":       {},
	"component":   {},
	"listen_addr": {},
	"dev_mode":    {},
	"version":     {},
}

// New creates a JSON slog.Logger configured with the given level and an
// attribute whitelist filter.
func New(level string, w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	var lvl slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: lvl,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			// Always preserve standard slog built-in top-level keys.
			switch a.Key {
			case slog.TimeKey, slog.LevelKey, slog.MessageKey, slog.SourceKey:
				return a
			}
			if _, ok := allowedFields[a.Key]; !ok {
				return slog.String(a.Key, "[REDACTED]")
			}
			return a
		},
	})
	return slog.New(handler)
}
