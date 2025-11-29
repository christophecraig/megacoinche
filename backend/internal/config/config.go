package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	RedisURL    string
	FrontendURL string
}

// LoadConfig loads the configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("No .env file found, using system environment variables")
	}

	config := &Config{
		Port:        getEnvOrDefault("PORT", "8080"),
		DatabaseURL: getEnvOrDefault("DATABASE_URL", "postgresql://megacoinche:secret@localhost:5432/megacoinche"),
		JWTSecret:   getEnvOrDefault("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		RedisURL:    getEnvOrDefault("REDIS_URL", "localhost:6379"),
		FrontendURL: getEnvOrDefault("FRONTEND_URL", "http://localhost:3000"),
	}

	return config, nil
}

// getEnvOrDefault returns the environment variable value or the default value if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
