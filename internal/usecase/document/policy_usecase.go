package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
)

type PolicyUsecase struct {
	policyRepo *documentRepo.PolicyRepository
	tenantRepo *tenantRepo.TenantRepository
}

func NewPolicyUsecase(
	policyRepo *documentRepo.PolicyRepository,
	tenantRepo *tenantRepo.TenantRepository,
) *PolicyUsecase {
	return &PolicyUsecase{
		policyRepo: policyRepo,
		tenantRepo: tenantRepo,
	}
}

// SignPolicy handles a tenant signing a policy agreement
func (u *PolicyUsecase) SignPolicy(ctx context.Context, tenantID, policyID, policyVersion string, agreed bool) (*entity.PolicyAgreement, error) {
	// Verify tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Get the policy
	policy, err := u.policyRepo.GetPolicyByID(ctx, policyID)
	if err != nil {
		return nil, err
	}

	// Verify policy version
	if policy.Version != policyVersion {
		return nil, errors.New("invalid policy version")
	}

	// Check if policy requires signing
	if !policy.RequiresSigning {
		return nil, errors.New("this policy does not require signing")
	}

	now := time.Now()
	var signedAt time.Time
	if agreed {
		signedAt = now
	}

	// Create or update the policy agreement
	agreement := &entity.PolicyAgreement{
		TenantID:      tenantID,
		PolicyID:      policyID,
		PolicyName:    policy.Name,
		PolicyVersion: policyVersion,
		Signed:        agreed,
		SignedAt:      signedAt,
		// Set expiration based on policy rules (if any)
	}

	err = u.policyRepo.SignPolicy(ctx, agreement)
	if err != nil {
		return nil, err
	}

	return agreement, nil
}

// GetPolicyAgreement retrieves a specific policy agreement for a tenant
func (u *PolicyUsecase) GetPolicyAgreement(ctx context.Context, tenantID, policyID, version string) (*entity.PolicyAgreement, error) {
	return u.policyRepo.GetPolicyAgreement(ctx, tenantID, policyID, version)
}

// GetTenantPolicyAgreements retrieves all policy agreements for a tenant
func (u *PolicyUsecase) GetTenantPolicyAgreements(ctx context.Context, tenantID string) ([]*entity.PolicyAgreement, error) {
	// Verify tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	return u.policyRepo.GetTenantPolicyAgreements(ctx, tenantID)
}
