package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/4512028/auth-service/database"
)

// RateLimitMiddleware returns a middleware that limits requests by IP address.
func RateLimitMiddleware(limit int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Identify the client (use the remote IP)
			ip := r.RemoteAddr
			if forwardedFor := r.Header.Get("X-Forwarded-For"); forwardedFor != "" {
				ip = forwardedFor // Use X-Forwarded-For if available (for proxies/load balancers)
			}

			key := fmt.Sprintf("rate_limit:%s", ip)
			ctx := context.Background()

			// 2. Check the current count in Redis
			pipe := database.Rdb.Pipeline()

			// Increment the count for the current IP
			incr := pipe.Incr(ctx, key)

			// Set expiration only on the first call
			pipe.ExpireNX(ctx, key, window)

			// Execute the pipeline
			_, err := pipe.Exec(ctx)
			if err != nil {
				// Log the error but allow request to proceed as a safe fallback
				// or deny with a 500 status depending on security requirements.
				http.Error(w, "Internal rate limiting error", http.StatusInternalServerError)
				return
			}

			currentRequests := int(incr.Val())

			// 3. Check the limit
			if currentRequests > limit {
				// Retrieve time remaining for expiration (optional but helpful)
				remaining, _ := database.Rdb.TTL(ctx, key).Result()

				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", fmt.Sprintf("%.0f", remaining.Seconds()))

				http.Error(w, "Too many requests. Try again later.", http.StatusTooManyRequests)
				return
			}

			// 4. Success: Proceed to the next handler
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", limit-currentRequests))
			next.ServeHTTP(w, r)
		})
	}
}
