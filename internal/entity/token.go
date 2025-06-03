package entity

import (
	"github.com/golang-jwt/jwt"
)

// TokenClaim represents the claims in a JWT token for users
type TokenClaim struct {
	jwt.StandardClaims
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Name   string `json:"name"`
}

// TenantTokenClaim represents the claims in a JWT token for tenants
type TenantTokenClaim struct {
	jwt.StandardClaims
	TenantID   string `json:"tenant_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	Gender     string `json:"gender"`
	TenantType string `json:"tenant_type"`
}

// LoginCredentials represents login credentials for users
