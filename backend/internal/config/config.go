package config

import (
	"fmt"
	"os"
)

// Config holds all configuration for the application.
type Config struct {
	// Server settings
	Port       string
	CORSOrigin string
	LogLevel   string

	// API Keys
	GeminiAPIKey string
	AlchemyAPIKey string

	// Ethereum
	AlchemyRPCURL string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		CORSOrigin: getEnv("CORS_ORIGIN", "*"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),

		GeminiAPIKey:  os.Getenv("GEMINI_API_KEY"),
		AlchemyAPIKey: os.Getenv("ALCHEMY_API_KEY"),
	}

	// Build RPC URL from API key if full URL not provided
	cfg.AlchemyRPCURL = os.Getenv("ALCHEMY_RPC_URL")
	if cfg.AlchemyRPCURL == "" && cfg.AlchemyAPIKey != "" {
		cfg.AlchemyRPCURL = "https://eth-sepolia.g.alchemy.com/v2/" + cfg.AlchemyAPIKey
	}

	// Validate required configuration
	if cfg.GeminiAPIKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is required")
	}
	if cfg.AlchemyRPCURL == "" {
		return nil, fmt.Errorf("ALCHEMY_API_KEY or ALCHEMY_RPC_URL is required")
	}

	return cfg, nil
}

// getEnv returns the value of an environment variable or a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
