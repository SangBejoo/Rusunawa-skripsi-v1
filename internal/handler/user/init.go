package user

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	userUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/user"
)

// Handler interface defines all user-related gRPC endpoints
type Handler interface {
	GetUser(context.Context, *base.GetUserRequest) (*base.GetUserResponse, error)
	GetUsers(context.Context, *base.GetUsersRequest) (*base.GetUsersResponse, error)
	CreateUser(context.Context, *base.CreateUserRequest) (*base.CreateUserResponse, error)
	UpdateUser(context.Context, *base.UpdateUserRequest) (*base.UpdateUserResponse, error)
	DeleteUser(context.Context, *base.DeleteUserRequest) (*base.MessageStatusResponse, error)
}

type userHandler struct {
	userUsecase userUsecase.UserUsecase
}

// NewUserHandler creates a new user handler
func NewUserHandler(userUsecase userUsecase.UserUsecase) Handler {
	return &userHandler{
		userUsecase: userUsecase,
	}
}

// List of implemented methods for UserService:
// - GetUser
// - GetUsers
// - UpdateUser
// - DeleteUser
// - CreateUser
