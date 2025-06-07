package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// LoginCredentials represents login credentials
type LoginCredentials struct {
	Email    string
	Password string
}

// ToProto converts LoginCredentials to LoginRequest proto
func (lc *LoginCredentials) ToProto() *base.LoginRequest {
	return &base.LoginRequest{
		Email:    lc.Email,
		Password: lc.Password,
	}
}

// FromProto populates LoginCredentials from LoginRequest proto
func (lc *LoginCredentials) FromProto(proto *base.LoginRequest) {
	if proto == nil {
		return
	}

	lc.Email = proto.Email
	lc.Password = proto.Password
}

// RegistrationData represents registration data
type RegistrationData struct {
	Email    string
	Password string
	Name     string
	Role     string
}

// ToProto converts RegistrationData to RegisterRequest proto
func (rd *RegistrationData) ToProto() *base.RegisterRequest {
	return &base.RegisterRequest{
		Email:    rd.Email,
		Password: rd.Password,
		Name:     rd.Name,
		Role:     rd.Role,
	}
}

// FromProto populates RegistrationData from RegisterRequest proto
func (rd *RegistrationData) FromProto(proto *base.RegisterRequest) {
	if proto == nil {
		return
	}

	rd.Email = proto.Email
	rd.Password = proto.Password
	rd.Name = proto.Name
	rd.Role = proto.Role
}

// ResetPasswordData represents password reset data
type ResetPasswordData struct {
	Token       string
	NewPassword string
}

// ToProto converts ResetPasswordData to ResetPasswordRequest proto
func (rpd *ResetPasswordData) ToProto() *base.ResetPasswordRequest {
	return &base.ResetPasswordRequest{
		Token:       rpd.Token,
		NewPassword: rpd.NewPassword,
	}
}

// FromProto populates ResetPasswordData from ResetPasswordRequest proto
func (rpd *ResetPasswordData) FromProto(proto *base.ResetPasswordRequest) {
	if proto == nil {
		return
	}

	rpd.Token = proto.Token
	rpd.NewPassword = proto.NewPassword
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	UserID    int // Changed from string to int to match User entity
	Token     string
	ExpiresAt time.Time
	Used      bool
}

// ToProto converts PasswordReset to a proto message if needed
// Note: There's no direct proto message for PasswordReset, but could be added if needed
