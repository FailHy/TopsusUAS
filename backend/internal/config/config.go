package config

import (
	"log/slog"
	"os"
	"strconv"
)

// Config holds all configuration loaded from environment variables.
type Config struct {
	ServerPort      string
	RabbitMQURL     string
	RabbitMQMgmtURL string // Management HTTP API, e.g. http://guest:guest@rabbitmq:15672
	RedisURL        string
	RedisPass       string
	RedisDB         int
	StaticDir       string
	LogLevel        string
	AppEnv          string
}

// Load reads configuration from environment variables.
// All values fall back to safe defaults when unset.
func Load() *Config {
	return &Config{
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		RabbitMQURL:     getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitMQMgmtURL: getEnv("RABBITMQ_MANAGEMENT_URL", ""),
		RedisURL:        getEnv("REDIS_URL", "localhost:6379"),
		RedisPass:       getEnv("REDIS_PASSWORD", ""),
		RedisDB:         getEnvInt("REDIS_DB", 0),
		StaticDir:       getEnv("STATIC_DIR", "../frontend"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		AppEnv:          getEnv("APP_ENV", "development"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		slog.Warn("invalid integer env var, using default",
			"key", key, "value", v, "default", defaultVal)
		return defaultVal
	}
	return n
}
