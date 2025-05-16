package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

// CreatePasswordReset stores a password reset token
func (r *AuthRepository) CreatePasswordReset(ctx context.Context, userID string) (*entity.PasswordReset, error) {
	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     uuid.New().String(),
		ExpiresAt: time.Now().Add(24 * time.Hour), // Token valid for 24 hours
		Used:      false,
	}

	query := `INSERT INTO password_resets (user_id, token, expires_at, used) VALUES (?, ?, ?, ?)`
	_, err := r.db.ExecContext(
		ctx,
		query,
		reset.UserID,
		reset.Token,
		reset.ExpiresAt,
		reset.Used,
	)

	if err != nil {
		return nil, err
	}

	return reset, nil
}

// GetPasswordResetByToken retrieves a password reset by token
func (r *AuthRepository) GetPasswordResetByToken(ctx context.Context, token string) (*entity.PasswordReset, error) {
	query := `SELECT user_id, token, expires_at, used FROM password_resets WHERE token = ?`

	reset := &entity.PasswordReset{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&reset.UserID,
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

// MarkPasswordResetUsed marks a password reset token as used
func (r *AuthRepository) MarkPasswordResetUsed(ctx context.Context, token string) error {
	query := `UPDATE password_resets SET used = true WHERE token = ?`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}
