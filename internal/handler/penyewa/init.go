package penyewa

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	tenantUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/penyewa"
)

// TenantAuthHandler interface defines methods for tenant authentication
type TenantAuthHandler interface {
	TenantLogin(ctx context.Context, req *base.TenantLoginRequest) (*base.TenantLoginResponse, error)
	TenantRegister(ctx context.Context, req *base.TenantRegisterRequest) (*base.TenantRegisterResponse, error)
	TenantForgotPassword(ctx context.Context, req *base.TenantForgotPasswordRequest) (*base.MessageStatusResponse, error)
	TenantResetPassword(ctx context.Context, req *base.TenantResetPasswordRequest) (*base.MessageStatusResponse, error)
	TenantVerifyToken(ctx context.Context, req *base.TenantVerifyTokenRequest) (*base.TenantVerifyTokenResponse, error)
	VerifyEmail(ctx context.Context, req *base.VerifyEmailRequest) (*base.MessageStatusResponse, error)
	ResendVerificationEmail(ctx context.Context, req *base.ResendVerificationEmailRequest) (*base.MessageStatusResponse, error)
}

// tenantAuthHandler implements the TenantAuth service
type tenantAuthHandler struct {
	base.UnimplementedTenantAuthServer
	tenantAuthUsecase         tenantUsecase.TenantAuthUsecase
	tenantEmailVerificationUc *tenantUsecase.TenantEmailVerificationUsecase
}

// NewTenantAuthHandler creates a new tenantAuthHandler instance
func NewTenantAuthHandler(
	tenantAuthUsecase tenantUsecase.TenantAuthUsecase,
	tenantEmailVerificationUc *tenantUsecase.TenantEmailVerificationUsecase,
) base.TenantAuthServer {
	return &tenantAuthHandler{
		tenantAuthUsecase:         tenantAuthUsecase,
		tenantEmailVerificationUc: tenantEmailVerificationUc,
	}
}

// TenantHandler interface defines methods for tenant management
type TenantHandler interface {
	GetTenant(ctx context.Context, req *base.GetTenantRequest) (*base.GetTenantResponse, error)
	GetTenants(ctx context.Context, req *base.GetTenantsRequest) (*base.GetTenantsResponse, error)
	UpdateTenant(ctx context.Context, req *base.UpdateTenantRequest) (*base.UpdateTenantResponse, error)
	DeleteTenant(ctx context.Context, req *base.DeleteTenantRequest) (*base.MessageStatusResponse, error)
	UpdateTenantLocation(ctx context.Context, req *base.UpdateTenantLocationRequest) (*base.UpdateTenantResponse, error)
	UpdateTenantNIM(ctx context.Context, req *base.UpdateTenantNIMRequest) (*base.UpdateTenantResponse, error)
}

// tenantHandler implements the TenantService
type tenantHandler struct {
	base.UnimplementedTenantServiceServer
	tenantUsecase tenantUsecase.TenantUsecase
}

// NewTenantHandler creates a new tenantHandler instance
func NewTenantHandler(tenantUsecase tenantUsecase.TenantUsecase) base.TenantServiceServer {
	return &tenantHandler{
		tenantUsecase: tenantUsecase,
	}
}
