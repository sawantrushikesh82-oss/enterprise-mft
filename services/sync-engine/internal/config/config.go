package config

import "os"

type Config struct {
	AppEnv           string
	LogLevel         string
	DatabaseURL      string
	ExternalSFTPHost string
	ExternalSFTPPort string
	InternalSFTPHost string
	InternalSFTPPort string
	MetricsAddr      string
}

func Load() Config {
	return Config{
		AppEnv:           getEnv("APP_ENV", "local"),
		LogLevel:         getEnv("LOG_LEVEL", "INFO"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		ExternalSFTPHost: getEnv("EXTERNAL_SFTP_HOST", "external-sftp"),
		ExternalSFTPPort: getEnv("EXTERNAL_SFTP_PORT", "22"),
		InternalSFTPHost: getEnv("INTERNAL_SFTP_HOST", "internal-sftp"),
		InternalSFTPPort: getEnv("INTERNAL_SFTP_PORT", "22"),
		MetricsAddr:      getEnv("METRICS_ADDR", ":9090"),
	}
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
