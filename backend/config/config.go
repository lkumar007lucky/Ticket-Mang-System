// Package config loads runtime configuration from environment variables (.env supported).
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Env            string
	Port           string
	DatabaseURL    string
	JWTSecret      string
	JWTExpiryHours int
	CORSOrigins    []string
	UploadDir      string
	MaxUploadMB    int
	SeedAdminEmail string
	SeedAdminPass  string
	SeedDemoData   bool
	LoginRateLimit int
}

func Load() (*Config, error) {
	_ = godotenv.Load() // optional; real env vars win

	c := &Config{
		Env:            get("APP_ENV", "development"),
		Port:           get("PORT", "8095"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpiryHours: getInt("JWT_EXPIRY_HOURS", 8),
		UploadDir:      get("UPLOAD_DIR", "./uploads"),
		MaxUploadMB:    getInt("MAX_UPLOAD_MB", 5),
		SeedAdminEmail: get("SEED_ADMIN_EMAIL", ""),
		SeedAdminPass:  os.Getenv("SEED_ADMIN_PASSWORD"),
		SeedDemoData:   get("SEED_DEMO_DATA", "false") == "true",
		LoginRateLimit: getInt("LOGIN_RATE_LIMIT", 10),
	}
	for _, o := range strings.Split(get("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if c.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 characters")
	}
	return c, nil
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}
