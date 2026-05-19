package config

import (
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/cinemaabyss/microservices/proxy/internal/domain"
)

type Config struct {
	Port       string
	Monolith   *url.URL
	Movies     *url.URL
	Events     *url.URL
	Migration  domain.MoviesMigrationPolicy
}

func Load() (Config, error) {
	monolith, err := parseURL("MONOLITH_URL", "http://localhost:8080")
	if err != nil {
		return Config{}, err
	}

	movies, err := parseURL("MOVIES_SERVICE_URL", "http://localhost:8081")
	if err != nil {
		return Config{}, err
	}

	events, err := parseURL("EVENTS_SERVICE_URL", "http://localhost:8082")
	if err != nil {
		return Config{}, err
	}

	percent, err := strconv.Atoi(envOrDefault("MOVIES_MIGRATION_PERCENT", "0"))
	if err != nil {
		return Config{}, err
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	return Config{
		Port:     envOrDefault("PORT", "8000"),
		Monolith: monolith,
		Movies:   movies,
		Events:   events,
		Migration: domain.MoviesMigrationPolicy{
			GradualMigration: strings.EqualFold(os.Getenv("GRADUAL_MIGRATION"), "true"),
			Percent:          percent,
		},
	}, nil
}

func parseURL(key, fallback string) (*url.URL, error) {
	return url.Parse(envOrDefault(key, fallback))
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
