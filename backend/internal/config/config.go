package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv         string
	AppPort        string
	DatabaseURL    string
	RedisURL       string
	JWTSecret      string
	JWTAccessTTL   time.Duration
	StoragePath    string
	FilesURLPrefix string // e.g. http://localhost:8080/files
	PublicWebURL   string // for calculator share links
	UploadMaxMB    int64
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtTTL := 24 * time.Hour
	if s := os.Getenv("JWT_ACCESS_TTL"); s != "" {
		if d, err := time.ParseDuration(s); err == nil {
			jwtTTL = d
		}
	}

	maxMB := int64(20)
	if s := os.Getenv("UPLOAD_MAX_MB"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			maxMB = n
		}
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	storage := os.Getenv("STORAGE_PATH")
	if storage == "" {
		storage = "./storage"
	}

	pub := os.Getenv("PUBLIC_WEB_URL")
	if pub == "" {
		pub = "http://localhost:5173"
	}

	cfg := &Config{
		AppEnv:         getenv("APP_ENV", "development"),
		AppPort:        port,
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		RedisURL:       getenv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTAccessTTL:   jwtTTL,
		StoragePath:    storage,
		FilesURLPrefix: getenv("FILES_URL_PREFIX", fmt.Sprintf("http://localhost:%s/files", port)),
		PublicWebURL:   pub,
		UploadMaxMB:    maxMB,
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" || len(cfg.JWTSecret) < 16 {
		return nil, fmt.Errorf("JWT_SECRET must be set and at least 16 chars")
	}

	return cfg, nil
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}
