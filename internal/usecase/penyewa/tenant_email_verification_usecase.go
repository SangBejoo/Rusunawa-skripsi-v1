package usecase

import (
	"context"
	"errors"
	"log"

	"github.com/SangBejoo/Rusunawa/internal/config"
	repository "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"github.com/SangBejoo/Rusunawa/internal/util/email"
)

// TenantEmailVerificationUsecase handles email verification logic for tenants
type TenantEmailVerificationUsecase struct {
	tenantRepo            *repository.TenantRepository
	emailVerificationRepo *repository.EmailVerificationRepository
	emailService          *email.EmailService
	appConfig             *config.AppConfig
}

// NewTenantEmailVerificationUsecase creates a new email verification usecase
func NewTenantEmailVerificationUsecase(
	tenantRepo *repository.TenantRepository,
	emailVerificationRepo *repository.EmailVerificationRepository,
	emailService *email.EmailService,
	appConfig *config.AppConfig,
) *TenantEmailVerificationUsecase {
	return &TenantEmailVerificationUsecase{
		tenantRepo:            tenantRepo,
		emailVerificationRepo: emailVerificationRepo,
		emailService:          emailService,
		appConfig:             appConfig,
	}
}

// VerifyEmail verifies a tenant's email using a token
func (u *TenantEmailVerificationUsecase) VerifyEmail(ctx context.Context, token string) error {
	// Get the verification record
	verification, err := u.emailVerificationRepo.GetByToken(ctx, token)
	if err != nil {
		return errors.New("invalid verification token")
	}

	// Check if token is already verified
	if verification.IsVerified {
		return errors.New("email already verified")
	}

	// Check if token is expired
	if verification.IsExpired() {
		return errors.New("verification token has expired")
	}

	// Mark the email as verified
	err = u.emailVerificationRepo.MarkAsVerified(ctx, token)
	if err != nil {
		return err
	}

	log.Printf("Email verified successfully for tenant ID: %d", verification.TenantID)
	return nil
}

// ResendVerificationEmail creates a new verification token and sends it to the tenant
func (u *TenantEmailVerificationUsecase) ResendVerificationEmail(ctx context.Context, email string) error {
	// Get the tenant by email
	tenant, err := u.tenantRepo.GetByEmail(ctx, email)
	if err != nil {
		// Don't reveal that the email doesn't exist
		return nil
	}

	// Check if the email is already verified
	if tenant.IsVerified {
		return errors.New("email already verified")
	}

	// Invalidate existing tokens
	err = u.emailVerificationRepo.InvalidateAllForEmail(ctx, email)
	if err != nil {
		return err
	}

	// Create new verification token
	verification, err := u.emailVerificationRepo.CreateVerification(ctx, tenant.ID, email)
	if err != nil {
		return err
	}

	// Send verification email
	if u.emailService != nil {
		err = u.emailService.SendVerificationEmail(
			tenant.Email,
			tenant.Name,
			verification.Token,
			u.appConfig.Email.BaseURL,
		)
		if err != nil {
			log.Printf("Error sending verification email: %v", err)
			// Continue even if email sending fails
		}
	} else {
		log.Printf("Email service not configured, skipping email send")
	}

	return nil
}

// GetEmailVerificationStatus checks if a tenant's email is verified
func (u *TenantEmailVerificationUsecase) GetEmailVerificationStatus(ctx context.Context, tenantID int) (bool, error) {
	tenant, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return false, err
	}
	return tenant.IsVerified, nil
}
