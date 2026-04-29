package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	APIBind          string
	ProxyBind        string
	MaxBodyBytes     int64
	EventQueueSize   int
	StoragePath      string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	UpstreamTimeout  time.Duration
	EnableTLSDecrypt bool
	MaskHeaders      []string
}

func Load() Config {
	return Config{
		APIBind:          getEnv("BEEHIVE_API_BIND", ":18080"),
		ProxyBind:        getEnv("BEEHIVE_PROXY_BIND", "127.0.0.1:18081"),
		MaxBodyBytes:     getEnvInt64("BEEHIVE_MAX_BODY_BYTES", 1<<20),
		EventQueueSize:   getEnvInt("BEEHIVE_EVENT_QUEUE_SIZE", 8192),
		StoragePath:      getEnv("BEEHIVE_STORAGE_PATH", "./beehive.db"),
		ReadTimeout:      getEnvDuration("BEEHIVE_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:     getEnvDuration("BEEHIVE_WRITE_TIMEOUT", 15*time.Second),
		UpstreamTimeout:  getEnvDuration("BEEHIVE_UPSTREAM_TIMEOUT", 20*time.Second),
		EnableTLSDecrypt: getEnvBool("BEEHIVE_ENABLE_TLS_DECRYPT", true),
		MaskHeaders:      splitCSV(getEnv("BEEHIVE_MASK_HEADERS", "authorization,cookie,set-cookie")),
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func splitCSV(v string) []string {
	if v == "" {
		return nil
	}
	items := strings.Split(v, ",")
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, strings.ToLower(trimmed))
		}
	}
	return out
}
