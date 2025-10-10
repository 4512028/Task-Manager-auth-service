package middleware

import (
	"fmt"
	"net/http"

	"github.com/4512028/auth-service/internal/contextkey"
	"github.com/4512028/auth-service/internal/model"
)

// AuthorizeRole creates a middleware that checks if the user has the required role.
func AuthorizeRole(requiredRole model.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Retrieve the user role from the request context.
			// This assumes the AuthMiddleware has already run and set the role.
			roleValue := r.Context().Value(contextkey.UserRoleKey)
			if roleValue == nil {
				// This shouldn't happen if AuthMiddleware runs first, but acts as a safeguard.
				http.Error(w, "Role not found in context. Middleware chain issue.", http.StatusInternalServerError)
				return
			}

			userRole, ok := roleValue.(model.Role)
			if !ok {
				http.Error(w, "Invalid role format in context.", http.StatusInternalServerError)
				return
			}

			// 2. Perform the authorization check.
			if userRole != requiredRole {
				// Simple check: user must be exactly the required role (e.g., "admin")

				// A more complex hierarchy check could be implemented here (e.g., if Admin can do everything a User can)
				// if userRole == model.RoleUser && requiredRole == model.RoleAdmin { ... deny ... }

				http.Error(w, fmt.Sprintf("Access denied: required role is %s", requiredRole), http.StatusForbidden)
				return
			}

			// 3. Authorization successful, proceed to the next handler.
			next.ServeHTTP(w, r)
		})
	}
}
