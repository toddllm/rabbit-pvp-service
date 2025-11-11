package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port      int
	RedisAddr string
	NATSUrl   string
}

func Load() *Config {
	return &Config{
		Port:      getEnvAsInt("PORT", 8009),
		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),
		NATSUrl:   getEnv("NATS_URL", "nats://localhost:4222"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvAsInt(key string, def int) int {
	if v := getEnv(key, ""); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
