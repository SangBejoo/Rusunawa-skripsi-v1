package user

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	userUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/user"
)

// userHandler implements the UserService
type userHandler struct {
	base.UnimplementedUserServiceServer
	userUsecase *userUsecase.UserUsecase
}

// NewUserHandler creates a new userHandler instance
func NewUserHandler(userUsecase *userUsecase.UserUsecase) *userHandler {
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
