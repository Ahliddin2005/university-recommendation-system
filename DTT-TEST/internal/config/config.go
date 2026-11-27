package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	LogLevel    string
	CorsOrigins []string
	DataDir     string
	AdminUser   string
	AdminPass   string
}

func Load() Config {
	loadEnvFiles()
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		CorsOrigins: splitCSV(getEnv("CORS_ORIGINS", "*")),
		DataDir:     getEnv("DATA_DIR", "data/runtime"),
		AdminUser:   getEnv("ADMIN_USER", "admin"),
		AdminPass:   getEnv("ADMIN_PASS", "admin123"),
	}
}

func loadEnvFiles() {
	files := []string{"cmd/.env", ".env"}
	for _, f := range files {
		envMap, err := godotenv.Read(f)
		if err != nil {
			continue
		}
		for k, v := range envMap {
			if os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}
