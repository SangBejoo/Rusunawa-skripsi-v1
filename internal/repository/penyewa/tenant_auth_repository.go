package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type TenantAuthRepository struct {
	db *sql.DB
}

func NewTenantAuthRepository(db *sql.DB) *TenantAuthRepository {
	return &TenantAuthRepository{
		db: db,
	}
}

// generateSimpleResetToken creates a simple 6-digit password reset code
func generateSimpleResetToken() string {
	// Generate a random 6-digit number (100000-999999)
	return fmt.Sprintf("%06d", rand.Intn(900000)+100000)
}

// CreatePasswordReset stores a password reset token for a tenant
func (r *TenantAuthRepository) CreatePasswordReset(ctx context.Context, tenantID int) (*entity.TenantPasswordReset, error) {
	reset := &entity.TenantPasswordReset{
		TenantID:  tenantID,
		Token:     generateSimpleResetToken(),     // Use simple 6-digit code instead of UUID
		ExpiresAt: time.Now().Add(24 * time.Hour), // Token valid for 24 hours
		Used:      false,
	}

	query := `INSERT INTO tenant_password_resets (tenant_id, token, expires_at, used) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(
		ctx,
		query,
		reset.TenantID,
		reset.Token,
		reset.ExpiresAt,
		reset.Used,
	)

	if err != nil {
		return nil, err
	}

	return reset, nil
}

// GetPasswordResetByToken retrieves a password reset by token for a tenant
func (r *TenantAuthRepository) GetPasswordResetByToken(ctx context.Context, token string) (*entity.TenantPasswordReset, error) {
	query := `SELECT tenant_id, token, expires_at, used FROM tenant_password_resets WHERE token = $1`

	reset := &entity.TenantPasswordReset{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&reset.TenantID,
		&reset.Token,
		&reset.ExpiresAt,
		&reset.Used,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invalid token")
		}
		return nil, err
	}

	return reset, nil
}

// MarkPasswordResetUsed marks a password reset token as used for a tenant
func (r *TenantAuthRepository) MarkPasswordResetUsed(ctx context.Context, token string) error {
	query := `UPDATE tenant_password_resets SET used = true WHERE token = $1`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}
