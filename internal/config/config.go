package config

import (
	"os"
)

type Config struct {
	HTTPAddr   string
	SQLitePath string
	JWTSecret  string
}

func getenv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func NewConfig() (*Config, error) {
	cfg := &Config{
		HTTPAddr:   getenv("HTTP_ADDR", ":8080"),
		SQLitePath: getenv("SQLITE_PATH", "./data/sqlite.db"),
		JWTSecret:  getenv("JWT_SECRET", ""),
	}

	if cfg.JWTSecret == "" {
		// return nil, errors.New("JWT_SECRET is not set")
		cfg.JWTSecret = "change-me"
	}

	return cfg, nil
}
