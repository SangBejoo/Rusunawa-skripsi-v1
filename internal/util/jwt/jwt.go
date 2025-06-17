package jwt

import (
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/golang-jwt/jwt"
)

// JWTManager is a JSON web token manager
type JWTManager struct {
	secretKey     string
	tokenDuration time.Duration
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(secretKey string, tokenDuration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		tokenDuration: tokenDuration,
	}
}

// Claims represents the JWT claims for user authentication
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Name   string `json:"name"`
	jwt.StandardClaims
}

// TenantClaims represents the JWT claims for tenant authentication
type TenantClaims struct {
	TenantID   string `json:"tenant_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	Gender     string `json:"gender"`      // "L" or "P"
	TenantType string `json:"tenant_type"` // "mahasiswa" or "non_mahasiswa"
	jwt.StandardClaims
}

// UserClaims represents the JWT claims for admin/user authentication
type UserClaims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Name   string `json:"name"`
	jwt.StandardClaims
}

// GenerateToken generates a JWT token for user authentication
func (m *JWTManager) GenerateToken(user *entity.User) (string, error) {
	expiresAt := time.Now().Add(m.tokenDuration)

	claims := &Claims{
		UserID: fmt.Sprintf("%d", user.ID),
		Email:  user.Email,
		Role:   user.Role,
		Name:   user.Name,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// GenerateTenantToken generates a JWT token for tenant authentication
func (m *JWTManager) GenerateTenantToken(tenant *entity.Tenant) (string, error) {
	expiresAt := time.Now().Add(m.tokenDuration)

	// Create fuller set of claims with all necessary tenant information
	claims := &TenantClaims{
		TenantID:   fmt.Sprintf("%d", tenant.ID),
		Email:      tenant.Email,
		Name:       tenant.Name,
		Gender:     tenant.Gender,
		TenantType: tenant.TenantType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(m.secretKey))
}

// GenerateUserToken generates a JWT token for admin/user authentication
func (m *JWTManager) GenerateUserToken(user *entity.User) (string, error) {
	expiresAt := time.Now().Add(m.tokenDuration)

	claims := &UserClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		Name:   user.Name,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// VerifyToken verifies a user JWT token and returns its claims
func (m *JWTManager) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected token signing method")
			}

			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// VerifyTenantToken verifies a tenant JWT token and returns its claims
func (m *JWTManager) VerifyTenantToken(tokenString string) (*TenantClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&TenantClaims{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected token signing method")
			}
			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*TenantClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// VerifyUserToken verifies an admin/user JWT token and returns UserClaims
func (m *JWTManager) VerifyUserToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&UserClaims{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected token signing method")
			}

			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// ConvertEntityClaimToJWTClaim converts entity tenant claim to JWT tenant claim
func ConvertEntityClaimToJWTClaim(entityClaim *entity.TenantTokenClaim) *TenantClaims {
	if entityClaim == nil {
		return nil
	}

	// Extract expiration time from StandardClaims (which is int64)
	// and set it directly in the new StandardClaims
	return &TenantClaims{
		TenantID:   fmt.Sprintf("%d", entityClaim.TenantID),
		Email:      entityClaim.Email,
		Name:       entityClaim.Name,
		Gender:     entityClaim.Gender,
		TenantType: entityClaim.TenantType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: entityClaim.StandardClaims.ExpiresAt,
		},
	}
}
