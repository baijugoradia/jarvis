package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort         string
	MySQLDSN           string
	OllamaURL          string
	OllamaModel        string
	EncryptionKey      string
	AuditLogTable      string
	HTTPClientTimeout  time.Duration
	EnableIntegrations bool
}

func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}

	timeoutSeconds := getEnvInt("HTTP_CLIENT_TIMEOUT_SECONDS", 30)
	cfg := Config{
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		MySQLDSN:           os.Getenv("MYSQL_DSN"),
		OllamaURL:          getEnv("OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:        getEnv("OLLAMA_MODEL", "llama3.1"),
		EncryptionKey:      os.Getenv("ENCRYPTION_KEY"),
		AuditLogTable:      getEnv("AUDIT_LOG_TABLE", "audit_logs"),
		HTTPClientTimeout:  time.Duration(timeoutSeconds) * time.Second,
		EnableIntegrations: getEnv("ENABLE_INTEGRATIONS", "true") == "true",
	}

	if cfg.MySQLDSN == "" {
		return Config{}, fmt.Errorf("MYSQL_DSN is required")
	}
	if len(cfg.EncryptionKey) < 16 {
		return Config{}, fmt.Errorf("ENCRYPTION_KEY must be at least 16 characters")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		parsed, err := strconv.Atoi(value)
		if err == nil {
			return parsed
		}
	}
	return fallback
}
