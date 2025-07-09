package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// AuthRepository handles database operations for authentication
type AuthRepository struct {
	db *sql.DB
}

// NewAuthRepository creates a new auth repository
func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

// generateSimpleResetToken creates a simple 6-digit password reset code
func generateSimpleResetToken() string {
	// Generate a random 6-digit number (100000-999999)
	return fmt.Sprintf("%06d", rand.Intn(900000)+100000)
}

// CreatePasswordReset creates a password reset token for a user
func (r *AuthRepository) CreatePasswordReset(ctx context.Context, userID int) (*entity.PasswordReset, error) {
	token := generateSimpleResetToken()         // Use simple 6-digit code instead of UUID
	expiresAt := time.Now().Add(24 * time.Hour) // Token expires in 24 hours

	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		Used:      false,
	}

	// Store in database
	query := `
		INSERT INTO password_resets (user_id, token, expires_at, used)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.ExecContext(ctx, query, reset.UserID, reset.Token, reset.ExpiresAt, reset.Used)
	if err != nil {
		return nil, err
	}

	return reset, nil
}

// GetPasswordResetByToken retrieves a password reset token
func (r *AuthRepository) GetPasswordResetByToken(ctx context.Context, token string) (*entity.PasswordReset, error) {
	query := `
		SELECT user_id, token, expires_at, used
		FROM password_resets
		WHERE token = $1
	`

	reset := &entity.PasswordReset{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&reset.UserID,
		&reset.Token,
		&reset.ExpiresAt,
		&reset.Used,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}

	return reset, nil
}

// MarkPasswordResetUsed marks a password reset token as used
func (r *AuthRepository) MarkPasswordResetUsed(ctx context.Context, token string) error {
	query := `
		UPDATE password_resets
		SET used = true
		WHERE token = $1
	`

	result, err := r.db.ExecContext(ctx, query, token)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("token not found")
	}

	return nil
}
