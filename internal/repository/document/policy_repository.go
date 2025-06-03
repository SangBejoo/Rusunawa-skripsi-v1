package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

// PolicyRepository handles database operations for policy agreements
type PolicyRepository struct {
	db *sql.DB
}

// NewPolicyRepository creates a new policy repository
func NewPolicyRepository(db *sql.DB) *PolicyRepository {
	return &PolicyRepository{
		db: db,
	}
}

// CreatePolicyAgreement inserts a new policy agreement into the database
func (r *PolicyRepository) CreatePolicyAgreement(ctx context.Context, agreement *entity.PolicyAgreement) error {
	if agreement.ID == "" {
		agreement.ID = uuid.New().String()
	}

	if agreement.SignedAt.IsZero() {
		agreement.SignedAt = time.Now()
	}

	// Set default expiration date if not provided (1 year)
	if agreement.ExpiresAt.IsZero() {
		agreement.ExpiresAt = agreement.SignedAt.AddDate(1, 0, 0)
	}

	query := `
		INSERT INTO tenant_policy_agreements (
			agreement_id, tenant_id, policy_id, policy_name, policy_version,
			signed, signed_at, expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		agreement.ID,
		agreement.TenantID,
		agreement.PolicyID,
		agreement.PolicyName,
		agreement.PolicyVersion,
		agreement.Signed,
		agreement.SignedAt,
		agreement.ExpiresAt,
	)

	return err
}

// GetPolicyAgreement retrieves a policy agreement by tenant and policy ID
func (r *PolicyRepository) GetPolicyAgreement(ctx context.Context, tenantID, policyID string) (*entity.PolicyAgreement, error) {
	query := `
		SELECT 
			agreement_id, tenant_id, policy_id, policy_name, policy_version,
			signed, signed_at, expires_at
		FROM tenant_policy_agreements
		WHERE tenant_id = $1 AND policy_id = $2
		ORDER BY signed_at DESC
		LIMIT 1
	`

	agreement := &entity.PolicyAgreement{}
	err := r.db.QueryRowContext(ctx, query, tenantID, policyID).Scan(
		&agreement.ID,
		&agreement.TenantID,
		&agreement.PolicyID,
		&agreement.PolicyName,
		&agreement.PolicyVersion,
		&agreement.Signed,
		&agreement.SignedAt,
		&agreement.ExpiresAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("policy agreement not found")
		}
		return nil, err
	}

	return agreement, nil
}

// GetTenantPolicyAgreements retrieves all policy agreements for a tenant
func (r *PolicyRepository) GetTenantPolicyAgreements(ctx context.Context, tenantID string) ([]*entity.PolicyAgreement, error) {
	query := `
		SELECT 
			agreement_id, tenant_id, policy_id, policy_name, policy_version,
			signed, signed_at, expires_at
		FROM tenant_policy_agreements
		WHERE tenant_id = $1
		ORDER BY signed_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agreements []*entity.PolicyAgreement
	for rows.Next() {
		agreement := &entity.PolicyAgreement{}
		err := rows.Scan(
			&agreement.ID,
			&agreement.TenantID,
			&agreement.PolicyID,
			&agreement.PolicyName,
			&agreement.PolicyVersion,
			&agreement.Signed,
			&agreement.SignedAt,
			&agreement.ExpiresAt,
		)
		if err != nil {
			return nil, err
		}
		agreements = append(agreements, agreement)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return agreements, nil
}
