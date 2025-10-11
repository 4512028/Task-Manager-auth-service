package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	DatabaseURL   string
	JWTSecret     string
	RedisAddress  string
	RedisPassword string
	RedisDB       int
	Port          string
}

// LoadConfig reads the .env file and populates the Config struct
func LoadConfig() Config {
	// 1. Load the .env file
	err := godotenv.Load(".env")
	if err != nil {
		// Log a warning if .env isn't found, but allow reading from the actual environment
		log.Println("Warning: Could not load .env file. Reading from system environment.")
	}
	rdb, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	// 2. Read values from the environment (either system or loaded from .env)
	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		RedisAddress:  os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       rdb,
		Port:          os.Getenv("PORT"),
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("Error: DATABASE_URL environment variable is not set.")
	}

	return cfg
}
