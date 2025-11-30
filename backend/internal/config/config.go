package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	FrontendURL string
	RedisURL    string
}

// LoadConfig loads configuration from environment variables or uses defaults
func LoadConfig() (*Config, error) {
	godotenv.Load()
	return &Config{
		Port:        getEnvOrDefault("PORT", "8080"),
		DatabaseURL: getEnvOrDefault("DATABASE_URL", "host=localhost user=megacoinche password=secret dbname=megacoinche port=5432 sslmode=disable"),
		JWTSecret:   getEnvOrDefault("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		FrontendURL: getEnvOrDefault("FRONTEND_URL", "http://localhost:3000"),
		RedisURL:    getEnvOrDefault("REDIS_URL", "localhost:6379"),
	}, nil
}

// getEnvOrDefault returns the environment variable value or the default value if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
