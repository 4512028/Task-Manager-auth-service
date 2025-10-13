package router

import (
	"net/http"
	"time"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/handler"
	"github.com/4512028/auth-service/internal/middleware"
	"github.com/4512028/auth-service/internal/model"
	"github.com/4512028/auth-service/internal/repository"
	"github.com/4512028/auth-service/internal/service"
	"github.com/4512028/auth-service/monitoring"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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

	// --- 4. Metrics Endpoint ---
	r.Handle("/metrics", promhttp.Handler()).Methods("GET") // Expose metrics
	// log.Println("Metrics endpoint exposed on /metrics") // Use zlog.Info in main

	// ---. Public Routes (Authenticated but rate-limited) ---
	publicRouter := r.PathPrefix("/api").Subrouter()
	publicRouter.Use(rateLimitMiddleware) // Apply rate limiting to critical public endpoints
	publicRouter.Handle("/register", monitoring.InstrumentHandler(http.HandlerFunc(authHandler.Register), "/api/register")).Methods("POST")
	publicRouter.Handle("/login", monitoring.InstrumentHandler(http.HandlerFunc(authHandler.Login), "/api/login")).Methods("POST")
	publicRouter.Handle("/refresh", monitoring.InstrumentHandler(http.HandlerFunc(authHandler.Refresh), "/api/refresh")).Methods("POST")
	publicRouter.Handle("/logout", monitoring.InstrumentHandler(http.HandlerFunc(authHandler.Logout), "/api/logout")).Methods("POST")

	// --- 6. Protected Routes (Require JWT Auth) ---
	protectedRouter := r.PathPrefix("/api").Subrouter()
	protectedRouter.Use(authMiddleware)

	// Standard User Route
	protectedRouter.Handle("/user/profile",
		monitoring.InstrumentHandler(http.HandlerFunc(handler.GetUserProfileHandler), "/api/user/profile")).Methods("GET")

	// ADMIN-ONLY Route
	adminRouter := protectedRouter.PathPrefix("/admin").Subrouter()
	adminRouter.Use(middleware.AuthorizeRole(model.RoleAdmin))
	adminRouter.Handle("/products",
		monitoring.InstrumentHandler(http.HandlerFunc(handler.GetAdminProductsHandler), "/api/admin/products")).Methods("GET")

	// PM-ONLY Route
	pmRouter := protectedRouter.PathPrefix("/pm").Subrouter()
	pmRouter.Use(middleware.AuthorizeRole(model.RolePM))
	pmRouter.Handle("/projects",
		monitoring.InstrumentHandler(http.HandlerFunc(handler.GetPMProjectsHandler), "/api/pm/projects")).Methods("GET")

	return r
}
