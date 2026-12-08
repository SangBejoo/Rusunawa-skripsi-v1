package jwt

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/golang-jwt/jwt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const minSecretLen = 32

// Secret returns the configured JWT secret or panics if unset/too short.
// Fails closed: tokens must never be signable with a known default.
func Secret() string {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len(secret) < minSecretLen {
		panic(fmt.Sprintf("JWT_SECRET must be set (>= %d chars)", minSecretLen))
	}
	return secret
}

// NewManager builds a manager from the env secret.
func NewManager() *JWTManager {
	return NewJWTManager(Secret(), 24*time.Hour)
}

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

// ExtractBearer pulls the raw JWT from the Authorization metadata.
// Accepts case-insensitive "Bearer " prefix and the gateway header names.
func ExtractBearer(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}
	var header string
	for _, key := range []string{"authorization", "Authorization", "grpcgateway-authorization"} {
		if vals := md.Get(key); len(vals) > 0 {
			header = vals[0]
			break
		}
	}
	if header == "" {
		return "", status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}
	if len(header) < len("Bearer ") || !strings.EqualFold(header[:7], "Bearer ") {
		return "", status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}
	return strings.TrimSpace(header[7:]), nil
}

// Context keys for authenticated identities. Values in ctx are set by the
// auth interceptor; handlers/usecases must derive IDs from these, never
// from client-supplied request fields.
type CtxKey string

const (
	CtxTenantID   CtxKey = "tenant_id"
	CtxUserID     CtxKey = "admin_user_id"
	CtxRole       CtxKey = "admin_role"
	CtxEmail      CtxKey = "email"
	CtxName       CtxKey = "name"
	CtxTenantType CtxKey = "tenant_type"
	CtxGender     CtxKey = "gender"
)

// ResolveTenantID binds a client-supplied tenant ID to the JWT identity:
// a tenant caller always gets their own ID, staff keep reqID.
func ResolveTenantID(ctx context.Context, reqID int) int {
	if tenant := TenantIDFromContext(ctx); tenant != 0 {
		return tenant
	}
	return reqID
}

// TenantIDFromContext returns the authenticated tenant ID or 0.
func TenantIDFromContext(ctx context.Context) int {
	if v, ok := ctx.Value(CtxTenantID).(int); ok {
		return v
	}
	if v, ok := ctx.Value(CtxTenantID).(string); ok && v != "" {
		var id int
		fmt.Sscanf(v, "%d", &id)
		return id
	}
	return 0
}

// UserIDFromContext returns the authenticated admin user ID or 0.
func UserIDFromContext(ctx context.Context) int {
	if v, ok := ctx.Value(CtxUserID).(int); ok {
		return v
	}
	return 0
}

// RequireIdentity rejects calls without a verified identity. Use when a
// handler cannot trust any client-supplied ID.
func RequireIdentity(ctx context.Context) error {
	if TenantIDFromContext(ctx) == 0 && UserIDFromContext(ctx) == 0 {
		return status.Errorf(codes.Unauthenticated, "user not authenticated")
	}
	return nil
}
