package config

import (
	"log"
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
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET is required and must be at least 32 characters")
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
