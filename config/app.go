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
	// Browser origins allowed to call the API (CORS_ALLOWED_ORIGINS, comma-separated).
	// In local env any http://localhost:<port> origin is allowed as well.
	CORSAllowedOrigins []string
	// Key for values stored encrypted, such as PCC portal passwords (DATA_ENCRYPTION_KEY).
	// Falls back to JWT_SECRET; set it separately so rotating JWT_SECRET doesn't lock those values.
	DataEncryptionKey string
	// Folder for files sent to POST /api/uploads (UPLOAD_DIR).
	UploadDir string
	// Largest upload in megabytes (UPLOAD_MAX_MB).
	UploadMaxMB int
	// Where the candidate form runs (FORM_BASE_URL); invite links are <FormBaseURL>/v/<token>.
	// Its origin is allowed by CORS too.
	FormBaseURL string
	// How long an invite link works (INVITE_TTL_DAYS).
	InviteTTL time.Duration
}

func LoadApp() AppConfig {
	cfg := AppConfig{
		Name:               getEnv("APP_NAME", "BGV"),
		Env:                getEnv("APP_ENV", "local"),
		Port:               getEnv("APP_PORT", "8080"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		JWTTTL:             time.Duration(getEnvInt("JWT_TTL_MINUTES", 60)) * time.Minute,
		PasswordResetTTL:   time.Duration(getEnvInt("PASSWORD_RESET_TTL_MINUTES", 60)) * time.Minute,
		CORSAllowedOrigins: strings.Split(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200"), ","),
		DataEncryptionKey:  os.Getenv("DATA_ENCRYPTION_KEY"),
		UploadDir:          getEnv("UPLOAD_DIR", "storage/uploads"),
		UploadMaxMB:        getEnvInt("UPLOAD_MAX_MB", 10),
		FormBaseURL:        strings.TrimRight(getEnv("FORM_BASE_URL", "http://localhost:4200"), "/"),
		InviteTTL:          time.Duration(getEnvInt("INVITE_TTL_DAYS", 14)) * 24 * time.Hour,
	}
	if u, err := url.Parse(cfg.FormBaseURL); err == nil && u.Scheme != "" && u.Host != "" {
		cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, u.Scheme+"://"+u.Host)
	}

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
