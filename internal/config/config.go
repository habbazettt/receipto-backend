package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port                string
	DatabaseDSN         string
	MinioEndpoint       string
	MinioAccessKey      string
	MinioSecretKey      string
	MinioBucket         string
	OCRServiceURL       string
	JWTSecret           string
	RateLimitEnabled    bool
	RateLimitRequests   int
	RateLimitWindowSecs int
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:          getenv("PORT", "8080"),
		DatabaseDSN:   os.Getenv("DATABASE_DSN"),
		MinioEndpoint: getenv("MINIO_ENDPOINT", "localhost:9000"),
		MinioBucket:   getenv("MINIO_BUCKET", "receipts"),
		OCRServiceURL: getenv("OCR_SERVICE_URL", "http://paddleocr:8866"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
	}

	cfg.MinioAccessKey = os.Getenv("MINIO_ACCESS_KEY")
	cfg.MinioSecretKey = os.Getenv("MINIO_SECRET_KEY")

	if cfg.DatabaseDSN == "" {
		return nil, errors.New("DATABASE_DSN is required but not set")
	}
	if cfg.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET is required but not set")
	}
	if cfg.MinioAccessKey == "" || cfg.MinioSecretKey == "" {
		return nil, errors.New("MINIO_ACCESS_KEY and MINIO_SECRET_KEY are required but not set")
	}

	cfg.RateLimitEnabled = parseBoolDefault(getenv("RATE_LIMIT_ENABLED", "false"))
	cfg.RateLimitRequests = parseIntDefault(getenv("RATE_LIMIT_GLOBAL_REQUESTS", "100"))
	cfg.RateLimitWindowSecs = parseIntDefault(getenv("RATE_LIMIT_WINDOW_SECONDS", "60"))

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBoolDefault(val string) bool {
	b, err := strconv.ParseBool(val)
	if err != nil {
		return false
	}
	return b
}

func parseIntDefault(val string) int {
	i, err := strconv.Atoi(val)
	if err != nil {
		return 0
	}
	return i
}
