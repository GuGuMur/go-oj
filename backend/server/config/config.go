package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port             string
	DBPath           string
	AppEnv           string
	JWTSecret        string
	JWTExpire        int
	CorsAllowOrigins []string
}

func Load() Config {
	return Config{
		Port:             getEnv("PORT", "8101"),
		DBPath:           getEnv("SQLITE_PATH", "data/gooj.db"),
		AppEnv:           getEnv("APP_ENV", "dev"),
		JWTSecret:        getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		JWTExpire:        getEnvInt("JWT_EXPIRE", 24*3600),
		CorsAllowOrigins: splitEnvList(getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173")),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if value, err := strconv.Atoi(v); err == nil {
			return value
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		value, err := strconv.ParseBool(v)
		if err == nil {
			return value
		}
	}
	return fallback
}

func splitEnvList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}
