package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// Assuming the project structure is now clean (using full paths for clarity)
	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/contextkey"
	"github.com/4512028/auth-service/internal/router" // <-- New Router Package

	"github.com/joho/godotenv"
)

func main() {
	// Ensure .env is loaded first if you're not using a LoadConfig that handles it
	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found or failed to load. Using system environment variables.")
	}

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Databases
	database.ConnectDB(cfg) // PostgreSQL
	database.InitRedis()    // Redis

	// 3. Run Migrations
	if err := database.RunMigrations(database.DB); err != nil {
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

// NOTE: The handler functions (GetUserProfileHandler, GetAdminProductsHandler)
// must be moved from this file into internal/handler/auth_handler.go
// or a similar handler file, as they no longer belong in main.go.

// ---------------------------------------------------------------------
// EXAMPLE PROTECTED HANDLERS
// ---------------------------------------------------------------------

// GetUserProfileHandler is an example of a route that requires authentication.
func GetUserProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the user ID from the context set by the AuthMiddleware
	userID := r.Context().Value(contextkey.UserIDKey).(string)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Welcome to your protected profile!",
		"user_id": userID,
	})
}

// GetAdminProductsHandler is an example of a route that requires the 'admin' role.
func GetAdminProductsHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the user ID from the context (optional, but shows who accessed the endpoint)
	userID := r.Context().Value(contextkey.UserIDKey).(string)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":             "Access granted. Administrator dashboard content.",
		"accessed_by_user_id": userID,
	})
}
