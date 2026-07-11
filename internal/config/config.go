package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppPort   string
	DBDsn     string
	JWTSecret string
	JWTExpiry time.Duration
}

func Load() *Config {
	return &Config{
		AppPort:   getEnv("APP_PORT", "8080"),
		DBDsn:     getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5433/authdb?sslmode=disable"),
		JWTSecret: getEnv("JWT_SECRET", "dev-secret"),
		JWTExpiry: time.Duration(getEnvAsInt("JWT_EXPIRY_MINUTES", 60)) * time.Minute,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}