package middleware

import (
	"net/http"

	"github.com/rs/zerolog"
)

// ErrorHandlerMiddleware recovers from panics and logs errors centrally.
func ErrorHandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ensure this executes even if a panic occurs
		defer func() {
			if err := recover(); err != nil {
				// 1. Log the panic error (using the logger from context)
				log := GetLogger(r.Context())

				// Zero-value check or default logger
				if log.GetLevel() == zerolog.Disabled {
					log = zerolog.New(w).With().Str("panic_recovery", "true").Logger()
				}

				log.Error().Interface("recovered_error", err).Msg("Panic recovered during request processing")

				// 2. Send a standard 500 Internal Server Error response to the client
				w.WriteHeader(http.StatusInternalServerError)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"error": "An internal server error occurred"}`))
			}
		}()

		// Continue down the chain
		next.ServeHTTP(w, r)
	})
}
