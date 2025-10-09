package model

import (
	"gorm.io/gorm"
)

// Role is an enum for user access levels
type Role string

const (
	// RoleAdmin for administrative users
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RolePM    Role = "PM"
)

// User represents the user table structure in the database
type User struct {
	// gorm.Model includes ID, CreatedAt, UpdatedAt, DeletedAt
	gorm.Model

	FirstName string `gorm:"type:varchar(50);not null"`
	LastName  string `gorm:"type:varchar(50);not null"`
	Email     string `gorm:"type:varchar(100);uniqueIndex;not null"`
	Password  string `gorm:"type:text;not null"`                     // Hashed password
	Role      Role   `gorm:"type:user_role;default:'user';not null"` // Maps to a custom PostgreSQL ENUM type
}
