package router

import (
	"time"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/handler"
	"github.com/4512028/auth-service/internal/middleware"
	"github.com/4512028/auth-service/internal/model"
	"github.com/4512028/auth-service/internal/repository"
	"github.com/4512028/auth-service/internal/service"
	"github.com/gorilla/mux"
)

// SetupRouter configures and returns the main application router.
// It takes the configuration object as input to initialize dependencies.
func SetupRouter(cfg config.Config) *mux.Router {
	// --- 1. Dependencies Setup ---
	authRepo := repository.NewAuthRepository(database.DB)
	authService := service.NewAuthService(authRepo, cfg)
	authHandler := handler.NewAuthHandler(authService, cfg) // Handlers need config for JWT secret access

	// --- 2. Middlewares ---
	authMiddleware := middleware.AuthMiddleware(cfg)
	// Rate limit: 5 requests per 1 minute on key endpoints
	rateLimitMiddleware := middleware.RateLimitMiddleware(20, time.Minute*1)

	// --- Global Middlewares ---
	errorMiddleware := middleware.ErrorHandlerMiddleware
	loggingMiddleware := middleware.LoggingMiddleware

	// --- 3. Initialize Router ---
	r := mux.NewRouter()

	// Apply global middlewares to the main router
	r.Use(errorMiddleware)
	r.Use(loggingMiddleware)

	// --- 4. Public Routes (Authenticated but rate-limited) ---
	publicRouter := r.PathPrefix("/api").Subrouter()
	publicRouter.Use(rateLimitMiddleware) // Apply rate limiting to critical public endpoints

	publicRouter.HandleFunc("/register", authHandler.Register).Methods("POST")
	publicRouter.HandleFunc("/login", authHandler.Login).Methods("POST")
	publicRouter.HandleFunc("/refresh", authHandler.Refresh).Methods("POST")
	publicRouter.HandleFunc("/logout", authHandler.Logout).Methods("POST")

	// --- 5. Protected Routes (Require JWT Auth) ---
	protectedRouter := r.PathPrefix("/api").Subrouter()
	protectedRouter.Use(authMiddleware)

	// Standard User Route
	protectedRouter.HandleFunc("/user/profile", handler.GetUserProfileHandler).Methods("GET")

	// ADMIN-ONLY Route (Requires Role: Admin)
	adminRouter := protectedRouter.PathPrefix("/admin").Subrouter()
	adminRouter.Use(middleware.AuthorizeRole(model.RoleAdmin))
	adminRouter.HandleFunc("/products", handler.GetAdminProductsHandler).Methods("GET")

	// PM-ONLY Route (Requires Role: PM)
	pmRouter := protectedRouter.PathPrefix("/pm").Subrouter()
	pmRouter.Use(middleware.AuthorizeRole(model.RolePM))
	pmRouter.HandleFunc("/projects", handler.GetPMProjectsHandler).Methods("GET")

	return r
}
