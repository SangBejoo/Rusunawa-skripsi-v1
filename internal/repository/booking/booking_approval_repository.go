package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// BookingApprovalRepository handles database operations for booking approvals
type BookingApprovalRepository struct {
	db *sql.DB
}

// NewBookingApprovalRepository creates a new booking approval repository
func NewBookingApprovalRepository(db *sql.DB) *BookingApprovalRepository {
	return &BookingApprovalRepository{
		db: db,
	}
}

// Create inserts a new booking approval into the database
func (r *BookingApprovalRepository) Create(ctx context.Context, approval *entity.BookingApproval) error {
	query := `
		INSERT INTO booking_approvals (booking_id, approver_id, approved, comments, acted_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING approval_id
	`

	now := time.Now()
	if approval.ActedAt.IsZero() {
		approval.ActedAt = now
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		approval.BookingID,
		approval.ApproverID,
		approval.Approved,
		approval.Comments,
		approval.ActedAt,
	).Scan(&approval.ApprovalID)

	if err != nil {
		return fmt.Errorf("failed to create booking approval: %w", err)
	}

	return nil
}

// GetByID retrieves a booking approval by ID
func (r *BookingApprovalRepository) GetByID(ctx context.Context, id int) (*entity.BookingApproval, error) {
	query := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, 
		       COALESCE(ba.comments, ''), ba.acted_at
		FROM booking_approvals ba
		WHERE ba.approval_id = $1
	`

	approval := &entity.BookingApproval{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&approval.ApprovalID,
		&approval.BookingID,
		&approval.ApproverID,
		&approval.Approved,
		&approval.Comments,
		&approval.ActedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("booking approval not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get booking approval: %w", err)
	}

	// Load approver details
	approver, err := r.getUserByID(ctx, approval.ApproverID)
	if err == nil {
		approval.Approver = approver
	}

	return approval, nil
}

// GetByBookingID gets all approvals for a booking ID
func (r *BookingApprovalRepository) GetByBookingID(ctx context.Context, bookingID int) ([]*entity.BookingApproval, error) {
	query := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, 
		       COALESCE(ba.comments, ''), ba.acted_at,
		       u.user_id, COALESCE(u.full_name, 'Unknown'), COALESCE(u.email, ''), 
		       COALESCE(r.name, 'user') as role_name
		FROM booking_approvals ba
		LEFT JOIN users u ON ba.approver_id = u.user_id
		LEFT JOIN roles r ON u.role_id = r.role_id
		WHERE ba.booking_id = $1
		ORDER BY ba.acted_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to query booking approvals: %w", err)
	}
	defer rows.Close()

	var approvals []*entity.BookingApproval
	for rows.Next() {
		approval := &entity.BookingApproval{}
		approver := &entity.User{}
		err := rows.Scan(
			&approval.ApprovalID,
			&approval.BookingID,
			&approval.ApproverID,
			&approval.Approved,
			&approval.Comments,
			&approval.ActedAt,
			&approver.ID,
			&approver.Name,
			&approver.Email,
			&approver.Role,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan booking approval: %w", err)
		}

		approval.Approver = approver
		approvals = append(approvals, approval)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating booking approvals: %w", err)
	}

	return approvals, nil
}

// Delete removes a booking approval by ID
func (r *BookingApprovalRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM booking_approvals WHERE approval_id = $1"

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete booking approval: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("booking approval not found")
	}

	return nil
}

// GetMostRecentApproval gets the most recent approval for a booking ID
func (r *BookingApprovalRepository) GetMostRecentApproval(ctx context.Context, bookingID int) (*entity.BookingApproval, error) {
	query := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, 
		       COALESCE(ba.comments, ''), ba.acted_at
		FROM booking_approvals ba
		WHERE ba.booking_id = $1
		ORDER BY ba.acted_at DESC
		LIMIT 1
	`

	approval := &entity.BookingApproval{}
	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(
		&approval.ApprovalID,
		&approval.BookingID,
		&approval.ApproverID,
		&approval.Approved,
		&approval.Comments,
		&approval.ActedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no approvals found for booking: %w", err)
		}
		return nil, fmt.Errorf("failed to get most recent approval: %w", err)
	}

	// Load approver details
	approver, err := r.getUserByID(ctx, approval.ApproverID)
	if err == nil {
		approval.Approver = approver
	}

	return approval, nil
}

// Helper methods
func (r *BookingApprovalRepository) getUserByID(ctx context.Context, id int) (*entity.User, error) {
	query := `
		SELECT u.user_id, r.name, u.full_name, u.email, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.role_id
		WHERE u.user_id = $1
	`

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Role,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}
