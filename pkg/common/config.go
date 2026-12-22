package common

import (
	"os"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	LogLevel             string
	PriceRefreshInterval time.Duration
}

var (
	config     Config
	configOnce sync.Once
)

func GetConfig() Config {
	configOnce.Do(func() {
		config = Config{
			Port:                 getEnv("PORT", "8080"),
			DatabaseURL:          getEnv("DATABASE_URL", "postgres://stocky:stocky@localhost:5434/assignment?sslmode=disable"),
			LogLevel:             getEnv("LOG_LEVEL", "info"),
			PriceRefreshInterval: getDuration("PRICE_REFRESH_INTERVAL", time.Hour),
		}
	})
	return config
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		logrus.WithField(key, value).Warn("invalid duration, using default")
		return fallback
	}
	return duration
}
