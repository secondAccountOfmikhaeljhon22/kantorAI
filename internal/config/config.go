// Package config memuat konfigurasi aplikasi dari environment variable.
package config

import (
	"os"
	"time"
)

// Config menyimpan seluruh konfigurasi aplikasi.
type Config struct {
	AppName            string
	AppVersion         string
	AppEnv             string
	HTTPPort           string
	HealthCheckTimeout time.Duration
	ShutdownTimeout    time.Duration
}

// Load membaca env var, dengan nilai default jika kosong.
func Load() Config {
	return Config{
		AppName:            getEnv("APP_NAME", "kantorAI"),
		AppVersion:         getEnv("APP_VERSION", "0.1.0"),
		AppEnv:             getEnv("APP_ENV", "development"),
		HTTPPort:           getEnv("HTTP_PORT", "8080"),
		HealthCheckTimeout: getDuration("HEALTH_CHECK_TIMEOUT", 3*time.Second),
		ShutdownTimeout:    getDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
