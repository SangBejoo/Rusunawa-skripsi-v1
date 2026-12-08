package auth

import (
	"context"
	"log/slog"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/util"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Login handles user authentication
func (h *authHandler) Login(ctx context.Context, req *base.LoginRequest) (*base.LoginResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.Login", "handler")
	defer span.End()

	credentials := &entity.LoginCredentials{
		Email:    req.Email,
		Password: req.Password,
	}

	user, token, err := h.authUsecase.Login(ctx, credentials)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Unauthenticated, "Login failed: %v", err)
	}

	return &base.LoginResponse{
		Token: token,
		User:  user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Login successful",
		},
	}, nil
}

// Register handles user registration
func (h *authHandler) Register(ctx context.Context, req *base.RegisterRequest) (*base.RegisterResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.Register", "handler")
	defer span.End()

	// Validate required fields
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	// Role is optional, will default to "user" in usecase if not provided

	regData := &entity.RegistrationData{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Role:     req.Role,
	}

	user, err := h.authUsecase.Register(ctx, regData)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Registration failed: %v", err)
	}

	return &base.RegisterResponse{
		User: user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Registration successful",
		},
	}, nil
}

// ForgotPassword initiates password reset process
func (h *authHandler) ForgotPassword(ctx context.Context, req *base.ForgotPasswordRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ForgotPassword", "handler")
	defer span.End()

	err := h.authUsecase.ForgotPassword(ctx, req.Email)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	// Always return success even if email doesn't exist to prevent email enumeration
	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "If the email exists, a reset link has been sent",
	}, nil
}

// ResetPassword handles password reset with token
func (h *authHandler) ResetPassword(ctx context.Context, req *base.ResetPasswordRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ResetPassword", "handler")
	defer span.End()

	resetData := &entity.ResetPasswordData{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}

	err := h.authUsecase.ResetPassword(ctx, resetData)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Password reset failed: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Password has been reset successfully",
	}, nil
}

// VerifyToken verifies a token and returns the associated user
func (h *authHandler) VerifyToken(ctx context.Context, req *base.VerifyTokenRequest) (*base.VerifyTokenResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.VerifyToken", "handler")
	defer span.End()

	user, err := h.authUsecase.VerifyToken(ctx, req.Token)
	if err != nil {
		// Don't expose the error details
		return &base.VerifyTokenResponse{
			Valid: false,
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: "Invalid token",
			},
		}, nil
	}

	return &base.VerifyTokenResponse{
		Valid: true,
		User:  user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Token is valid",
		},
	}, nil
}

// Logout handles user logout (clears authentication)
func (h *authHandler) Logout(ctx context.Context, req *base.LogoutRequest) (*base.MessageStatusResponse, error) {
	span, _ := apm.StartSpan(ctx, "handler.Logout", "handler")
	defer span.End()

	// For JWT-based logout, we don't need to do anything server-side
	// The client will remove the token/cookie
	// In a production environment, you might want to implement token blacklisting

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Logout successful",
	}, nil
}

func slogError(err error) { slog.Error("handler error", "err", err) }
