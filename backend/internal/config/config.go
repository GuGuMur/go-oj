package config

import "os"

type Config struct {
	Port        string
	DBPath      string
	AppEnv      string
	TokenHeader string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8101"),
		DBPath:      getEnv("SQLITE_PATH", "data/gooj.db"),
		AppEnv:      getEnv("APP_ENV", "dev"),
		TokenHeader: getEnv("TOKEN_HEADER", "Authorization"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
