package config

import (
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// AppConfig holds runtime settings read from the environment.
type AppConfig struct {
	Name             string
	Env              string
	Port             string
	JWTSecret        string
	JWTTTL           time.Duration
	PasswordResetTTL time.Duration
	// The three browser apps, each a comma-separated list of URLs (the first one is
	// the app's own address, used in links; the rest are extra domains it is also
	// served from). CORS lets each app call only its own routes:
	//   CRM_URL               staff console: every route except the two below
	//   CLIENT_DASHBOARD_URL  client portal: /api/client/...
	//   INVITE_FORM_URL       candidate form: /api/public/invites/...; invite links are <first URL>/v/<token>
	// In local env any http://localhost:<port> origin is allowed everywhere as well.
	CRM             Frontend
	ClientDashboard Frontend
	InviteForm      Frontend
	// Key for values stored encrypted, such as PCC portal passwords (DATA_ENCRYPTION_KEY).
	// Falls back to JWT_SECRET; set it separately so rotating JWT_SECRET doesn't lock those values.
	DataEncryptionKey string
	// Folder for files sent to POST /api/uploads (UPLOAD_DIR).
	UploadDir string
	// Largest upload in megabytes (UPLOAD_MAX_MB).
	UploadMaxMB int
	// How long an invite link works (INVITE_TTL_DAYS).
	InviteTTL time.Duration
}

func LoadApp() AppConfig {
	cfg := AppConfig{
		Name:              getEnv("APP_NAME", "BGV"),
		Env:               getEnv("APP_ENV", "local"),
		Port:              getEnv("APP_PORT", "8080"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		JWTTTL:            time.Duration(getEnvInt("JWT_TTL_MINUTES", 60)) * time.Minute,
		PasswordResetTTL:  time.Duration(getEnvInt("PASSWORD_RESET_TTL_MINUTES", 60)) * time.Minute,
		DataEncryptionKey: os.Getenv("DATA_ENCRYPTION_KEY"),
		UploadDir:         getEnv("UPLOAD_DIR", "storage/uploads"),
		UploadMaxMB:       getEnvInt("UPLOAD_MAX_MB", 10),
		InviteTTL:         time.Duration(getEnvInt("INVITE_TTL_DAYS", 14)) * 24 * time.Hour,
	}
	// The old names (CORS_ALLOWED_ORIGINS, CLIENT_PORTAL_URL, FORM_BASE_URL) are
	// still read when the new ones are not set, so a deployment keeps working.
	cfg.CRM = loadFrontend("CRM_URL", "http://localhost:4200", "CORS_ALLOWED_ORIGINS")
	cfg.ClientDashboard = loadFrontend("CLIENT_DASHBOARD_URL", "http://localhost:4300", "CLIENT_PORTAL_URL", "CLIENT_CORS_ORIGINS")
	cfg.InviteForm = loadFrontend("INVITE_FORM_URL", "http://localhost:4200", "FORM_BASE_URL", "FORM_CORS_ORIGINS")

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET is required and must be at least 32 characters")
	}
	if cfg.DataEncryptionKey == "" {
		if cfg.Env != "local" {
			log.Print("DATA_ENCRYPTION_KEY is not set: encrypting stored secrets with JWT_SECRET. Set it before rotating JWT_SECRET.")
		}
		cfg.DataEncryptionKey = cfg.JWTSecret
	}

	return cfg
}

func (c AppConfig) IsLocal() bool {
	return c.Env == "local"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Fatalf("%s must be a positive integer", key)
	}
	return n
}

// Frontend is one browser app: URL is its own address (links point there) and
// Origins every scheme://host[:port] it is served from (CORS allows those).
type Frontend struct {
	URL     string
	Origins []string
}

// loadFrontend reads a comma-separated list of URLs from key, or from the first
// legacy key that is set, or uses fallback. Spaces, quotes and trailing slashes
// are ignored; an entry that is not an http(s) URL stops the server, so a typo
// can't silently block an app.
func loadFrontend(key, fallback string, legacy ...string) Frontend {
	name, raw := key, os.Getenv(key)
	for _, k := range legacy {
		if raw != "" {
			break
		}
		if v := os.Getenv(k); v != "" {
			name, raw = k, v
			log.Printf("%s is not set: using %s. Rename it to %s.", key, k, key)
		}
	}
	if raw == "" {
		raw = fallback
	}

	var f Frontend
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		entry := strings.TrimRight(strings.Trim(strings.TrimSpace(part), `"'`), "/")
		if entry == "" {
			continue
		}
		u, err := url.Parse(entry)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			log.Fatalf("%s: %q is not a URL like https://app.example.com", name, entry)
		}
		if f.URL == "" {
			f.URL = entry
		}
		origin := strings.ToLower(u.Scheme + "://" + u.Host)
		if !seen[origin] {
			seen[origin] = true
			f.Origins = append(f.Origins, origin)
		}
	}
	if f.URL == "" {
		log.Fatalf("%s is empty", name)
	}
	return f
}
