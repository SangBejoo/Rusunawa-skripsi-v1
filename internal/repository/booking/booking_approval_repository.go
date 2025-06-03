package repository

import (
	"context"
	"database/sql"
	"errors" // Add this import for the errors package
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
	// Make sure ActedAt is set
	if approval.ActedAt.IsZero() {
		approval.ActedAt = time.Now()
	}

	query := `
		INSERT INTO booking_approvals (booking_id, approver_id, approved, comments, acted_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING approval_id
	`
	// approval.ApproverID is now an int
	err := r.db.QueryRowContext(ctx, query, approval.BookingID, approval.ApproverID, approval.Approved, approval.Comments, approval.ActedAt).Scan(&approval.ID)
	if err != nil {
		return err
	}
	return nil
}

// GetByID retrieves a booking approval by ID
func (r *BookingApprovalRepository) GetByID(ctx context.Context, id int) (*entity.BookingApproval, error) {
	query := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, ba.comments, ba.acted_at
		FROM booking_approvals ba
		WHERE ba.approval_id = $1
	`

	approval := &entity.BookingApproval{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&approval.ID,
		&approval.BookingID,
		&approval.ApproverID,
		&approval.Approved,
		&approval.Comments,
		&approval.ActedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("approval not found")
		}
		return nil, err
	}

	// Load approver details
	approverQuery := `
		SELECT u.id, u.name, u.email, u.role
		FROM users u
		WHERE u.id = $1
	`
	approver := &entity.User{}
	err = r.db.QueryRowContext(ctx, approverQuery, approval.ApproverID).Scan(
		&approver.ID,
		&approver.Name,
		&approver.Email,
		&approver.Role,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	approval.Approver = approver

	return approval, nil
}

// GetByBookingID retrieves all approvals for a booking
func (r *BookingApprovalRepository) GetByBookingID(ctx context.Context, bookingID int) ([]*entity.BookingApproval, error) {
	query := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, ba.comments, ba.acted_at
		FROM booking_approvals ba
		WHERE ba.booking_id = $1
		ORDER BY ba.acted_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var approvals []*entity.BookingApproval
	for rows.Next() {
		approval := &entity.BookingApproval{}
		err := rows.Scan(
			&approval.ID,
			&approval.BookingID,
			&approval.ApproverID,
			&approval.Approved,
			&approval.Comments,
			&approval.ActedAt,
		)
		if err != nil {
			return nil, err
		}
		approvals = append(approvals, approval)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Load approver details for each approval
	for _, approval := range approvals {
		approverQuery := `
			SELECT u.id, u.name, u.email, u.role
			FROM users u
			WHERE u.id = $1
		`
		approver := &entity.User{}
		err = r.db.QueryRowContext(ctx, approverQuery, approval.ApproverID).Scan(
			&approver.ID,
			&approver.Name,
			&approver.Email,
			&approver.Role,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			approval.Approver = approver
		}
	}

	return approvals, nil
}
