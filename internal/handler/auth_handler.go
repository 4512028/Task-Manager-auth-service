package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/contextkey"
	"github.com/4512028/auth-service/internal/model"
	"github.com/4512028/auth-service/internal/service"
	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v5"
)

// AuthHandler handles HTTP requests for authentication.
type AuthHandler struct {
	authService service.AuthService
	cfg         config.Config
}
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// NewAuthHandler creates a new instance of AuthHandler.
func NewAuthHandler(authService service.AuthService, cfg config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		cfg:         cfg,
	}
}

// RegisterRequest represents the payload for a new user registration.
type RegisterRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

// LoginRequest represents the payload for a user login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register handles user registration requests.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user := &model.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
	}

	if err := h.authService.RegisterUser(user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
}

// Login handles user login requests.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	tokens, err := h.authService.LoginUser(req.Email, req.Password)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// FIX 2: Encode the entire 'tokens' struct.
	// This will send AccessToken, RefreshToken, Expiries, etc., as defined in model.TokenDetails.
	if err := json.NewEncoder(w).Encode(tokens); err != nil {
		// Handle error if encoding fails
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// Refresh handles token rotation
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 1. Parse and validate the Refresh Token
	token, err := jwt.Parse(req.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		// Use the same JWT Secret
		return []byte(h.cfg.JWTSecret), nil
	})

	if err != nil || !token.Valid {
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "Invalid refresh token claims", http.StatusUnauthorized)
		return
	}

	// --- CRITICAL CLAIM CHECKS ---
	refreshUUID, ok := claims["refresh_uuid"].(string)
	if !ok {
		http.Error(w, "Missing 'refresh_uuid' claim", http.StatusUnauthorized)
		return
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		http.Error(w, "Missing 'user_id' claim", http.StatusUnauthorized)
		return
	}

	// Check for the role claim (required for issuing the new token)
	userRoleStr, ok := claims["role"].(string)
	if !ok {
		// This is the source of the 401. If the service is NOT adding 'role',
		// we must update the service. If it is, this check passes.
		http.Error(w, "Missing 'role' claim", http.StatusUnauthorized)
		return
	}
	// ----------------------------

	// 2. Check if Refresh Token is in Redis (i.e., not expired or blacklisted)
	ctx := context.Background()
	storedUserIDStr, err := database.Rdb.Get(ctx, refreshUUID).Result()
	if err != nil {
		if err == redis.Nil {
			http.Error(w, "Refresh token is invalid or expired", http.StatusUnauthorized)
			return
		}
		log.Printf("Redis error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// CRITICAL SECURITY FIX: Ensure the user_id stored in the token matches the value in Redis
	if storedUserIDStr != userIDStr {
		// This indicates a potential token theft attempt or corruption.
		http.Error(w, "Token mismatch or token used on wrong user account", http.StatusUnauthorized)
		return
	}

	// 3. Revoke the old refresh token (Token Rotation)
	// NOTE: This should typically be done *before* issuing new tokens to prevent reuse, but
	// the security risk is mitigated by checking for its existence first.
	if err := h.authService.Logout(refreshUUID); err != nil {
		log.Printf("Failed to revoke old refresh token: %v", err)
		// We log the error but continue, as token rotation is the main goal.
	}

	// 4. Issue a new pair of tokens
	userID, _ := strconv.ParseUint(userIDStr, 10, 64)

	// SECURITY IMPROVEMENT: Pass the role from the token claims.
	// For a more robust system, you'd verify the role against the DB before issuing.
	userRole := model.Role(userRoleStr)

	newTokens, err := h.authService.CreateAndSaveTokens(uint(userID), userRole, h.cfg)
	if err != nil {
		http.Error(w, "Failed to issue new tokens", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newTokens)
}

// Logout invalidates the refresh token (only needs the refresh token)
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// This is often done by requiring a valid Access Token and using the AccessUUID
	// but for simplicity here, we'll assume the client sends the refresh_token for invalidation.
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Decode the token to get the RefreshUUID
	token, _, err := new(jwt.Parser).ParseUnverified(req.RefreshToken, jwt.MapClaims{})
	if err != nil {
		http.Error(w, "Invalid token format", http.StatusBadRequest)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "Invalid token claims", http.StatusBadRequest)
		return
	}

	refreshUUID, ok := claims["refresh_uuid"].(string)
	if !ok {
		http.Error(w, "Token missing refresh_uuid", http.StatusBadRequest)
		return
	}

	if err := h.authService.Logout(refreshUUID); err != nil {
		http.Error(w, "Logout failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out successfully"})
}

// GetUserProfileHandler is an example of a route that requires authentication.
// It retrieves the user ID from the context.
func GetUserProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve the user ID from the context set by the AuthMiddleware
	userID, ok := r.Context().Value(contextkey.UserIDKey).(string)
	if !ok {
		// Log error or return a generic status if context key is missing
		http.Error(w, "Authentication context missing", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Welcome to your protected profile!",
		"user_id": userID,
	})
}

// GetAdminProductsHandler requires the 'admin' role, checked by the middleware.
func GetAdminProductsHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(contextkey.UserIDKey).(string)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":             "Access granted. Administrator dashboard content.",
		"accessed_by_user_id": userID,
	})
}

// GetPMProjectsHandler requires the 'PM' role, checked by the middleware.
func GetPMProjectsHandler(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(contextkey.UserIDKey).(string)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":             "Access granted. Project Manager dashboard content.",
		"accessed_by_user_id": userID,
	})
}
