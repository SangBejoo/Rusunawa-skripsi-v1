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

// TenantTokenClaim represents the data stored in a JWT token for a tenant
type TenantTokenClaim struct {
	TenantID string    `json:"tenant_id"`
	Email    string    `json:"email"`
	Exp      time.Time `json:"exp"` // Expiration time
}

// TenantPasswordReset represents a password reset request for a tenant
type TenantPasswordReset struct {
	TenantID  string    `db:"tenant_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	Used      bool      `db:"used"`
}

// TenantLoginCredentials represents the credentials needed for tenant login
type TenantLoginCredentials struct {
	Email    string
	Password string
}

// TenantRegistrationData represents the data needed for tenant registration
type TenantRegistrationData struct {
	Email    string
	Password string
	Name     string
	Phone    string
	Address  string
}

// TenantResetPasswordData represents the data needed for tenant password reset
type TenantResetPasswordData struct {
	Token       string
	NewPassword string
}
