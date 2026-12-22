// Package config reads settings from environment variables.
package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env              string // "dev" or "prod"
	HTTPAddr         string
	DatabaseURL      string
	DBMaxConns       int32
	PublicBaseURL    string // public site origin, used for CDN purges
	CloudflareZoneID string
	CloudflareToken  string
	LogLevel         slog.Level

	// Media (F3): files go to S3Bucket when set, otherwise under MediaDir.
	MediaDir    string
	S3Endpoint  string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	FFmpeg      string
	FFprobe     string

	// Backups and exports (F24, F25) are written under DataDir.
	DataDir   string
	PgDump    string
	PgRestore string
}

func Load() (Config, error) {
	c := Config{
		Env:              get("APP_ENV", "dev"),
		HTTPAddr:         get("HTTP_ADDR", ":8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		PublicBaseURL:    strings.TrimRight(get("PUBLIC_BASE_URL", "http://localhost:5173"), "/"),
		CloudflareZoneID: os.Getenv("CLOUDFLARE_ZONE_ID"),
		CloudflareToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
		MediaDir:         get("MEDIA_DIR", "data/media"),
		S3Endpoint:       os.Getenv("S3_ENDPOINT"),
		S3Bucket:         os.Getenv("S3_BUCKET"),
		S3AccessKey:      os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:      os.Getenv("S3_SECRET_KEY"),
		FFmpeg:           get("FFMPEG", "ffmpeg"),
		FFprobe:          get("FFPROBE", "ffprobe"),
		DataDir:          get("DATA_DIR", "data"),
		PgDump:           get("PG_DUMP", "pg_dump"),
		PgRestore:        get("PG_RESTORE", "pg_restore"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}

	maxConns, err := strconv.Atoi(get("DB_MAX_CONNS", "20"))
	if err != nil || maxConns < 1 {
		return c, errors.New("DB_MAX_CONNS must be a positive integer")
	}
	c.DBMaxConns = int32(maxConns)

	if err := c.LogLevel.UnmarshalText([]byte(get("LOG_LEVEL", "info"))); err != nil {
		return c, errors.New("LOG_LEVEL must be debug, info, warn or error")
	}
	return c, nil
}

func (c Config) IsProd() bool { return c.Env == "prod" }

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
