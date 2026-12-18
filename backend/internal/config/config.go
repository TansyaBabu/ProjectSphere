// Package config reads settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds every deploy-time setting. See backend/.env.example.
type Config struct {
	Env                string
	Port               string
	DatabaseURL        string
	JWTSecret          string
	CORSOrigins        []string
	TrustedProxies     []string
	UploadDir          string
	LogLevel           string
	AutoMigrate        bool
	SuperAdminName     string
	SuperAdminEmail    string
	SuperAdminPassword string
	LoginAttempts      int
}

// Production reports whether the app runs in production mode.
func (c Config) Production() bool { return c.Env == "production" }

// Load reads and validates the configuration. Values in a local .env file are
// used for variables that the environment does not already set.
func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		Env:                get("APP_ENV", "development"),
		Port:               get("PORT", "8080"),
		DatabaseURL:        get("DATABASE_URL", ""),
		JWTSecret:          get("JWT_SECRET", ""),
		CORSOrigins:        list(get("CORS_ORIGINS", "http://localhost:4200")),
		TrustedProxies:     list(get("TRUSTED_PROXIES", "")),
		UploadDir:          get("UPLOAD_DIR", "./uploads"),
		LogLevel:           get("LOG_LEVEL", "info"),
		AutoMigrate:        get("AUTO_MIGRATE", "true") == "true",
		SuperAdminName:     get("SUPER_ADMIN_NAME", "Platform Admin"),
		SuperAdminEmail:    get("SUPER_ADMIN_EMAIL", ""),
		SuperAdminPassword: get("SUPER_ADMIN_PASSWORD", ""),
	}
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if len(c.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	if c.Production() && strings.Contains(strings.ToLower(c.JWTSecret), "change-me") {
		errs = append(errs, errors.New("JWT_SECRET still has the example value"))
	}
	n, err := strconv.Atoi(get("LOGIN_ATTEMPTS_PER_MINUTE", "10"))
	if err != nil || n < 1 {
		errs = append(errs, fmt.Errorf("LOGIN_ATTEMPTS_PER_MINUTE must be a positive number"))
	}
	c.LoginAttempts = n
	return c, errors.Join(errs...)
}

func get(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func list(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func loadDotEnv(path string) {
	body, err := os.ReadFile(path)
	if err != nil {
		return // the file is optional
	}
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		key = strings.TrimSpace(key)
		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
}
