package entity

import (
	"time"
)

// TokenClaim represents the data stored in a JWT token
type TokenClaim struct {
	UserID string    `json:"user_id"`
	Email  string    `json:"email"`
	Exp    time.Time `json:"exp"` // Expiration time
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	UserID    string    `db:"user_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	Used      bool      `db:"used"`
}

// LoginCredentials represents the credentials needed for login
type LoginCredentials struct {
	Email    string
	Password string
}

// RegistrationData represents the data needed for user registration
type RegistrationData struct {
	Email    string
	Password string
	Name     string
}

// ResetPasswordData represents the data needed for password reset
type ResetPasswordData struct {
	Token       string
	NewPassword string
}
