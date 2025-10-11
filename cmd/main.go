package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// Assuming the project structure is now clean (using full paths for clarity)
	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/router" // <-- New Router Package
)

func main() {

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Databases
	database.ConnectDB(cfg) // PostgreSQL
	database.InitRedis(cfg) // Redis

	// 3. Run Migrations
	if err := database.RunMigrations(); err != nil {
		log.Fatalf("FATAL: Database migration failed: %v", err)
	}

	// 4. Setup HTTP Router (Delegated to internal/router package)
	// The router package now handles all dependency injection and route definition.
	r := router.SetupRouter(cfg)

	// 5. Start the Server
	// Use environment variable PORT or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	serverAddr := fmt.Sprintf(":%s", port)

	log.Printf("Server starting on http://localhost%s", serverAddr)

	// Configure and start the HTTP server
	srv := &http.Server{
		Handler:      r,
		Addr:         serverAddr,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("FATAL: Server failed to start: %v", err)
	}
}
