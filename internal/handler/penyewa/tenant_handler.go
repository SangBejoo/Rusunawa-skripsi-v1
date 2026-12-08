package penyewa

import (
	"context"
	"log/slog"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/util"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetTenant retrieves a tenant by ID with detailed information
func (h *tenantHandler) GetTenant(ctx context.Context, req *base.GetTenantRequest) (*base.GetTenantResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenant", "handler")
	defer span.End()

	// Tenant callers read only themselves; staff keep req field.
	tenantID := jwt.ResolveTenantID(ctx, int(req.TenantId))
	tenant, err := h.tenantUsecase.GetTenantWithDetails(ctx, tenantID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}
	return &base.GetTenantResponse{
		Tenant: tenant.ToDetailProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant retrieved successfully",
		},
	}, nil
}

// GetTenants retrieves a list of tenants with detailed information and pagination
func (h *tenantHandler) GetTenants(ctx context.Context, req *base.GetTenantsRequest) (*base.GetTenantsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenants", "handler")
	defer span.End()

	tenants, total, err := h.tenantUsecase.GetTenantsWithDetails(ctx, int(req.Page), int(req.Limit))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	tenantsList := entity.TenantList(tenants)
	return &base.GetTenantsResponse{
		Tenants:    tenantsList.ToDetailProto(),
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

	// Get tenant type name from type_id
	var tenantType string
	switch req.TypeId {
	case 1:
		tenantType = "mahasiswa"
	case 2:
		tenantType = "non_mahasiswa"
	}

	// Use int tenant ID directly
	tenantID := int(req.TenantId)
	tenant, err := h.tenantUsecase.UpdateTenant(ctx,
		tenantID,
		req.FullName,
		req.Email,
		req.Password,
		req.Phone,
		req.Address,
		tenantType,
		req.Gender,
		int(req.TypeId), // Added the missing int argument
		req.IsAfirmasi,  // Added affirmation status
		req.Jurusan,     // Added jurusan field
	)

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

	// Use int tenant ID directly
	tenantID := int(req.TenantId)
	err := h.tenantUsecase.DeleteTenant(ctx, tenantID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Tenant deleted successfully",
	}, nil
}

// UpdateTenantLocation updates a tenant's home location and calculates distance to campus
func (h *tenantHandler) UpdateTenantLocation(ctx context.Context, req *base.UpdateTenantLocationRequest) (*base.UpdateTenantResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateTenantLocation", "handler")
	defer span.End()

	// Use int tenant ID directly
	tenantID := int(req.TenantId)
	tenant, err := h.tenantUsecase.UpdateTenantLocation(
		ctx,
		tenantID,
		req.HomeLatitude,
		req.HomeLongitude,
	)

	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update tenant location: %v", err)
	}

	return &base.UpdateTenantResponse{
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant location updated successfully",
		},
	}, nil
}

// UpdateTenantNIM updates a tenant's student ID (NIM)
func (h *tenantHandler) UpdateTenantNIM(ctx context.Context, req *base.UpdateTenantNIMRequest) (*base.UpdateTenantResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateTenantNIM", "handler")
	defer span.End()

	// Use int tenant ID directly
	tenantID := int(req.TenantId)
	tenant, err := h.tenantUsecase.UpdateTenantNIM(ctx, tenantID, req.Nim)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update tenant NIM: %v", err)
	}

	return &base.UpdateTenantResponse{
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant NIM updated successfully",
		},
	}, nil
}

func slogError(err error) { slog.Error("handler error", "err", err) }
