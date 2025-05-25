package penyewa

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetTenant retrieves a tenant by ID
func (h *tenantHandler) GetTenant(ctx context.Context, req *base.GetTenantRequest) (*base.GetTenantResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenant", "handler")
	defer span.End()

	tenant, err := h.tenantUsecase.GetTenant(ctx, req.TenantId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Tenant not found: %v", err)
	}

	return &base.GetTenantResponse{
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant retrieved successfully",
		},
	}, nil
}

// GetTenants retrieves a list of tenants with pagination
func (h *tenantHandler) GetTenants(ctx context.Context, req *base.GetTenantsRequest) (*base.GetTenantsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenants", "handler")
	defer span.End()

	tenants, total, err := h.tenantUsecase.GetTenants(ctx, int(req.Page), int(req.Limit))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve tenants: %v", err)
	}

	tenantsList := entity.TenantList(tenants)

	return &base.GetTenantsResponse{
		Tenants:    tenantsList.ToProto(),
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenants retrieved successfully",
		},
	}, nil
}

// UpdateTenant updates tenant information
func (h *tenantHandler) UpdateTenant(ctx context.Context, req *base.UpdateTenantRequest) (*base.UpdateTenantResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateTenant", "handler")
	defer span.End()

	// Validate tenant type and NIM combination if being updated
	if req.TenantType != "" {
		if (req.TenantType == "mahasiswa_putri" || req.TenantType == "mahasiswa_putra") && req.Nim == "" {
			// Need to check if we already have a NIM in the database
			tenant, err := h.tenantUsecase.GetTenant(ctx, req.TenantId)
			if err != nil {
				return nil, status.Errorf(codes.NotFound, "Tenant not found: %v", err)
			}

			if tenant.NIM == "" {
				return nil, status.Error(codes.InvalidArgument, "student tenants (mahasiswa) must provide a valid NIM (student ID)")
			}
		}
	}

	tenant, err := h.tenantUsecase.UpdateTenant(ctx,
		req.TenantId,
		req.Name,
		req.Email,
		req.Password,
		req.Phone,
		req.Address,
		req.TenantType,
		req.Gender,
		req.Nim)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update tenant: %v", err)
	}

	return &base.UpdateTenantResponse{
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant updated successfully",
		},
	}, nil
}

// DeleteTenant removes a tenant
func (h *tenantHandler) DeleteTenant(ctx context.Context, req *base.DeleteTenantRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteTenant", "handler")
	defer span.End()

	err := h.tenantUsecase.DeleteTenant(ctx, req.TenantId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to delete tenant: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Tenant deleted successfully",
	}, nil
}
