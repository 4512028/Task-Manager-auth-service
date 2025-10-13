package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// RequestIDKey is used to store the request ID in the context.
type RequestIDKey struct{}

// LoggerKey is used to store the zerolog logger in the context.
type LoggerKey struct{}

// LoggingMiddleware creates a middleware that logs request/response details and sets the logger in context.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Generate a unique Request ID
		requestID := uuid.New().String()

		// 2. Create a logger instance with the Request ID
		logger := log.With().
			Str("request_id", requestID).
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Logger()

		// 3. Store Request ID and Logger in the context
		ctx := context.WithValue(r.Context(), RequestIDKey{}, requestID)
		ctx = context.WithValue(ctx, LoggerKey{}, logger)
		r = r.WithContext(ctx)

		start := time.Now()

		// 4. Wrap ResponseWriter to capture status code (same logic as in metrics)
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// 5. Serve the next handler
		next.ServeHTTP(rw, r)

		// 6. Log the completion of the request
		logger.Info().
			Int("status", rw.statusCode).
			Dur("duration_ms", time.Since(start)).
			Msg("Request complete")
	})
}

// GetLogger extracts the zerolog logger from the request context.
func GetLogger(ctx context.Context) zerolog.Logger {
	if logger, ok := ctx.Value(LoggerKey{}).(zerolog.Logger); ok {
		return logger
	}
	// Return a default logger if not found (should not happen if middleware is used)
	return log.Logger
}

// responseWriter is a wrapper to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Note: We skip the Write method check for status code 200 here to simplify,
// relying on explicit WriteHeader or the initial value (200) for success.
