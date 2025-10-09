package main

import (
	"log"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Connect to the Database
	database.ConnectDB(cfg)

	if err := database.RunMigrations(database.DB); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

}
