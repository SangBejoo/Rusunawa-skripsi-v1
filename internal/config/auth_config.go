package config

import "time"

// AuthConfig holds authentication related configuration
type AuthConfig struct {
	JWTSecret           string
	JWTExpirationHours  int
	RefreshTokenSecret  string
	RefreshTokenExpiry  time.Duration
	PasswordResetExpiry time.Duration
	AccessibleRoles     map[string][]string // Added to fix compilation error
}

// NewAuthConfig creates a new authentication configuration.
// Secrets default to empty and are filled from JWT_SECRET env by callers;
// never ship known defaults.
func NewAuthConfig() *AuthConfig {
	return &AuthConfig{
		JWTSecret:           "",
		JWTExpirationHours:  24,
		RefreshTokenSecret:  "",
		RefreshTokenExpiry:  7 * 24 * time.Hour,
		PasswordResetExpiry: 24 * time.Hour,
		AccessibleRoles:     make(map[string][]string),
	}
}

// ValidateToken validates a JWT token and returns the claims
func (c *AuthConfig) ValidateToken(token string) (map[string]interface{}, error) {
	// Implementation would use a JWT library
	// This is just a placeholder
	return nil, nil
}
