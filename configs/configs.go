package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	DatabaseURL string
	JWTSecret   string
}

// LoadConfig reads the .env file and populates the Config struct
func LoadConfig() Config {
	// 1. Load the .env file
	err := godotenv.Load("../.env")
	if err != nil {
		// Log a warning if .env isn't found, but allow reading from the actual environment
		log.Println("Warning: Could not load .env file. Reading from system environment.")
	}

	// 2. Read values from the environment (either system or loaded from .env)
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("Error: DATABASE_URL environment variable is not set.")
	}

	return cfg
}
