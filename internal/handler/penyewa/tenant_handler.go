package penyewa

import (
	"context"
	"strconv"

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

	// Convert int32 tenant ID to string
	tenantID := strconv.Itoa(int(req.TenantId))
	tenant, err := h.tenantUsecase.GetTenant(ctx, tenantID)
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
	// Get tenant type name from type_id
	var tenantType string
	switch req.TypeId {
	case 1:
		tenantType = "mahasiswa"
	case 2:
		tenantType = "non_mahasiswa"
	}

	// Convert int32 tenant ID to string
	tenantID := strconv.Itoa(int(req.TenantId))
	tenant, err := h.tenantUsecase.UpdateTenant(ctx,
		tenantID,
		req.FullName, // Changed from req.Name to req.FullName
		req.Email,
		req.Password,
		req.Phone,
		req.Address,
		tenantType, // Using derived tenantType from req.TypeId
		req.Gender,
		"", // Empty string for removed nim parameter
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

	// Convert int32 tenant ID to string
	tenantID := strconv.Itoa(int(req.TenantId))
	err := h.tenantUsecase.DeleteTenant(ctx, tenantID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to delete tenant: %v", err)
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

	// Convert tenant ID from int32 to string (req.TenantId is already an int32)
	tenantID := strconv.Itoa(int(req.TenantId))

	// First get the tenant to ensure it exists
	tenant, err := h.tenantUsecase.GetTenant(ctx, tenantID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Tenant not found: %v", err)
	}

	// Now use the actual database tenant ID (from the retrieved tenant)
	tenant, err = h.tenantUsecase.UpdateTenantLocation(
		ctx,
		tenant.ID,         // Use the actual database ID that was retrieved
		req.HomeLatitude,  // Changed from req.Latitude
		req.HomeLongitude, // Changed from req.Longitude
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

	// Get the tenant first to ensure it exists and get the correct ID
	// Convert int32 tenant ID to string
	tenantID := strconv.Itoa(int(req.TenantId))
	tenant, err := h.tenantUsecase.GetTenant(ctx, tenantID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Tenant not found: %v", err)
	}

	// Use the actual tenant ID from the database
	tenant, err = h.tenantUsecase.UpdateTenantNIM(ctx, tenant.ID, req.Nim)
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
