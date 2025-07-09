package usecase

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	authRepo "github.com/SangBejoo/Rusunawa/internal/repository/auth"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
	"github.com/SangBejoo/Rusunawa/internal/util/email"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"golang.org/x/crypto/bcrypt"
)

// AuthUsecase handles authentication business logic
type AuthUsecase struct {
	userRepo     *userRepo.UserRepository
	authRepo     *authRepo.AuthRepository
	jwtManager   *jwt.JWTManager
	emailService *email.EmailService
	appConfig    *config.AppConfig
}

// NewAuthUsecase creates a new auth usecase instance
func NewAuthUsecase(
	userRepository *userRepo.UserRepository,
	authRepository *authRepo.AuthRepository,
	jwtManager *jwt.JWTManager,
	emailService *email.EmailService,
	appConfig *config.AppConfig,
) *AuthUsecase {
	return &AuthUsecase{
		userRepo:     userRepository,
		authRepo:     authRepository,
		jwtManager:   jwtManager,
		emailService: emailService,
		appConfig:    appConfig,
	}
}

// Login authenticates a user and returns a JWT token
func (u *AuthUsecase) Login(ctx context.Context, credentials *entity.LoginCredentials) (*entity.User, string, error) {
	user, err := u.userRepo.GetByEmail(ctx, credentials.Email)
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password))
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}
	// Generate JWT token for admin/user authentication
	token, err := u.jwtManager.GenerateUserToken(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// Register creates a new user account
func (u *AuthUsecase) Register(ctx context.Context, data *entity.RegistrationData) (*entity.User, error) {
	// Check if the email is already in use
	existingUser, err := u.userRepo.GetByEmail(ctx, data.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already in use")
	}

	// Validate role
	role := data.Role
	if role == "" {
		role = "user" // Default role
	}

	// Ensure the role exists in our system
	validRoles := map[string]bool{
		"admin":            true,
		"user":             true,
		"super_admin":      true,
		"wakil_direktorat": true,
		"penyewa":          true,
	}
	if !validRoles[role] {
		return nil, errors.New("invalid role specified")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create the user with all required fields
	now := time.Now()
	user := &entity.User{
		Email:     data.Email,
		Name:      data.Name,
		Role:      role,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// ForgotPassword initiates the password recovery process
func (u *AuthUsecase) ForgotPassword(ctx context.Context, email string) error {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Don't reveal that the email doesn't exist
		return nil
	}

	// Create password reset token
	reset, err := u.authRepo.CreatePasswordReset(ctx, user.ID)
	if err != nil {
		return err
	}

	// Send password reset email
	err = u.emailService.SendPasswordResetEmail(
		user.Email,
		user.Name,
		reset.Token,
		u.appConfig.Email.BaseURL,
	)
	if err != nil {
		log.Printf("Error sending password reset email: %v", err)
	}

	return nil
}

// ResetPassword changes a user's password using a reset token
func (u *AuthUsecase) ResetPassword(ctx context.Context, data *entity.ResetPasswordData) error {
	reset, err := u.authRepo.GetPasswordResetByToken(ctx, data.Token)
	if err != nil {
		return err
	}

	// Check if token is expired
	if reset.ExpiresAt.Before(time.Now()) {
		return errors.New("token expired")
	}

	// Check if token has been used
	if reset.Used {
		return errors.New("token already used")
	}

	// Get the user
	user, err := u.userRepo.GetByID(ctx, reset.UserID)
	if err != nil {
		return err
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update user's password
	user.Password = string(hashedPassword)
	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Mark the token as used
	if err := u.authRepo.MarkPasswordResetUsed(ctx, data.Token); err != nil {
		return err
	}

	return nil
}

// VerifyToken verifies a token and returns the associated user
func (u *AuthUsecase) VerifyToken(ctx context.Context, tokenString string) (*entity.User, error) {
	// Verify JWT token using VerifyUserToken for admin/user tokens
	claims, err := u.jwtManager.VerifyUserToken(tokenString)
	if err != nil {
		return nil, err
	}
	// Get user from database using UserID as int
	user, err := u.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	return user, nil
}
