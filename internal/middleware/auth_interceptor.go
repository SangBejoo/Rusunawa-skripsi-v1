package middleware

import (
	"context"
	"strconv"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Unified AuthInterceptor: verifies ONE bearer token and populates
// identity context. Enforced for every RPC except the small public set
// below (login/register/reset/verify/health). Replaces the three
// divergent interceptors (tenant-only, admin-only, simple pass-through).
//
// Tenant tokens and admin tokens are distinguished by claim shape:
// tenant claims carry tenant_id; admin claims carry numeric user_id +
// role. Handlers must derive tenant/admin IDs from this context, never
// from request fields (enforced via jwt.RequireIdentity / TenantIDFromContext).
type AuthInterceptor struct {
	jwtManager *jwt.JWTManager
}

func NewAuthInterceptor(jwtManager *jwt.JWTManager) *AuthInterceptor {
	if jwtManager == nil {
		panic("auth interceptor requires a JWT manager")
	}
	return &AuthInterceptor{jwtManager: jwtManager}
}

// publicMethods may run without a token (rate limiting / brute-force
// controls belong at the gateway/CORS layer).
var publicMethods = map[string]bool{
	"/base.Auth/Login":                         true,
	"/base.Auth/Register":                      true,
	"/base.Auth/ForgotPassword":                true,
	"/base.Auth/ResetPassword":                 true,
	"/base.Base/HealthCheck":                   true,
	"/base.TenantAuth/TenantLogin":             true,
	"/base.TenantAuth/TenantRegister":          true,
	"/base.TenantAuth/TenantForgotPassword":    true,
	"/base.TenantAuth/TenantResetPassword":     true,
	"/base.TenantAuth/TenantVerifyToken":       true,
	"/base.TenantAuth/VerifyEmail":             true,
	"/base.TenantAuth/ResendVerificationEmail": true,
}

func isPublicMethodFull(method string) bool {
	if publicMethods[method] {
		return true
	}
	// Tenant auth service methods are all public by path prefix.
	// Admin /base.Auth/* login-style methods listed above are exact.
	if strings.Contains(method, "/TenantAuth/") && (strings.HasSuffix(method, "/TenantLogin") || strings.HasSuffix(method, "/TenantRegister") || strings.HasSuffix(method, "/TenantForgotPassword") || strings.HasSuffix(method, "/TenantResetPassword") || strings.HasSuffix(method, "/VerifyEmail") || strings.HasSuffix(method, "/ResendVerificationEmail")) {
		return true
	}
	return false
}

// authorizedStaffSuffices marks staff-only read/support RPCs where a
// tenant session is useless but a staff session suffices. Everything
// else goes through FullMethod RBAC mapping in admin middleware chain.
func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if isPublicMethodFull(info.FullMethod) {
			return handler(ctx, req)
		}
		if info.FullMethod == "/grpc.health.v1.Health/Check" || info.FullMethod == "/grpc.health.v1.Health/Watch" {
			return handler(ctx, req)
		}

		tokenStr, err := jwt.ExtractBearer(ctx)
		if err != nil {
			return nil, err
		}

		// Try tenant identity first, then admin. Either is sufficient;
		// handlers that need a specific identity re-check via
		// jwt.TenantIDFromContext / jwt.UserIDFromContext.
		var tenantClaims *jwt.TenantClaims
		var userClaims *jwt.UserClaims
		if tc, terr := i.jwtManager.VerifyTenantToken(tokenStr); terr == nil && tc.TenantID != "" {
			tenantClaims = tc
		} else if uc, uerr := i.jwtManager.VerifyUserToken(tokenStr); uerr == nil {
			userClaims = uc
		}
		if tenantClaims == nil && userClaims == nil {
			return nil, status.Errorf(codes.Unauthenticated, "invalid token")
		}

		if tenantClaims != nil {
			tenantID, convErr := strconv.Atoi(tenantClaims.TenantID)
			if convErr != nil {
				return nil, status.Errorf(codes.Unauthenticated, "invalid tenant identity")
			}
			ctx = context.WithValue(ctx, jwt.CtxTenantID, tenantID)
			ctx = context.WithValue(ctx, jwt.CtxEmail, tenantClaims.Email)
			ctx = context.WithValue(ctx, jwt.CtxName, tenantClaims.Name)
			ctx = context.WithValue(ctx, jwt.CtxTenantType, tenantClaims.TenantType)
			ctx = context.WithValue(ctx, jwt.CtxGender, tenantClaims.Gender)
		} else {
			ctx = context.WithValue(ctx, jwt.CtxUserID, userClaims.UserID)
			ctx = context.WithValue(ctx, jwt.CtxEmail, userClaims.Email)
			ctx = context.WithValue(ctx, jwt.CtxName, userClaims.Name)
			// Mirror legacy admin_* keys for rbac + approval service compat.
			ctx = context.WithValue(ctx, adminUserIDKey, userClaims.UserID)
			ctx = context.WithValue(ctx, adminRoleKey, userClaims.Role)
			ctx = context.WithValue(ctx, adminEmailKey, userClaims.Email)
			ctx = context.WithValue(ctx, adminNameKey, userClaims.Name)
			if !isAdminRole(userClaims.Role) && userClaims.Role != "penyewa" {
				return nil, status.Errorf(codes.PermissionDenied, "unknown role %q", userClaims.Role)
			}
		}
		return handler(ctx, req)
	}
}
