package penyewa

import (
	"context"
	"log"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TenantLogin handles tenant authentication
func (h *tenantAuthHandler) TenantLogin(ctx context.Context, req *base.TenantLoginRequest) (*base.TenantLoginResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.TenantLogin", "handler")
	defer span.End()

	tenant, token, err := h.tenantAuthUsecase.TenantLogin(ctx, req.Email, req.Password)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Unauthenticated, "Login failed: %v", err)
	}

	return &base.TenantLoginResponse{
		Token:  token,
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Login successful",
		},
	}, nil
}

// TenantRegister handles tenant registration
func (h *tenantAuthHandler) TenantRegister(ctx context.Context, req *base.TenantRegisterRequest) (*base.TenantRegisterResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.TenantRegister", "handler")
	defer span.End()

	// Validate request
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.TenantType == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant type is required")
	}
	if req.Gender == "" {
		return nil, status.Error(codes.InvalidArgument, "gender is required")
	}

	regData := &entity.TenantRegistrationData{
		Email:         req.Email,
		Password:      req.Password,
		Name:          req.Name,
		TenantType:    req.TenantType,
		Gender:        req.Gender,
		Phone:         req.Phone,
		Address:       req.Address,
		HomeLatitude:  req.HomeLatitude,
		HomeLongitude: req.HomeLongitude,
		NIM:           req.Nim,
	}

	tenant, err := h.tenantAuthUsecase.TenantRegister(ctx, regData)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Registration failed: %v", err)
	}

	// Log the tenant data before conversion for debugging
	log.Printf("Created tenant before proto conversion: %+v", tenant)

	protoTenant := tenant.ToProto()

	// Log the proto tenant for debugging
	log.Printf("Proto tenant after conversion: %+v", protoTenant)

	return &base.TenantRegisterResponse{
		Tenant: protoTenant,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Registration successful",
		},
	}, nil
}

// TenantForgotPassword initiates password reset process for tenants
func (h *tenantAuthHandler) TenantForgotPassword(ctx context.Context, req *base.TenantForgotPasswordRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.TenantForgotPassword", "handler")
	defer span.End()

	err := h.tenantAuthUsecase.TenantForgotPassword(ctx, req.Email)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Password reset request failed: %v", err)
	}

	// Always return success even if email doesn't exist to prevent email enumeration
	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "If the email exists, a reset link has been sent",
	}, nil
}

// TenantResetPassword handles password reset with token for tenants
func (h *tenantAuthHandler) TenantResetPassword(ctx context.Context, req *base.TenantResetPasswordRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.TenantResetPassword", "handler")
	defer span.End()

	err := h.tenantAuthUsecase.TenantResetPassword(ctx, req.Token, req.NewPassword)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Password reset failed: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Password has been reset successfully",
	}, nil
}

// TenantVerifyToken verifies a token and returns the associated tenant
func (h *tenantAuthHandler) TenantVerifyToken(ctx context.Context, req *base.TenantVerifyTokenRequest) (*base.TenantVerifyTokenResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.TenantVerifyToken", "handler")
	defer span.End()

	valid, tenant, err := h.tenantAuthUsecase.TenantVerifyToken(ctx, req.Token)
	if err != nil || !valid {
		// Don't expose the error details
		return &base.TenantVerifyTokenResponse{
			Valid: false,
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid token",
			},
		}, nil
	}

	return &base.TenantVerifyTokenResponse{
		Valid:  true,
		Tenant: tenant.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Token is valid",
		},
	}, nil
}
