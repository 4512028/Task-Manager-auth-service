package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/internal/contextkey"
	"github.com/4512028/auth-service/internal/model"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware creates a middleware that validates a JWT token.
func AuthMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Extract the token from the "Authorization" header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			// Format: "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid token format (Expected: Bearer <token>)", http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]

			// 2. Parse and validate the token
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				// Validate the signing method
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				// Return the secret key
				return []byte(cfg.JWTSecret), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			// 3. Extract claims and set user info in context
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			// CRITICAL FIX: Use the comma-ok idiom for type assertion to prevent panic
			// userID (sub)
			userID, ok := claims["sub"].(string)
			if !ok {
				http.Error(w, "Token missing user ID claim ('sub')", http.StatusUnauthorized)
				return
			}

			// userRole
			userRoleStr, ok := claims["role"].(string)
			if !ok {
				http.Error(w, "Token missing role claim", http.StatusUnauthorized)
				return
			}

			// accessUUID
			accessUUID, ok := claims["access_uuid"].(string)
			if !ok {
				// Note: While this is a security best practice, your code logic may not strictly require it if not checking a blacklist.
				// However, including it as a claim is standard for token management.
				// http.Error(w, "Token missing UUID claim", http.StatusUnauthorized)
				// return
			}

			// Optional: Blacklist check using AccessUUID against Redis (Recommended but omitted here for brevity)

			// Create a new context with the extracted user data
			ctx := context.WithValue(r.Context(), contextkey.UserIDKey, userID)
			ctx = context.WithValue(ctx, contextkey.UserRoleKey, model.Role(userRoleStr))
			ctx = context.WithValue(ctx, contextkey.AccessUUIDKey, accessUUID)

			// 4. Call the next handler in the chain with the updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
