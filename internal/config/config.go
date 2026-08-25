package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr     string
	FIXAddr      string
	GRPCAddr     string
	Environment  string
	AuthToken    string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxMessage   int
}

func Load() Config {
	c := Config{HTTPAddr: env("HTTP_ADDR", ":8093"), FIXAddr: env("FIX_ADDR", ":9878"), GRPCAddr: env("GRPC_ADDR", ":9093"), Environment: env("APP_ENV", "development"), AuthToken: os.Getenv("AUTH_TOKEN"), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, MaxMessage: 65536}
	if v := os.Getenv("MAX_FIX_MESSAGE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 1024 {
			c.MaxMessage = n
		}
	}
	return c
}

func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
