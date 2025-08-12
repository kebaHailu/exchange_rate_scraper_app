package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	DatabaseURL    string
	ExternalAPIURL string
	ServerPort     string
	CacheDuration  time.Duration
	APITimeout     time.Duration
}

// New creates a new Config instance with values from environment variables
func New() *Config {
	cacheDurationStr := getEnv("CACHE_DURATION_MINUTES", "60")
	cacheDurationMinutes, err := strconv.Atoi(cacheDurationStr)
	if err != nil {
		cacheDurationMinutes = 60 // Default to 60 minutes
	}
	
	apiTimeoutStr := getEnv("API_TIMEOUT_SECONDS", "60")
	apiTimeoutSeconds, err := strconv.Atoi(apiTimeoutStr)
	if err != nil {
		apiTimeoutSeconds = 60 // Default to 60 seconds
	}
	
	return &Config{
		DatabaseURL:    getEnv("DATABASE_URL", "sqlite.db"),
		ExternalAPIURL: getEnv("EXTERNAL_API_URL", "https://combanketh.et/cbeapi/daily-exchange-rates?_limit=1&_sort=Date%3ADESC&csrt=9779594423328154562"),
		ServerPort:     getEnv("PORT", "8080"),
		CacheDuration:  time.Duration(cacheDurationMinutes) * time.Minute,
		APITimeout:     time.Duration(apiTimeoutSeconds) * time.Second,
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
} 