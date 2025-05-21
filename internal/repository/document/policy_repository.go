package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

type PolicyRepository struct {
	db *sql.DB
}

func NewPolicyRepository(db *sql.DB) *PolicyRepository {
	return &PolicyRepository{
		db: db,
	}
}

// GetActivePolicy retrieves the active policy by name
func (r *PolicyRepository) GetActivePolicy(ctx context.Context, policyName string) (*entity.Policy, error) {
	query := `SELECT id, name, version, content, is_active, requires_signing, created_at, updated_at 
              FROM policies 
              WHERE name = $1 AND is_active = TRUE 
              ORDER BY version DESC 
              LIMIT 1`

	policy := &entity.Policy{}
	err := r.db.QueryRowContext(ctx, query, policyName).Scan(
		&policy.ID,
		&policy.Name,
		&policy.Version,
		&policy.Content,
		&policy.IsActive,
		&policy.RequiresSigning,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("policy not found")
		}
		return nil, err
	}

	return policy, nil
}

// GetPolicyByID retrieves a policy by ID
func (r *PolicyRepository) GetPolicyByID(ctx context.Context, id string) (*entity.Policy, error) {
	query := `SELECT id, name, version, content, is_active, requires_signing, created_at, updated_at 
              FROM policies WHERE id = $1`

	policy := &entity.Policy{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&policy.ID,
		&policy.Name,
		&policy.Version,
		&policy.Content,
		&policy.IsActive,
		&policy.RequiresSigning,
		&policy.CreatedAt,
		&policy.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("policy not found")
		}
		return nil, err
	}

	return policy, nil
}

// SignPolicy creates a new policy agreement for a tenant
func (r *PolicyRepository) SignPolicy(ctx context.Context, agreement *entity.PolicyAgreement) error {
	if agreement.ID == "" {
		agreement.ID = uuid.New().String()
	}

	now := time.Now()
	agreement.CreatedAt = now
	agreement.UpdatedAt = now

	// Check if the agreement already exists
	var exists bool
	existsQuery := `SELECT EXISTS(
		SELECT 1 FROM tenant_policy_agreements 
		WHERE tenant_id = $1 AND policy_id = $2 AND policy_version = $3
	)`

	err := r.db.QueryRowContext(ctx, existsQuery, agreement.TenantID, agreement.PolicyID, agreement.PolicyVersion).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		// Update existing agreement
		query := `UPDATE tenant_policy_agreements 
				 SET signed = $1, signed_at = $2, expires_at = $3, updated_at = $4 
				 WHERE tenant_id = $5 AND policy_id = $6 AND policy_version = $7`
		_, err := r.db.ExecContext(
			ctx,
			query,
			agreement.Signed,
			agreement.SignedAt,
			agreement.ExpiresAt,
			now,
			agreement.TenantID,
			agreement.PolicyID,
			agreement.PolicyVersion,
		)
		return err
	} else {
		// Insert new agreement
		query := `INSERT INTO tenant_policy_agreements 
				 (id, tenant_id, policy_id, policy_name, policy_version, signed, signed_at, expires_at, created_at, updated_at) 
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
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
			agreement.CreatedAt,
			agreement.UpdatedAt,
		)
		return err
	}
}

// GetPolicyAgreement retrieves a policy agreement for a tenant
func (r *PolicyRepository) GetPolicyAgreement(ctx context.Context, tenantID, policyID, version string) (*entity.PolicyAgreement, error) {
	query := `SELECT id, tenant_id, policy_id, policy_name, policy_version, signed, signed_at, expires_at, created_at, updated_at 
              FROM tenant_policy_agreements 
              WHERE tenant_id = $1 AND policy_id = $2 AND policy_version = $3`

	agreement := &entity.PolicyAgreement{}
	err := r.db.QueryRowContext(ctx, query, tenantID, policyID, version).Scan(
		&agreement.ID,
		&agreement.TenantID,
		&agreement.PolicyID,
		&agreement.PolicyName,
		&agreement.PolicyVersion,
		&agreement.Signed,
		&agreement.SignedAt,
		&agreement.ExpiresAt,
		&agreement.CreatedAt,
		&agreement.UpdatedAt,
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
	query := `SELECT id, tenant_id, policy_id, policy_name, policy_version, signed, signed_at, expires_at, created_at, updated_at 
              FROM tenant_policy_agreements 
              WHERE tenant_id = $1
              ORDER BY created_at DESC`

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
			&agreement.CreatedAt,
			&agreement.UpdatedAt,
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
