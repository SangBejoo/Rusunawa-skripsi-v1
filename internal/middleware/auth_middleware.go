package middleware

import (
	"context"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

// AuthInterceptor is a server interceptor for authentication and authorization
type AuthInterceptor struct {
	jwtManager      *jwt.JWTManager
	accessibleRoles map[string][]string // map of method name to allowed roles
}

// NewAuthInterceptor creates a new auth interceptor
func NewAuthInterceptor(jwtManager *jwt.JWTManager, accessibleRoles map[string][]string) *AuthInterceptor {
	return &AuthInterceptor{
		jwtManager:      jwtManager,
		accessibleRoles: accessibleRoles,
	}
}

// Unary returns a server interceptor function to authenticate and authorize unary RPC
func (interceptor *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip auth for login/registration endpoints
		if isAuthMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		// Authenticate and authorize the request
		claims, err := interceptor.authenticate(ctx)
		if err != nil {
			return nil, err
		}
		// Add claims to context for use in handlers
		// TenantID is already an int in the claims
		ctx = context.WithValue(ctx, contextKey("tenant_id"), claims.TenantID)
		// ctx = context.WithValue(ctx, contextKey("user_id"), claims.UserID) // Removed: UserID does not exist in TenantClaims
		ctx = context.WithValue(ctx, contextKey("email"), claims.Email)
		ctx = context.WithValue(ctx, contextKey("name"), claims.Name)
		ctx = context.WithValue(ctx, contextKey("tenant_type"), claims.TenantType)
		ctx = context.WithValue(ctx, contextKey("gender"), claims.Gender)
		// Removed duplicate context.WithValue using string keys to avoid SA1029

		// For methods that require specific tenant types
		if err := interceptor.checkTenantTypeAccess(info.FullMethod, claims.TenantType); err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}
}

// authenticate extracts and verifies the JWT token from the context
func (interceptor *AuthInterceptor) authenticate(ctx context.Context) (*jwt.TenantClaims, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	accessToken := values[0]
	if !strings.HasPrefix(accessToken, "Bearer ") {
		return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}

	tokenStr := strings.TrimPrefix(accessToken, "Bearer ")
	claims, err := interceptor.jwtManager.VerifyTenantToken(tokenStr)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	return claims, nil
}

// checkTenantTypeAccess enforces tenant type restrictions on specific methods
func (interceptor *AuthInterceptor) checkTenantTypeAccess(method string, tenantType string) error {
	// Example: Only student tenants can access NIM-related methods
	if strings.Contains(method, "/TenantService/UpdateTenantNIM") && tenantType != "mahasiswa" {
		return status.Errorf(codes.PermissionDenied, "only student tenants can access this method")
	}

	return nil
}

// Helper function to identify auth methods that don't need authentication
func isAuthMethod(method string) bool {
	return strings.HasSuffix(method, "/TenantLogin") ||
		strings.HasSuffix(method, "/TenantRegister") ||
		strings.HasSuffix(method, "/TenantForgotPassword") ||
		strings.HasSuffix(method, "/TenantResetPassword") ||
		strings.HasSuffix(method, "/TenantVerifyToken") ||
		strings.HasSuffix(method, "/HealthCheck")
}
