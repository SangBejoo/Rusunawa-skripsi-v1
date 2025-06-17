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

// Simple auth interceptor that only extracts user info, doesn't enforce permissions
type SimpleAuthInterceptor struct {
	jwtManager *jwt.JWTManager
}

func NewSimpleAuthInterceptor(jwtManager *jwt.JWTManager) *SimpleAuthInterceptor {
	return &SimpleAuthInterceptor{
		jwtManager: jwtManager,
	}
}

// Unary interceptor that extracts user info from JWT token
func (interceptor *SimpleAuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Skip auth for public methods
		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		// Extract user info from token and add to context
		newCtx, err := interceptor.extractUserInfo(ctx)
		if err != nil {
			// For non-approval methods, continue without user info
			// Only approval methods will check and fail if user info is missing
			return handler(ctx, req)
		}

		return handler(newCtx, req)
	}
}

// Extract user information from JWT token and add to context
func (interceptor *SimpleAuthInterceptor) extractUserInfo(ctx context.Context) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx, status.Errorf(codes.Unauthenticated, "metadata not found")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return ctx, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	authHeader := authHeaders[0]
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ctx, status.Errorf(codes.Unauthenticated, "invalid authorization token format")
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	userClaims, err := interceptor.jwtManager.VerifyUserToken(token)
	if err != nil {
		return ctx, status.Errorf(codes.Unauthenticated, "invalid admin token: %v", err)
	}

	// Add user info to context
	newCtx := context.WithValue(ctx, contextKey("admin_user_id"), userClaims.UserID)
	newCtx = context.WithValue(newCtx, contextKey("admin_email"), userClaims.Email)
	newCtx = context.WithValue(newCtx, contextKey("admin_role"), userClaims.Role)
	newCtx = context.WithValue(newCtx, contextKey("admin_name"), userClaims.Name)

	return newCtx, nil
}
