package user

import (
	"context"
	"log/slog"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/util"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strconv"
)

// GetUser retrieves a user by ID
func (h *userHandler) GetUser(ctx context.Context, req *base.GetUserRequest) (*base.GetUserResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetUser", "handler")
	defer span.End()
	// Convert string user_id from proto to int
	userID, err := strconv.Atoi(req.UserId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Invalid user ID: %v", err)
	}

	user, err := h.userUsecase.GetUser(ctx, userID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	return &base.GetUserResponse{
		User: user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "User retrieved successfully",
		},
	}, nil
}

// GetUsers retrieves a list of users with pagination
func (h *userHandler) GetUsers(ctx context.Context, req *base.GetUsersRequest) (*base.GetUsersResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetUsers", "handler")
	defer span.End()

	users, total, err := h.userUsecase.GetUsers(ctx, int(req.Page), int(req.Limit))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	usersList := entity.UserList(users)

	return &base.GetUsersResponse{
		Users:      usersList.ToProto(),
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Users retrieved successfully",
		},
	}, nil
}

// UpdateUser updates user information
func (h *userHandler) UpdateUser(ctx context.Context, req *base.UpdateUserRequest) (*base.UpdateUserResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateUser", "handler")
	defer span.End()

	// Use int type for user_id
	userID := int(req.UserId)

	user, err := h.userUsecase.UpdateUser(ctx, userID, req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update user: %v", err)
	}

	return &base.UpdateUserResponse{
		User: user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "User updated successfully",
		},
	}, nil
}

// DeleteUser removes a user
func (h *userHandler) DeleteUser(ctx context.Context, req *base.DeleteUserRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteUser", "handler")
	defer span.End()

	// Convert to int instead of int64
	err := h.userUsecase.DeleteUser(ctx, int(req.UserId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, util.Error(err, slogError)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "User deleted successfully",
	}, nil
}

// CreateUser creates a new user
func (h *userHandler) CreateUser(ctx context.Context, req *base.CreateUserRequest) (*base.CreateUserResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateUser", "handler")
	defer span.End()

	user, err := h.userUsecase.CreateUser(ctx, req.Email, req.Name, req.Password, req.Role)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to create user: %v", err)
	}

	return &base.CreateUserResponse{
		User: user.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "User created successfully",
		},
	}, nil
}

func slogError(err error) { slog.Error("handler error", "err", err) }
