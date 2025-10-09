package repository

import (
	"github.com/4512028/auth-service/internal/model"
	"gorm.io/gorm"
)

// AuthRepository defines the methods for user data access
type AuthRepository interface {
	CreateUser(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
	// Add other methods like UpdatePassword, DeleteUser, etc., as needed
}

// authRepository is an implementation of the AuthRepository interface
type authRepository struct {
	db *gorm.DB
}

// NewAuthRepository creates a new instance of AuthRepository
func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

// ---------------------------------------------------------------------
// IMPLEMENTATIONS
// ---------------------------------------------------------------------

// CreateUser saves a new user record to the database
func (r *authRepository) CreateUser(user *model.User) error {
	// GORM's Create method handles inserting the struct into the table
	result := r.db.Create(user)
	if result.Error != nil {
		// You might check for unique constraint errors here
		return result.Error
	}
	return nil
}

// GetUserByEmail retrieves a user based on their unique email
func (r *authRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User

	// GORM's First method finds the first record matching the condition
	result := r.db.Where("email = ?", email).First(&user)

	if result.Error != nil {
		// Specifically check for GORM's ErrRecordNotFound
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil // User not found, return nil error and nil user
		}
		return nil, result.Error // Other database error
	}

	return &user, nil
}
