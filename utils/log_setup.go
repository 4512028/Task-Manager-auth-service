package utils

import (
	"io"
	"log" // Standard Go log
	"os"
	"time"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log" // Global zerolog instance
)

// SetupZerolog configures the global zerolog logger for structured output.
func SetupZerolog() {
	// 1. Set global time format for consistency
	zerolog.TimeFieldFormat = time.RFC3339

	// 2. Determine the log output format (Console for development, JSON for production)
	var logWriter io.Writer = os.Stdout
	if os.Getenv("ENV") != "production" {
		// Use ConsoleWriter for local development
		// Output to Stderr is common practice for logging
		logWriter = zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339}
	}

	// 3. Set the global logger instance
	zlog.Logger = zerolog.New(logWriter).With().Timestamp().Logger()

	// 4. Redirect standard Go 'log' package output to Zerolog
	// This ensures any library using standard 'log' is also structured.
	log.SetFlags(0)
	log.SetOutput(zlog.Logger)

	zlog.Info().Msg("Structured logging initialized")
}
