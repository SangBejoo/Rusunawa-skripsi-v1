package penyewa

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	tenantAuthUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/penyewa"
)

// tenantAuthHandler implements the TenantAuth service
type tenantAuthHandler struct {
	base.UnimplementedTenantAuthServer
	tenantAuthUsecase *tenantAuthUsecase.TenantAuthUsecase
}

// NewTenantAuthHandler creates a new tenantAuthHandler instance
func NewTenantAuthHandler(tenantAuthUsecase *tenantAuthUsecase.TenantAuthUsecase) *tenantAuthHandler {
	return &tenantAuthHandler{
		tenantAuthUsecase: tenantAuthUsecase,
	}
}

// tenantHandler implements the TenantService
type tenantHandler struct {
	base.UnimplementedTenantServiceServer
	tenantUsecase *tenantAuthUsecase.TenantUsecase
}

// NewTenantHandler creates a new tenantHandler instance
func NewTenantHandler(tenantUsecase *tenantAuthUsecase.TenantUsecase) *tenantHandler {
	return &tenantHandler{
		tenantUsecase: tenantUsecase,
	}
}
