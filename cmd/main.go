package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	// Assuming the project structure is now clean (using full paths for clarity)
	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/router" // <-- New Router Package
	"github.com/4512028/auth-service/utils"
	zlog "github.com/rs/zerolog/log"
)

func main() {
	// -----------------------------------------------------------------
	// 0. INITIALIZE STRUCTURED LOGGER 🚀
	// -----------------------------------------------------------------
	utils.SetupZerolog() // Call the setup function from the utils package

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Databases
	database.ConnectDB(cfg)
	database.InitRedis(cfg)

	// 3. Run Migrations
	if err := database.RunMigrations(); err != nil {
		zlog.Fatal().Err(err).Msg("Database migration failed")
	}
	zlog.Info().Msg("Database migrations successful")

	// 4. Setup HTTP Router
	r := router.SetupRouter(cfg)
	zlog.Info().Msg("Router setup complete")

	// 5. Start the Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	serverAddr := fmt.Sprintf(":%s", port)

	zlog.Info().Str("address", serverAddr).Msg("Server starting")

	// Configure and start the HTTP server
	srv := &http.Server{
		Handler:      r,
		Addr:         serverAddr,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		zlog.Fatal().Err(err).Msg("Server failed to start")
	}
}
