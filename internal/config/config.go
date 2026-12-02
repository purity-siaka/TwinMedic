package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL  string
	JWTSecret    string
	AdminName    string
	AdminEmail   string
	AdminPass    string
	CookieSecure bool
	Port         string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		AdminName:    strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_NAME")),
		AdminEmail:   strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))),
		AdminPass:    os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
		CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
		Port:         os.Getenv("PORT"),
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if cfg.AdminName == "" || !strings.Contains(cfg.AdminEmail, "@") || len(cfg.AdminPass) < 12 || len(cfg.AdminPass) > 72 {
		return cfg, errors.New("BOOTSTRAP_ADMIN_NAME, a valid BOOTSTRAP_ADMIN_EMAIL and a BOOTSTRAP_ADMIN_PASSWORD of 12 to 72 bytes are required")
	}
	return cfg, nil
}
