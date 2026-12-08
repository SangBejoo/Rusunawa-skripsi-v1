package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// EmailVerificationRepository handles database operations for email verifications
type EmailVerificationRepository struct {
	db *sql.DB
}

// NewEmailVerificationRepository creates a new email verification repository
func NewEmailVerificationRepository(db *sql.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{
		db: db,
	}
}

// generateSimpleToken returns a 128-bit random verification token.
// 6-digit codes are brute-forceable online; never reintroduce them.
func generateSimpleToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	return hex.EncodeToString(b)
}

// CreateVerification creates a new email verification record
func (r *EmailVerificationRepository) CreateVerification(ctx context.Context, tenantID int, email string) (*entity.TenantEmailVerification, error) {
	verification := &entity.TenantEmailVerification{
		TenantID:   tenantID,
		Email:      email,
		Token:      generateSimpleToken(),          // Use simple 6-digit code instead of UUID
		ExpiresAt:  time.Now().Add(24 * time.Hour), // Token valid for 24 hours
		IsVerified: false,
		CreatedAt:  time.Now(),
	}

	query := `INSERT INTO tenant_email_verifications 
              (tenant_id, email, token, expires_at, is_verified, created_at) 
              VALUES ($1, $2, $3, $4, $5, $6)
              RETURNING id`

	err := r.db.QueryRowContext(
		ctx,
		query,
		verification.TenantID,
		verification.Email,
		verification.Token,
		verification.ExpiresAt,
		verification.IsVerified,
		verification.CreatedAt,
	).Scan(&verification.ID)

	if err != nil {
		return nil, err
	}

	return verification, nil
}

// GetByToken retrieves a verification record by token
func (r *EmailVerificationRepository) GetByToken(ctx context.Context, token string) (*entity.TenantEmailVerification, error) {
	query := `SELECT id, tenant_id, email, token, expires_at, is_verified, 
              COALESCE(verified_at, '1970-01-01'::timestamp with time zone) as verified_at, created_at 
              FROM tenant_email_verifications 
              WHERE token = $1`

	verification := &entity.TenantEmailVerification{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&verification.ID,
		&verification.TenantID,
		&verification.Email,
		&verification.Token,
		&verification.ExpiresAt,
		&verification.IsVerified,
		&verification.VerifiedAt,
		&verification.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("verification token not found")
		}
		return nil, err
	}

	return verification, nil
}

// MarkAsVerified marks a verification as verified
func (r *EmailVerificationRepository) MarkAsVerified(ctx context.Context, token string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Will be ignored if tx.Commit() is called

	// Get the verification record to find the tenant ID
	var tenantID int
	err = tx.QueryRowContext(ctx,
		"SELECT tenant_id FROM tenant_email_verifications WHERE token = $1",
		token,
	).Scan(&tenantID)

	if err != nil {
		return err
	}

	// Mark the verification as verified
	now := time.Now()
	_, err = tx.ExecContext(ctx,
		"UPDATE tenant_email_verifications SET is_verified = true, verified_at = $1 WHERE token = $2",
		now, token,
	)
	if err != nil {
		return err
	}

	// Update the tenant's verification status
	_, err = tx.ExecContext(ctx,
		"UPDATE tenants SET is_verified = true WHERE tenant_id = $1",
		tenantID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetActiveVerificationsByEmail gets all active verifications for an email
func (r *EmailVerificationRepository) GetActiveVerificationsByEmail(ctx context.Context, email string) ([]*entity.TenantEmailVerification, error) {
	query := `SELECT id, tenant_id, email, token, expires_at, is_verified, 
              COALESCE(verified_at, '1970-01-01'::timestamp with time zone) as verified_at, created_at 
              FROM tenant_email_verifications 
              WHERE email = $1 AND is_verified = false AND expires_at > $2`

	rows, err := r.db.QueryContext(ctx, query, email, time.Now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var verifications []*entity.TenantEmailVerification
	for rows.Next() {
		verification := &entity.TenantEmailVerification{}
		err := rows.Scan(
			&verification.ID,
			&verification.TenantID,
			&verification.Email,
			&verification.Token,
			&verification.ExpiresAt,
			&verification.IsVerified,
			&verification.VerifiedAt,
			&verification.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		verifications = append(verifications, verification)
	}

	return verifications, nil
}

// InvalidateAllForEmail invalidates all verifications for an email
func (r *EmailVerificationRepository) InvalidateAllForEmail(ctx context.Context, email string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE tenant_email_verifications SET expires_at = $1 WHERE email = $2 AND is_verified = false",
		time.Now(), email,
	)
	return err
}

// GetLatestVerificationByEmail gets the most recent verification record for an email
func (r *EmailVerificationRepository) GetLatestVerificationByEmail(ctx context.Context, email string) (*entity.TenantEmailVerification, error) {
	query := `SELECT id, tenant_id, email, token, expires_at, is_verified, 
              COALESCE(verified_at, '1970-01-01'::timestamp with time zone) as verified_at, created_at 
              FROM tenant_email_verifications 
              WHERE email = $1 
              ORDER BY created_at DESC 
              LIMIT 1`

	verification := &entity.TenantEmailVerification{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&verification.ID,
		&verification.TenantID,
		&verification.Email,
		&verification.Token,
		&verification.ExpiresAt,
		&verification.IsVerified,
		&verification.VerifiedAt,
		&verification.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no verification record found for email")
		}
		return nil, err
	}

	return verification, nil
}
