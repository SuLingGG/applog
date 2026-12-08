// Package config 读取环境变量配置。
package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 是进程运行配置。
type Config struct {
	Listen       string
	DSN          string
	IngestToken  string
	AdminUser    string
	AdminPass    string
	JWTSecret    string
	TokenTTL     time.Duration
	WebDir       string
	ExportDir    string
	MaxBodyBytes int64

	RetentionFlowDays     int
	RetentionSnapshotDays int
	MaintenanceEvery      time.Duration
}

// Load 从环境变量读取配置，未设置的用开发默认值。
func Load() (Config, error) {
	c := Config{
		Listen:                env("APPLOG_LISTEN", ":8080"),
		DSN:                   env("APPLOG_DSN", "postgres://applog@127.0.0.1:5432/applog?sslmode=disable"),
		IngestToken:           os.Getenv("APPLOG_INGEST_TOKEN"),
		AdminUser:             env("APPLOG_ADMIN_USER", "admin"),
		AdminPass:             env("APPLOG_ADMIN_PASSWORD", "admin"),
		JWTSecret:             os.Getenv("APPLOG_JWT_SECRET"),
		WebDir:                env("APPLOG_WEB_DIR", "web/dist"),
		ExportDir:             env("APPLOG_EXPORT_DIR", "data/exports"),
		TokenTTL:              24 * time.Hour,
		MaxBodyBytes:          64 << 20,
		RetentionFlowDays:     30,
		RetentionSnapshotDays: 365,
		MaintenanceEvery:      time.Hour,
	}
	if v := os.Getenv("APPLOG_MAX_BODY_MB"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return c, fmt.Errorf("APPLOG_MAX_BODY_MB 非法: %q", v)
		}
		c.MaxBodyBytes = int64(n) << 20
	}
	if v := os.Getenv("APPLOG_RETENTION_FLOW_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return c, fmt.Errorf("APPLOG_RETENTION_FLOW_DAYS 非法: %q", v)
		}
		c.RetentionFlowDays = n
	}
	if v := os.Getenv("APPLOG_RETENTION_SNAPSHOT_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return c, fmt.Errorf("APPLOG_RETENTION_SNAPSHOT_DAYS 非法: %q", v)
		}
		c.RetentionSnapshotDays = n
	}
	if v := os.Getenv("APPLOG_TOKEN_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return c, fmt.Errorf("APPLOG_TOKEN_TTL 非法: %q", v)
		}
		c.TokenTTL = d
	}
	if c.JWTSecret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return c, err
		}
		c.JWTSecret = hex.EncodeToString(buf)
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
