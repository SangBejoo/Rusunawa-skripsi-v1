package jwt

import (
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

type JWTManager struct {
	secretKey     string
	tokenDuration time.Duration
}

func NewJWTManager(secretKey string, tokenDuration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:     secretKey,
		tokenDuration: tokenDuration,
	}
}

// GenerateToken creates a new token for a user
func (m *JWTManager) GenerateToken(user *entity.User) (string, error) {
	expirationTime := time.Now().Add(m.tokenDuration)

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     expirationTime.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(m.secretKey))
}

// VerifyToken checks if the token is valid
func (m *JWTManager) VerifyToken(tokenString string) (*entity.TokenClaim, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, ErrInvalidToken
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	userID, _ := claims["user_id"].(string)
	email, _ := claims["email"].(string)
	exp, _ := claims["exp"].(float64)

	return &entity.TokenClaim{
		UserID: userID,
		Email:  email,
		Exp:    time.Unix(int64(exp), 0),
	}, nil
}

// GenerateTenantToken creates a new token for a tenant
func (m *JWTManager) GenerateTenantToken(tenant *entity.Tenant) (string, error) {
	expirationTime := time.Now().Add(m.tokenDuration)

	claims := jwt.MapClaims{
		"tenant_id": tenant.ID,
		"email":     tenant.Email,
		"exp":       expirationTime.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(m.secretKey))
}

// VerifyTenantToken checks if the tenant token is valid
func (m *JWTManager) VerifyTenantToken(tokenString string) (*entity.TenantTokenClaim, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, ErrInvalidToken
		}
		return []byte(m.secretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	tenantID, _ := claims["tenant_id"].(string)
	email, _ := claims["email"].(string)
	exp, _ := claims["exp"].(float64)

	return &entity.TenantTokenClaim{
		TenantID: tenantID,
		Email:    email,
		Exp:      time.Unix(int64(exp), 0),
	}, nil
}
