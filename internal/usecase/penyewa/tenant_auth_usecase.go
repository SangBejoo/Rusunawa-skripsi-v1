package usecase

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/config"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	repository "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"github.com/SangBejoo/Rusunawa/internal/util/email"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"golang.org/x/crypto/bcrypt"
)

type TenantAuthUsecase struct {
	tenantRepo            *repository.TenantRepository
	tenantAuthRepo        *repository.TenantAuthRepository
	emailVerificationRepo *repository.EmailVerificationRepository
	jwtManager            *jwt.JWTManager
	emailService          email.IEmailService
	appConfig             *config.AppConfig
}

func NewTenantAuthUsecase(
	tenantRepo *repository.TenantRepository,
	tenantAuthRepo *repository.TenantAuthRepository,
	emailVerificationRepo *repository.EmailVerificationRepository,
	jwtManager *jwt.JWTManager,
	emailService email.IEmailService,
	appConfig *config.AppConfig,
) *TenantAuthUsecase {
	return &TenantAuthUsecase{
		tenantRepo:            tenantRepo,
		tenantAuthRepo:        tenantAuthRepo,
		emailVerificationRepo: emailVerificationRepo,
		jwtManager:            jwtManager,
		emailService:          emailService,
		appConfig:             appConfig,
	}
}

// TenantLogin authenticates a tenant and returns a JWT token
func (u *TenantAuthUsecase) TenantLogin(ctx context.Context, email, password string) (*entity.Tenant, string, error) {
	credentials := &entity.TenantLoginCredentials{
		Email:    email,
		Password: password,
	}

	// Get the tenant first to check verification status
	tenant, err := u.tenantRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	// Check if the tenant's email is verified
	// First check tenant's direct verification status
	isVerified := tenant.IsVerified

	// If not verified directly, check verification table as fallback
	if !isVerified {
		// Query the verification table to check if any verification record exists
		verification, err := u.emailVerificationRepo.GetLatestVerificationByEmail(ctx, email)
		if err == nil && verification != nil && verification.IsVerified {
			// We found a verified email in verification table, update tenant record
			isVerified = true
			// Update tenant's verification status for future logins
			err := u.tenantRepo.UpdateVerificationStatus(ctx, tenant.ID, true)
			if err != nil {
				// Just log the error, don't block login
				log.Printf("Failed to update tenant verification status: %v", err)
			}
		}
	}

	if !isVerified {
		return nil, "", errors.New("email not verified, please check your email for verification link")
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

	// Generate JWT token with complete tenant information
	token, err := u.jwtManager.GenerateTenantToken(tenant)
	if err != nil {
		return nil, "", err
	}

	// Log success
	log.Printf("Tenant login successful: %s (ID: %d)", tenant.Email, tenant.ID)

	return tenant, token, nil
}

// TenantRegister creates a new tenant account
func (u *TenantAuthUsecase) TenantRegister(ctx context.Context, data *entity.TenantRegistrationData) (*entity.Tenant, error) {
	// Check if the email is already in use
	existingTenant, err := u.tenantRepo.GetByEmail(ctx, data.Email)
	if err == nil && existingTenant != nil {
		return nil, errors.New("email already in use")
	}

	// Validate tenant type
	if data.TenantType != "mahasiswa" && data.TenantType != "non_mahasiswa" {
		return nil, errors.New("invalid tenant type: must be 'mahasiswa' or 'non_mahasiswa'")
	}
	// Validate NIM for student tenants
	if data.TenantType == "mahasiswa" && data.NIM == "" {
		return nil, errors.New("student ID (NIM) is required for student tenants")
	}

	// Validate jurusan for student tenants
	if data.TenantType == "mahasiswa" && data.Jurusan == "" {
		return nil, errors.New("jurusan (major/department) is required for student tenants")
	}

	// Validate gender
	if data.Gender != "L" && data.Gender != "P" {
		return nil, errors.New("gender must be 'L' or 'P'")
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Map tenant type to TypeID
	var typeID int
	if data.TenantType == "mahasiswa" {
		typeID = 1 // Based on schema/proto definition
	} else {
		typeID = 2 // non_mahasiswa
	}
	// Create tenant object with IsVerified set to false
	tenant := &entity.Tenant{
		Email:         data.Email,
		Name:          data.Name,
		TenantType:    data.TenantType,
		TypeID:        typeID,
		Gender:        data.Gender,
		Phone:         data.Phone,
		Address:       data.Address,
		Password:      string(hashedPassword),
		HomeLatitude:  data.HomeLatitude,
		HomeLongitude: data.HomeLongitude,
		NIM:           sql.NullString{String: data.NIM, Valid: data.NIM != ""},
		IsAfirmasi:    data.IsAfirmasi,
		Jurusan:       data.Jurusan,
		IsVerified:    false, // Set to false until email is verified
	}

	if err := u.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	// Create an email verification token
	verification, err := u.emailVerificationRepo.CreateVerification(ctx, tenant.ID, tenant.Email)
	if err != nil {
		log.Printf("Error creating verification token: %v", err)
		// Continue with registration even if verification creation fails
	} else {
		// Send verification email
		err = u.emailService.SendVerificationEmail(
			tenant.Email,
			tenant.Name,
			verification.Token,
			u.appConfig.Email.BaseURL,
		)
		if err != nil {
			log.Printf("Error sending verification email: %v", err)
			// Continue with registration even if email sending fails
		}
	}

	// Fetch the complete tenant record to ensure all fields are populated
	completeData, err := u.tenantRepo.GetByID(ctx, tenant.ID)
	if err != nil {
		// If we can't get the complete data, just log the error but return what we have
		log.Printf("Warning: Unable to fetch complete tenant data after creation: %v", err)
		return tenant, nil
	}

	// Log successful registration
	log.Printf("Tenant registered successfully: %s (ID: %d)", completeData.Email, completeData.ID)

	return completeData, nil
}

// TenantForgotPassword initiates the password recovery process for tenants
func (u *TenantAuthUsecase) TenantForgotPassword(ctx context.Context, email string) error {
	tenant, err := u.tenantRepo.GetByEmail(ctx, email)
	if err != nil {
		// Don't reveal that the email doesn't exist
		return nil
	}

	reset, err := u.tenantAuthRepo.CreatePasswordReset(ctx, tenant.ID)
	if err != nil {
		return err
	}

	// Send password reset email
	err = u.emailService.SendPasswordResetEmail(
		tenant.Email,
		tenant.Name,
		reset.Token,
		u.appConfig.Email.BaseURL,
	)
	if err != nil {
		log.Printf("Error sending password reset email: %v", err)
	}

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
	// Convert TenantID from string to int
	tenantID, err := strconv.Atoi(claims.TenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID in token")
	}
	tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return tenant, nil
}

// GetDB returns the database connection from the tenant repository
func (u *TenantAuthUsecase) GetDB() *sql.DB {
	return u.tenantRepo.GetDB()
}

// GetTenantRepository returns the tenant repository
func (u *TenantAuthUsecase) GetTenantRepository() *repository.TenantRepository {
	return u.tenantRepo
}

// GetAppConfig returns the application configuration
func (u *TenantAuthUsecase) GetAppConfig() *config.AppConfig {
	return u.appConfig
}
