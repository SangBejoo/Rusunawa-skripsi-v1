package usecase

import (
	"context"
	"errors"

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
func (u *UserUsecase) GetUser(ctx context.Context, id string) (*entity.User, error) {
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
func (u *UserUsecase) UpdateUser(ctx context.Context, id, name, email, password string) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Update fields if provided
	if name != "" {
		user.Name = name
	}

	if email != "" && email != user.Email {
		// Check if new email is already in use by another user
		existingUser, err := u.userRepo.GetByEmail(ctx, email)
		if err == nil && existingUser != nil && existingUser.ID != id {
			return nil, errors.New("email already in use")
		}
		user.Email = email
	}

	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashedPassword)
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser removes a user
func (u *UserUsecase) DeleteUser(ctx context.Context, id string) error {
	// Check if user exists
	_, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return errors.New("user not found")
	}

	return u.userRepo.Delete(ctx, id)
}

// CreateUser creates a new user
func (u *UserUsecase) CreateUser(ctx context.Context, email, name, password, role string) (*entity.User, error) {
	// Check if email is already in use
	existingUser, err := u.userRepo.GetByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already in use")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Email:    email,
		Name:     name,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
