package jwt

import (
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/golang-jwt/jwt"
)

type JWTManager struct {
	secretKey     string
	tokenDuration time.Duration
}

// NewJWTManager creates a new JWTManager
func NewJWTManager(secretKey string, tokenDuration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		tokenDuration: tokenDuration,
	}
}

// GenerateToken generates a JWT token for a user
func (m *JWTManager) GenerateToken(user *entity.User) (string, error) {
	claims := &entity.TokenClaim{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(m.tokenDuration).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		Name:   user.Name,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// VerifyToken verifies the JWT token and returns the token claims
func (m *JWTManager) VerifyToken(accessToken string) (*entity.TokenClaim, error) {
	token, err := jwt.ParseWithClaims(
		accessToken,
		&entity.TokenClaim{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*entity.TokenClaim)
	if !ok {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}

// GenerateTenantToken generates a JWT token for a tenant
func (m *JWTManager) GenerateTenantToken(tenant *entity.Tenant) (string, error) {
	claims := &entity.TenantTokenClaim{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(m.tokenDuration).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		TenantID:   tenant.ID,
		Email:      tenant.Email,
		Name:       tenant.Name,
		TenantType: tenant.TenantType,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

// VerifyTenantToken verifies the JWT token for a tenant and returns the token claims
func (m *JWTManager) VerifyTenantToken(accessToken string) (*entity.TenantTokenClaim, error) {
	token, err := jwt.ParseWithClaims(
		accessToken,
		&entity.TenantTokenClaim{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(m.secretKey), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*entity.TenantTokenClaim)
	if !ok {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}
