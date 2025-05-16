package auth

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	authUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/auth"
)

// authHandler implements the Auth service
type authHandler struct {
	base.UnimplementedAuthServer
	authUsecase *authUsecase.AuthUsecase
}

// NewAuthHandler creates a new authHandler instance
func NewAuthHandler(authUsecase *authUsecase.AuthUsecase) *authHandler {
	return &authHandler{
		authUsecase: authUsecase,
	}
}
