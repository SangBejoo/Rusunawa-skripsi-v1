package user

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// UserServiceAdapter wraps a Handler and implements the UserService gRPC interface
type UserServiceAdapter struct {
	base.UnimplementedUserServiceServer
	handler Handler
}

// NewUserServiceAdapter creates a new adapter for user handlers
func NewUserServiceAdapter(handler Handler) *UserServiceAdapter {
	return &UserServiceAdapter{
		handler: handler,
	}
}

// CreateUser delegates to the handler
func (a *UserServiceAdapter) CreateUser(ctx context.Context, req *base.CreateUserRequest) (*base.CreateUserResponse, error) {
	return a.handler.CreateUser(ctx, req)
}

// GetUser delegates to the handler
func (a *UserServiceAdapter) GetUser(ctx context.Context, req *base.GetUserRequest) (*base.GetUserResponse, error) {
	return a.handler.GetUser(ctx, req)
}

// GetUsers delegates to the handler
func (a *UserServiceAdapter) GetUsers(ctx context.Context, req *base.GetUsersRequest) (*base.GetUsersResponse, error) {
	return a.handler.GetUsers(ctx, req)
}

// UpdateUser delegates to the handler
func (a *UserServiceAdapter) UpdateUser(ctx context.Context, req *base.UpdateUserRequest) (*base.UpdateUserResponse, error) {
	return a.handler.UpdateUser(ctx, req)
}

// DeleteUser delegates to the handler
func (a *UserServiceAdapter) DeleteUser(ctx context.Context, req *base.DeleteUserRequest) (*base.MessageStatusResponse, error) {
	return a.handler.DeleteUser(ctx, req)
}
