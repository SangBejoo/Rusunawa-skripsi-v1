package penyewa

import (
	"context"
	"log"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	tenantUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/penyewa"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TenantEmailVerificationHandler defines methods for tenant email verification
type TenantEmailVerificationHandler interface {
	VerifyEmail(ctx context.Context, req *base.VerifyEmailRequest) (*base.MessageStatusResponse, error)
	ResendVerificationEmail(ctx context.Context, req *base.ResendVerificationEmailRequest) (*base.MessageStatusResponse, error)
}

// tenantEmailVerificationHandler implements the TenantEmailVerificationHandler interface
type tenantEmailVerificationHandler struct {
	emailVerificationUsecase tenantUsecase.TenantEmailVerificationUsecase
}

// NewTenantEmailVerificationHandler creates a new email verification handler
func NewTenantEmailVerificationHandler(
	emailVerificationUsecase *tenantUsecase.TenantEmailVerificationUsecase,
) TenantEmailVerificationHandler {
	return &tenantEmailVerificationHandler{
		emailVerificationUsecase: *emailVerificationUsecase,
	}
}

// VerifyEmail verifies a tenant's email using a token
func (h *tenantEmailVerificationHandler) VerifyEmail(ctx context.Context, req *base.VerifyEmailRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.VerifyEmail", "handler")
	defer span.End()

	if req.Token == "" {
		return nil, status.Error(codes.InvalidArgument, "verification token is required")
	}

	err := h.emailVerificationUsecase.VerifyEmail(ctx, req.Token)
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
func (h *tenantEmailVerificationHandler) ResendVerificationEmail(ctx context.Context, req *base.ResendVerificationEmailRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ResendVerificationEmail", "handler")
	defer span.End()

	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	err := h.emailVerificationUsecase.ResendVerificationEmail(ctx, req.Email)
	if err != nil {
		log.Printf("Error resending verification email: %v", err)
		return nil, status.Error(codes.Internal, "failed to resend verification email: "+err.Error())
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Verification email sent successfully",
	}, nil
}
