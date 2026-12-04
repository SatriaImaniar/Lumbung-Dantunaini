package config

import (
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	AppName             string
	AppDomain           string
	ListenAddr          string
	DevMode             bool
	LogLevel            string
	TrustedProxies      []netip.Prefix
	DatabaseURL         string
	MigratorDatabaseURL string
	EncryptionKeys      map[byte][]byte
	CurrentKeyVersion   byte
	UploadDir           string
	MaxUploadBytes      int64
	BackupDir           string
}

// Load reads configuration from environment variables and validates required fields.
func Load() (*Config, error) {
	devMode := parseBool(os.Getenv("DEV_MODE"), false)

	appName := strings.TrimSpace(os.Getenv("APP_NAME"))
	if appName == "" {
		appName = "Lumbung"
	}

	appDomain := strings.TrimSpace(os.Getenv("APP_DOMAIN"))
	if appDomain == "" {
		appDomain = "localhost"
	}

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = "8080"
	}

	logLevel := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if logLevel == "" {
		logLevel = "info"
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	migratorURL := strings.TrimSpace(os.Getenv("MIGRATOR_DATABASE_URL"))

	proxies, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return nil, fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}

	keys, currentVer, err := parseEncryptionKeys(os.Getenv("ENCRYPTION_KEYS"), devMode)
	if err != nil {
		return nil, fmt.Errorf("invalid ENCRYPTION_KEYS: %w", err)
	}

	uploadDir := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}

	maxUpload := int64(10 * 1024 * 1024)
	if v := strings.TrimSpace(os.Getenv("MAX_UPLOAD_BYTES")); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid MAX_UPLOAD_BYTES")
		}
		maxUpload = parsed
	}

	backupDir := strings.TrimSpace(os.Getenv("BACKUP_DIR"))
	if backupDir == "" {
		backupDir = "./backups"
	}

	return &Config{
		AppName:             appName,
		AppDomain:           appDomain,
		ListenAddr:          ":" + port,
		DevMode:             devMode,
		LogLevel:            logLevel,
		TrustedProxies:      proxies,
		DatabaseURL:         dbURL,
		MigratorDatabaseURL: migratorURL,
		EncryptionKeys:      keys,
		CurrentKeyVersion:   currentVer,
		UploadDir:           uploadDir,
		MaxUploadBytes:      maxUpload,
		BackupDir:           backupDir,
	}, nil
}

func parseBool(raw string, fallback bool) bool {
	if raw == "" {
		return fallback
	}
	b, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return b
}

func parseTrustedProxies(raw string) ([]netip.Prefix, error) {
	if strings.TrimSpace(raw) == "" {
		return []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}, nil
	}
	parts := strings.Split(raw, ",")
	prefixes := make([]netip.Prefix, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, "/") {
			pref, err := netip.ParsePrefix(p)
			if err != nil {
				return nil, fmt.Errorf("invalid CIDR %q: %w", p, err)
			}
			prefixes = append(prefixes, pref)
			continue
		}
		addr, err := netip.ParseAddr(p)
		if err != nil {
			return nil, fmt.Errorf("invalid IP %q: %w", p, err)
		}
		prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return prefixes, nil
}

// parseEncryptionKeys parses "1:<64-hex>,2:<64-hex>" into versioned 32-byte AES-256 keys.
// The highest version number becomes CurrentKeyVersion.
func parseEncryptionKeys(raw string, devMode bool) (map[byte][]byte, byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if devMode {
			// Ephemeral deterministic dev-only key when DEV_MODE=true and no key provided.
			devKey := make([]byte, 32)
			for i := range devKey {
				devKey[i] = byte(i + 1)
			}
			return map[byte][]byte{1: devKey}, 1, nil
		}
		return nil, 0, fmt.Errorf("ENCRYPTION_KEYS is required in production")
	}

	keys := make(map[byte][]byte)
	var maxVer byte
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		verStr, hexKey, ok := strings.Cut(entry, ":")
		if !ok {
			return nil, 0, fmt.Errorf("expected version:hex format")
		}
		verInt, err := strconv.Atoi(strings.TrimSpace(verStr))
		if err != nil || verInt < 1 || verInt > 255 {
			return nil, 0, fmt.Errorf("key version must be 1..255")
		}
		keyBytes, err := hex.DecodeString(strings.TrimSpace(hexKey))
		if err != nil || len(keyBytes) != 32 {
			return nil, 0, fmt.Errorf("key version %d must be 32 bytes (64 hex chars)", verInt)
		}
		ver := byte(verInt)
		keys[ver] = keyBytes
		if ver > maxVer {
			maxVer = ver
		}
	}
	if len(keys) == 0 {
		return nil, 0, fmt.Errorf("no valid encryption keys found")
	}
	return keys, maxVer, nil
}
