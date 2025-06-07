package document

import (
	"context"
	"database/sql"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PolicyRepository interface defines methods for policy agreement operations
type PolicyRepository interface {
	SignPolicyAgreement(ctx context.Context, agreement *entity.PolicyAgreement) (*entity.PolicyAgreement, error)
	GetPolicyAgreement(ctx context.Context, tenantID int64, policyID string) (*entity.PolicyAgreement, error)
	GetAllPolicyTypes(ctx context.Context) ([]*entity.PolicyType, error)
}

// policyRepository implements PolicyRepository
type policyRepository struct {
	db *sql.DB
}

// NewPolicyRepository creates a new policy repository
func NewPolicyRepository(db *sql.DB) PolicyRepository {
	return &policyRepository{db: db}
}

// SignPolicyAgreement signs a policy agreement
func (r *policyRepository) SignPolicyAgreement(ctx context.Context, agreement *entity.PolicyAgreement) (*entity.PolicyAgreement, error) {
	query := `
		INSERT INTO policy_agreements (
			tenant_id, policy_id, policy_name, policy_version, 
			signed, signed_at, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		) ON CONFLICT (tenant_id, policy_id, policy_version) DO UPDATE
		SET signed = $5, signed_at = $6, expires_at = $7
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query,
		agreement.TenantID, agreement.PolicyID, agreement.PolicyName, agreement.PolicyVersion,
		agreement.Signed, agreement.SignedAt, agreement.ExpiresAt,
	).Scan(&agreement.ID)

	if err != nil {
		return nil, err
	}

	return agreement, nil
}

// GetPolicyAgreement gets a policy agreement
func (r *policyRepository) GetPolicyAgreement(ctx context.Context, tenantID int64, policyID string) (*entity.PolicyAgreement, error) {
	query := `
		SELECT id, tenant_id, policy_id, policy_name, policy_version, 
		       signed, signed_at, expires_at
		FROM policy_agreements
		WHERE tenant_id = $1 AND policy_id = $2
		ORDER BY signed_at DESC LIMIT 1
	`

	var agreement entity.PolicyAgreement
	err := r.db.QueryRowContext(ctx, query, tenantID, policyID).Scan(
		&agreement.ID, &agreement.TenantID, &agreement.PolicyID,
		&agreement.PolicyName, &agreement.PolicyVersion,
		&agreement.Signed, &agreement.SignedAt, &agreement.ExpiresAt,
	)

	if err != nil {
		return nil, err
	}

	return &agreement, nil
}

// GetAllPolicyTypes gets all policy types from the database
func (r *policyRepository) GetAllPolicyTypes(ctx context.Context) ([]*entity.PolicyType, error) {
	query := `
		SELECT id, name, version, description, is_active
		FROM policy_types
		WHERE is_active = true
		ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policyTypes []*entity.PolicyType
	for rows.Next() {
		var policyType entity.PolicyType
		err := rows.Scan(
			&policyType.ID,
			&policyType.Name,
			&policyType.Version,
			&policyType.Description,
			&policyType.IsActive,
		)
		if err != nil {
			return nil, err
		}
		policyTypes = append(policyTypes, &policyType)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// If no policy types found in the database, return default ones
	if len(policyTypes) == 0 {
		policyTypes = []*entity.PolicyType{
			{
				ID:      "privacy_policy",
				Name:    "Privacy Policy",
				Version: "1.0",
			},
			{
				ID:      "terms_of_service",
				Name:    "Terms of Service",
				Version: "1.0",
			},
		}
	}

	return policyTypes, nil
}
