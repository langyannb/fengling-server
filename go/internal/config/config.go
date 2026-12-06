// Package config loads server settings from environment variables only.
package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the complete runtime configuration. Nothing here reads a file:
// every value comes from an environment variable, so no secret is stored in git.
type Config struct {
	Addr        string // HTTP listen address, e.g. ":8080"
	Store       string // "memory" or "mysql"
	DSN         string // go-sql-driver/mysql DSN, required when Store=mysql
	LogLevel    string // debug|info|warn|error
	WSURL       string // advertised WebSocket endpoint for the deprecated stream action
	NotifyURL   string // ws gateway /internal/publish URL
	NotifyToken string // shared secret for /internal/publish

	CORSOrigins        []string // empty means no CORS headers at all
	RateLimitPerMinute int      // 0 disables the limiter
	ClientIPHeader     string   // nginx sets X-Real-IP; empty falls back to RemoteAddr
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string

	S3Endpoint  string
	S3Bucket    string
	S3Region    string
	S3AccessKey string
	S3SecretKey string
	S3PublicURL string
}

// Load reads the environment once at startup.
func Load() (*Config, error) {
	c := &Config{
		Addr:               env("FENGLING_ADDR", ":8080"),
		Store:              strings.ToLower(env("FENGLING_STORE", "memory")),
		DSN:                os.Getenv("FENGLING_DB_DSN"),
		LogLevel:           strings.ToLower(env("FENGLING_LOG_LEVEL", "info")),
		WSURL:              env("FENGLING_WS_URL", "ws://127.0.0.1:9101/ws"),
		NotifyURL:          os.Getenv("FENGLING_WS_NOTIFY_URL"),
		NotifyToken:        os.Getenv("FENGLING_WS_NOTIFY_TOKEN"),
		CORSOrigins:        splitList(os.Getenv("FENGLING_CORS_ORIGINS")),
		RateLimitPerMinute: envInt("FENGLING_RATE_LIMIT_PER_MINUTE", 240),
		ClientIPHeader:     env("FENGLING_CLIENT_IP_HEADER", "X-Real-IP"),
		ReadTimeout:        30 * time.Second,
		WriteTimeout:       60 * time.Second,
		SMTPHost:           os.Getenv("FENGLING_SMTP_HOST"),
		SMTPPort:           envInt("FENGLING_SMTP_PORT", 587),
		SMTPUser:           os.Getenv("FENGLING_SMTP_USER"),
		SMTPPass:           os.Getenv("FENGLING_SMTP_PASS"),
		SMTPFrom:           os.Getenv("FENGLING_SMTP_FROM"),
		S3Endpoint:         env("FENGLING_S3_ENDPOINT", os.Getenv("S3_ENDPOINT")),
		S3Bucket:           env("FENGLING_S3_BUCKET", os.Getenv("S3_BUCKET")),
		S3Region:           env("FENGLING_S3_REGION", os.Getenv("S3_REGION")),
		S3AccessKey:        env("FENGLING_S3_ACCESS_KEY", os.Getenv("S3_ACCESS_KEY")),
		S3SecretKey:        env("FENGLING_S3_SECRET_KEY", os.Getenv("S3_SECRET_KEY")),
		S3PublicURL:        env("FENGLING_S3_PUBLIC_URL", os.Getenv("S3_PUBLIC_URL")),
	}
	switch c.Store {
	case "memory":
	case "mysql":
		if c.DSN == "" {
			return nil, errors.New("FENGLING_DB_DSN is required when FENGLING_STORE=mysql")
		}
	default:
		return nil, errors.New("FENGLING_STORE must be memory or mysql")
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
