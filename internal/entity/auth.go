package entity

import (
	"time"
)

// LoginCredentials represents login credentials
type LoginCredentials struct {
	Email    string
	Password string
}

// RegistrationData represents registration data
type RegistrationData struct {
	Email    string
	Password string
	Name     string
	Role     string
}

// ResetPasswordData represents password reset data
type ResetPasswordData struct {
	Token       string
	NewPassword string
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	UserID    string
	Token     string
	ExpiresAt time.Time
	Used      bool
}

// All tenant-related entity types were removed from this file to prevent duplication
// They are now defined only in tenant.go
