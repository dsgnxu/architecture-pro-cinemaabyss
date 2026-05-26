package config

import (
	"os"
	"strings"
)

type Config struct {
	Port          string
	KafkaBrokers  []string
	ConsumerGroup string
}

func Load() Config {
	brokers := strings.Split(envOrDefault("KAFKA_BROKERS", "localhost:9092"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	return Config{
		Port:          envOrDefault("PORT", "8082"),
		KafkaBrokers:  brokers,
		ConsumerGroup: envOrDefault("KAFKA_CONSUMER_GROUP", "events-service"),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
