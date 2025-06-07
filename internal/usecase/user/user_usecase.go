package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	userRepo *userRepo.UserRepository
}

func NewUserUsecase(userRepo *userRepo.UserRepository) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
	}
}

// GetUser retrieves a user by ID
func (u *UserUsecase) GetUser(ctx context.Context, id int) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// GetUsers retrieves a list of users with pagination
func (u *UserUsecase) GetUsers(ctx context.Context, page, limit int) ([]*entity.User, int, error) {
	return u.userRepo.List(ctx, page, limit)
}

// UpdateUser updates user information
func (u *UserUsecase) UpdateUser(ctx context.Context, id int, name, email, password, role string) (*entity.User, error) {
	// Check if user exists
	existingUser, err := u.GetUser(ctx, id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Update fields if provided
	if name != "" {
		existingUser.Name = name
	}
	if email != "" {
		existingUser.Email = email
	}
	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.New("failed to hash password")
		}
		existingUser.Password = string(hashedPassword)
	}
	if role != "" {
		// In a real implementation, you might want to verify the role exists
		existingUser.Role = role
	}

	existingUser.UpdatedAt = time.Now()

	// Save to repository
	err = u.userRepo.Update(ctx, existingUser)
	if err != nil {
		return nil, err
	}

	return existingUser, nil
}

// DeleteUser removes a user
func (u *UserUsecase) DeleteUser(ctx context.Context, id int) error {
	// Check if user exists first
	_, err := u.GetUser(ctx, id)
	if err != nil {
		return errors.New("user not found")
	}

	// Perform the deletion
	return u.userRepo.Delete(ctx, id)
}

// CreateUser creates a new user
func (u *UserUsecase) CreateUser(ctx context.Context, email, name, password, role string) (*entity.User, error) {
	// Validate inputs
	if email == "" {
		return nil, errors.New("email is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}
	if role == "" {
		return nil, errors.New("role is required")
	}

	// Check if user already exists with this email
	existingUser, err := u.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already in use")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create a new user entity
	now := time.Now()
	user := &entity.User{
		Email:     email,
		Name:      name,
		Password:  string(hashedPassword),
		Role:      role,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Save to repository
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
