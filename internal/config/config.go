package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port string

	DatabaseDSN string

	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string

	OCRServiceURL string

	JWTSecret string

	RateLimitEnabled    bool
	RateLimitRequests   int
	RateLimitWindowSecs int
	EnableSwagger       bool

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:                getenv("PORT", "8080"),
		MinioEndpoint:       getenv("MINIO_ENDPOINT", "minio:9000"),
		MinioBucket:         getenv("MINIO_BUCKET", "receipts"),
		OCRServiceURL:       getenv("OCR_SERVICE_URL", "http://ocr-server:8866"),
		RateLimitEnabled:    parseBoolDefault(getenv("RATE_LIMIT_ENABLED", "false")),
		RateLimitRequests:   parseIntDefault(getenv("RATE_LIMIT_GLOBAL_REQUESTS", "100")),
		RateLimitWindowSecs: parseIntDefault(getenv("RATE_LIMIT_WINDOW_SECONDS", "60")),
	}

	cfg.DatabaseDSN = os.Getenv("DATABASE_DSN")
	if cfg.DatabaseDSN == "" {
		pUser := getenv("POSTGRES_USER", "receipto")
		pPass := os.Getenv("POSTGRES_PASSWORD")
		pHost := getenv("POSTGRES_HOST", "postgres")
		pPort := getenv("POSTGRES_PORT", "5432")
		pDB := getenv("POSTGRES_DB", "receipto")

		if pPass != "" {
			cfg.DatabaseDSN = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", pUser, pPass, pHost, pPort, pDB)
		}
	}

	cfg.MinioAccessKey = os.Getenv("MINIO_ACCESS_KEY")
	cfg.MinioSecretKey = os.Getenv("MINIO_SECRET_KEY")

	cfg.JWTSecret = os.Getenv("JWT_SECRET")

	cfg.EnableSwagger = parseBoolDefault(getenv("ENABLE_SWAGGER", "true"))

	cfg.GoogleClientID = os.Getenv("GOOGLE_CLIENT_ID")
	cfg.GoogleClientSecret = os.Getenv("GOOGLE_CLIENT_SECRET")
	cfg.GoogleRedirectURL = getenv("GOOGLE_OAUTH_REDIRECT_URL", "http://localhost:8080/api/v1/auth/oauth/google/callback")

	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" {
		return nil, errors.New("google oauth env vars missing")
	}

	missing := []string{}
	if cfg.DatabaseDSN == "" {
		missing = append(missing, "DATABASE_DSN or POSTGRES_PASSWORD")
	}
	if cfg.MinioAccessKey == "" {
		missing = append(missing, "MINIO_ACCESS_KEY")
	}
	if cfg.MinioSecretKey == "" {
		missing = append(missing, "MINIO_SECRET_KEY")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(missing) > 0 {
		return nil, errors.New("missing required env vars: " + strings.Join(missing, ", "))
	}

	return cfg, nil
}

func (c *Config) IsMinioSecure() bool {
	u := c.MinioEndpoint
	if strings.HasPrefix(u, "https://") {
		return true
	}
	return false
}

func (c *Config) MinioHost() string {
	e := c.MinioEndpoint
	if strings.HasPrefix(e, "http://") || strings.HasPrefix(e, "https://") {
		u, err := url.Parse(e)
		if err == nil {
			return u.Host
		}
	}
	return e
}

func (c *Config) Masked() string {
	maskedKey := "<redacted>"
	return fmt.Sprintf(
		"Port=%s DatabaseDSN=%s Minio=%s MinioBucket=%s MinioAccessKey=%s JWTSecret=%s OCRServiceURL=%s RateLimitEnabled=%v RateLimitRequests=%d RateLimitWindowSecs=%d",
		c.Port,
		maskDSN(c.DatabaseDSN),
		c.MinioEndpoint,
		c.MinioBucket,
		maskedKey,
		maskedKey,
		c.OCRServiceURL,
		c.RateLimitEnabled,
		c.RateLimitRequests,
		c.RateLimitWindowSecs,
	)
}

func maskDSN(dsn string) string {
	if dsn == "" {
		return ""
	}
	if idx := strings.Index(dsn, "://"); idx != -1 {
		rest := dsn[idx+3:]
		if at := strings.Index(rest, "@"); at != -1 {
			creds := rest[:at] // user:pass
			if colon := strings.Index(creds, ":"); colon != -1 {
				user := creds[:colon]
				return dsn[:idx+3] + user + ":<redacted>@" + rest[at+1:]
			}
		}
	}
	return "<redacted>"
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
