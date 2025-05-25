package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"golang.org/x/crypto/bcrypt"
)

type TenantAuthUsecase struct {
	tenantRepo     *tenantRepo.TenantRepository
	tenantAuthRepo *tenantRepo.TenantAuthRepository
	jwtManager     *jwt.JWTManager
}

func NewTenantAuthUsecase(
	tenantRepo *tenantRepo.TenantRepository,
	tenantAuthRepo *tenantRepo.TenantAuthRepository,
	jwtManager *jwt.JWTManager,
) *TenantAuthUsecase {
	return &TenantAuthUsecase{
		tenantRepo:     tenantRepo,
		tenantAuthRepo: tenantAuthRepo,
		jwtManager:     jwtManager,
	}
}

// TenantLogin authenticates a tenant and returns a JWT token
func (u *TenantAuthUsecase) TenantLogin(ctx context.Context, email, password string) (*entity.Tenant, string, error) {
	credentials := &entity.TenantLoginCredentials{
		Email:    email,
		Password: password,
	}
	return u.Login(ctx, credentials)
}

// Login authenticates a tenant and returns a JWT token
func (u *TenantAuthUsecase) Login(ctx context.Context, credentials *entity.TenantLoginCredentials) (*entity.Tenant, string, error) {
	tenant, err := u.tenantRepo.GetByEmail(ctx, credentials.Email)
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(tenant.Password), []byte(credentials.Password))
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := u.jwtManager.GenerateTenantToken(tenant)
	if err != nil {
		return nil, "", err
	}

	return tenant, token, nil
}

// TenantRegister creates a new tenant account
func (u *TenantAuthUsecase) TenantRegister(ctx context.Context, req interface{}) (*entity.Tenant, error) {
	var data *entity.TenantRegistrationData

	// Handle different input types for flexibility
	switch v := req.(type) {
	case *entity.TenantRegistrationData:
		data = v
	default:
		return nil, errors.New("invalid registration data format")
	}

	return u.Register(ctx, data)
}

// Register creates a new tenant account
func (u *TenantAuthUsecase) Register(ctx context.Context, data *entity.TenantRegistrationData) (*entity.Tenant, error) {
	// Check if the email is already in use
	existingTenant, err := u.tenantRepo.GetByEmail(ctx, data.Email)
	if err == nil && existingTenant != nil {
		return nil, errors.New("email already in use")
	}

	// Validate tenant type and NIM
	if (data.TenantType == "mahasiswa_putri" || data.TenantType == "mahasiswa_putra") && data.NIM == "" {
		return nil, errors.New("student tenants must provide a valid NIM (student ID)")
	}
	if data.TenantType == "non_mahasiswa" && data.NIM != "" {
		return nil, errors.New("non-student tenants should not provide a NIM")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	tenant := &entity.Tenant{
		Email:      data.Email,
		Name:       data.Name,
		TenantType: data.TenantType,
		Gender:     data.Gender,
		NIM:        data.NIM,
		Phone:      data.Phone,
		Address:    data.Address,
		Password:   string(hashedPassword),
	}

	if err := u.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// TenantForgotPassword initiates the password recovery process for tenants
func (u *TenantAuthUsecase) TenantForgotPassword(ctx context.Context, email string) error {
	tenant, err := u.tenantRepo.GetByEmail(ctx, email)
	if err != nil {
		// Don't reveal that the email doesn't exist
		return nil
	}

	_, err = u.tenantAuthRepo.CreatePasswordReset(ctx, tenant.ID)
	if err != nil {
		return err
	}

	// Here you would typically send an email with the reset link
	// This is just a placeholder - implement your email sending logic
	// sendResetEmail(tenant.Email, reset.Token)

	return nil
}

// TenantResetPassword changes a tenant's password using a reset token
func (u *TenantAuthUsecase) TenantResetPassword(ctx context.Context, token, newPassword string) error {
	data := &entity.TenantResetPasswordData{
		Token:       token,
		NewPassword: newPassword,
	}
	return u.ResetPassword(ctx, data)
}

// ResetPassword changes a tenant's password using a reset token
func (u *TenantAuthUsecase) ResetPassword(ctx context.Context, data *entity.TenantResetPasswordData) error {
	reset, err := u.tenantAuthRepo.GetPasswordResetByToken(ctx, data.Token)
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

	// Get the tenant
	tenant, err := u.tenantRepo.GetByID(ctx, reset.TenantID)
	if err != nil {
		return err
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update tenant's password
	tenant.Password = string(hashedPassword)
	if err := u.tenantRepo.Update(ctx, tenant); err != nil {
		return err
	}

	// Mark the token as used
	if err := u.tenantAuthRepo.MarkPasswordResetUsed(ctx, data.Token); err != nil {
		return err
	}

	return nil
}

// TenantVerifyToken verifies a token and returns the associated tenant
func (u *TenantAuthUsecase) TenantVerifyToken(ctx context.Context, tokenString string) (bool, *entity.Tenant, error) {
	tenant, err := u.VerifyToken(ctx, tokenString)
	if err != nil {
		return false, nil, err
	}
	return true, tenant, nil
}

// VerifyToken verifies a token and returns the associated tenant
func (u *TenantAuthUsecase) VerifyToken(ctx context.Context, tokenString string) (*entity.Tenant, error) {
	claims, err := u.jwtManager.VerifyTenantToken(tokenString)
	if err != nil {
		return nil, err
	}

	tenant, err := u.tenantRepo.GetByID(ctx, claims.TenantID)
	if err != nil {
		return nil, err
	}

	return tenant, nil
}
