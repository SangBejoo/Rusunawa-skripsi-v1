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

	// Pass email and password directly to usecase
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
	if req.Gender == "" {
		return nil, status.Error(codes.InvalidArgument, "gender is required")
	}
	// Determine tenant type from TypeId if not explicitly provided
	tenantType := ""
	switch req.TypeId {
	case 1:
		tenantType = "mahasiswa"
	case 2:
		tenantType = "non_mahasiswa"
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid tenant type ID")
	}

	// Additional validation for mahasiswa
	if tenantType == "mahasiswa" {
		if req.Nim == "" {
			return nil, status.Error(codes.InvalidArgument, "NIM is required for mahasiswa")
		}
		if req.Jurusan == "" {
			return nil, status.Error(codes.InvalidArgument, "jurusan is required for mahasiswa")
		}
	}
	regData := &entity.TenantRegistrationData{
		Email:         req.Email,
		Password:      req.Password,
		Name:          req.Name,
		TenantType:    tenantType,
		Gender:        req.Gender,
		Phone:         req.Phone,
		Address:       req.Address,
		HomeLatitude:  req.HomeLatitude,
		HomeLongitude: req.HomeLongitude,
		NIM:           req.Nim,
		IsAfirmasi:    req.IsAfirmasi,
		Jurusan:       req.Jurusan,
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
		// Don't expose specific error details for security
		return nil, status.Error(codes.Internal, "Password reset request failed")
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

// VerifyEmail verifies a tenant's email using a token
func (h *tenantAuthHandler) VerifyEmail(ctx context.Context, req *base.VerifyEmailRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.VerifyEmail", "handler")
	defer span.End()

	if req.Token == "" {
		return nil, status.Error(codes.InvalidArgument, "verification token is required")
	}

	// Use the injected email verification usecase
	err := h.tenantEmailVerificationUc.VerifyEmail(ctx, req.Token)
	if err != nil {
		log.Printf("Error verifying email: %v", err)
		return nil, status.Error(codes.Internal, "failed to verify email: "+err.Error())
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Email verified successfully",
	}, nil
}

// ResendVerificationEmail resends a verification email to a tenant
func (h *tenantAuthHandler) ResendVerificationEmail(ctx context.Context, req *base.ResendVerificationEmailRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ResendVerificationEmail", "handler")
	defer span.End()

	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	// Use the injected email verification usecase
	err := h.tenantEmailVerificationUc.ResendVerificationEmail(ctx, req.Email)
	if err != nil {
		log.Printf("Error resending verification email: %v", err)
		// Don't expose the specific error to the client
		return &base.MessageStatusResponse{
			Status:  "success",
			Message: "If your email is registered, a verification email will be sent",
		}, nil
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "If your email is registered, a verification email will be sent",
	}, nil
}
