package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	E621APIKey     string
	UserAgent      string
	DatabasePath   string
	ImageStorePath string
	RateLimit      int // requests per second
}

// Load loads configuration from environment and sets defaults
func Load() (*Config, error) {
	// Try to load .env file if it exists
	_ = godotenv.Load()

	apiKey := os.Getenv("E621API")
	if apiKey == "" {
		return nil, fmt.Errorf("E621API environment variable is required")
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current directory: %w", err)
	}

	cfg := &Config{
		E621APIKey:     apiKey,
		UserAgent:      "e621-locator/1.0 (by your_e621_username)", // TODO: Make this configurable
		DatabasePath:   filepath.Join(cwd, ".e621search.sql"),
		ImageStorePath: filepath.Join(cwd, ".e621search"),
		RateLimit:      1, // 1 request per second to be safe
	}

	return cfg, nil
}
