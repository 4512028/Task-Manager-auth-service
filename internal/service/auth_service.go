package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	config "github.com/4512028/auth-service/configs"
	"github.com/4512028/auth-service/database"
	"github.com/4512028/auth-service/internal/model"
	"github.com/4512028/auth-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles business logic for authentication.
type AuthService interface {
	RegisterUser(user *model.User) error
	LoginUser(email, password string) (*model.TokenDetails, error)
	Logout(refreshUUID string) error
	CreateAndSaveTokens(userID uint, userRole model.Role, cfg config.Config) (*model.TokenDetails, error)
}

// authService is an implementation of AuthService.
type authService struct {
	repo repository.AuthRepository
	cfg  config.Config
}

// NewAuthService creates a new instance of AuthService.
func NewAuthService(repo repository.AuthRepository, cfg config.Config) AuthService {
	return &authService{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *authService) RegisterUser(user *model.User) error {
	// 1. Check if the user already exists
	existingUser, err := s.repo.GetUserByEmail(user.Email)
	if err != nil {
		return fmt.Errorf("failed to check for existing user: %w", err)
	}
	if existingUser != nil {
		return fmt.Errorf("user with email %s already exists", user.Email)
	}

	// 2. Hash the password before saving
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user.Password = string(hashedPassword)

	// 3. Set the default role
	user.Role = model.RoleUser

	// 4. Create the user in the repository
	return s.repo.CreateUser(user)
}

// Helper: Create tokens and save refresh token to Redis
func (s *authService) CreateAndSaveTokens(userID uint, userRole model.Role, cfg config.Config) (*model.TokenDetails, error) {
	td := &model.TokenDetails{}
	td.AtExpires = time.Now().Add(time.Minute * 15)
	td.RtExpires = time.Now().Add(time.Hour * 24 * 7)
	td.AccessUUID = uuid.NewString()
	td.RefreshUUID = uuid.NewString()

	// Convert userID (uint) to string for consistency with claims
	userIDStr := strconv.FormatUint(uint64(userID), 10)
	userRoleStr := string(userRole) // Convert custom Role type to standard string

	// 1. Generate Access Token
	atClaims := jwt.MapClaims{
		"authorized":  true,
		"access_uuid": td.AccessUUID,
		"sub":         userIDStr,   // CRITICAL FIX: Use "sub" claim and store as STRING
		"role":        userRoleStr, // CRITICAL FIX: Store role as standard STRING
		"exp":         td.AtExpires.Unix(),
	}
	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	var err error
	td.AccessToken, err = at.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	// 2. Generate Refresh Token
	rtClaims := jwt.MapClaims{
		"refresh_uuid": td.RefreshUUID,
		"user_id":      userIDStr,
		"role":         userRoleStr, // <--- ADD THIS LINE!
		"exp":          td.RtExpires.Unix(),
	}
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	td.RefreshToken, err = rt.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	// 3. Save Refresh Token in Redis
	ctx := context.Background()
	// Calculate the exact duration from now until expiry
	duration := td.RtExpires.Sub(time.Now())

	// Value: UserID (stored as a string)
	err = database.Rdb.Set(ctx, td.RefreshUUID, userIDStr, duration).Err()
	if err != nil {
		return nil, fmt.Errorf("failed to save refresh token in redis: %w", err)
	}
	return td, nil
}

// LoginUser is now updated to return the full TokenDetails struct
func (s *authService) LoginUser(email, password string) (*model.TokenDetails, error) {
	// 1. Get the user from the repository by email
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// 2. Compare the provided password with the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		// Log the failed attempt, but return a generic error for security
		return nil, fmt.Errorf("invalid email or password")
	}

	// 3. Delegation: Call the new helper function to create and save tokens
	// This delegates all token logic (JWT creation, Redis storage) to the helper.
	tokens, err := s.CreateAndSaveTokens(user.ID, user.Role, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create authentication tokens: %w", err)
	}

	return tokens, nil
}

// Logout invalidates the refresh token (deletes from Redis)
func (s *authService) Logout(refreshUUID string) error {
	ctx := context.Background()
	// Delete the refresh token from Redis
	if err := database.Rdb.Del(ctx, refreshUUID).Err(); err != nil {
		// If the key doesn't exist, this returns a nil error, which is fine for logout.
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}
	return nil
}
