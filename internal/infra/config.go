package infra

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DatabaseURL        string
	RedisURL           string
	ServerPort         string
	ExpirationInterval time.Duration
	LogLevel           string
}

func LoadConfig() (*Config, error) {
	required := []string{"DATABASE_URL", "REDIS_URL", "SERVER_PORT", "EXPIRATION_INTERVAL"}
	for _, k := range required {
		if os.Getenv(k) == "" {
			return nil, fmt.Errorf("required environment variable %s is not set", k)
		}
	}

	interval, err := time.ParseDuration(os.Getenv("EXPIRATION_INTERVAL"))
	if err != nil {
		return nil, fmt.Errorf("invalid EXPIRATION_INTERVAL: %w", err)
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		RedisURL:           os.Getenv("REDIS_URL"),
		ServerPort:         os.Getenv("SERVER_PORT"),
		ExpirationInterval: interval,
		LogLevel:           os.Getenv("LOG_LEVEL"),
	}, nil
}
