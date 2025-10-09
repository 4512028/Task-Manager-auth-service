package database

import (
	"fmt"
	"log"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB holds the GORM database connection instance
var DB *gorm.DB

// ConnectDB initializes and establishes the GORM connection
func ConnectDB(cfg config.Config) {
	var err error

	// The postgres driver can directly accept the full DSN/URL string
	DB, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})

	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	log.Println("Successfully connected to PostgreSQL database!")

	// Optional: Auto-migrate your models here
	// err = DB.AutoMigrate(&models.User{}, &models.Product{})
	// if err != nil {
	// 	log.Fatalf("Failed to migrate database schema: %v", err)
	// }
}

// Example logic in your main.go or a dedicated migration function
func RunMigrations(db *gorm.DB) error {
	// 1. Create the custom ENUM type in PostgreSQL
	// This command only runs if the type doesn't exist.
	err := db.Exec("DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'user_role') THEN CREATE TYPE user_role AS ENUM ('user', 'admin'); END IF; END$$;").Error
	if err != nil {
		return fmt.Errorf("failed to create user_role enum: %w", err)
	}

	// 2. AutoMigrate the User model
	// This will create the 'users' table if it doesn't exist, using the custom 'user_role' type.
	err = db.AutoMigrate(&model.User{})
	if err != nil {
		return fmt.Errorf("failed to auto migrate User model: %w", err)
	}

	fmt.Println("Database setup and migration successful.")
	return nil
}
