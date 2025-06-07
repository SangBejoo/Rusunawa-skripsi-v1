package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// IssueRepository handles database operations for issues
type IssueRepository struct {
	db *sql.DB
}

// NewIssueRepository creates a new issue repository
func NewIssueRepository(db *sql.DB) *IssueRepository {
	return &IssueRepository{
		db: db,
	}
}

// Create inserts a new issue into the database
func (r *IssueRepository) Create(ctx context.Context, issue *entity.Issue) error {
	now := time.Now()
	issue.ReportedAt = now
	issue.Status = string(entity.IssueStatusOpen)

	query := `
		INSERT INTO issues (booking_id, tenant_id, reported_by, description, status, reported_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING issue_id
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		issue.BookingID,
		issue.TenantID,
		issue.ReportedBy,
		issue.Description,
		issue.Status,
		issue.ReportedAt,
	).Scan(&issue.IssueID)

	return err
}

// GetByID retrieves an issue by ID
func (r *IssueRepository) GetByID(ctx context.Context, id int) (*entity.Issue, error) {
	query := `
		SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
		       i.status, i.reported_at, i.resolved_at
		FROM issues i
		WHERE i.issue_id = $1
	`

	issue := &entity.Issue{}
	var resolvedAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&issue.IssueID,
		&issue.BookingID,
		&issue.TenantID,
		&issue.ReportedBy,
		&issue.Description,
		&issue.Status,
		&issue.ReportedAt,
		&resolvedAtNull,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("issue not found")
		}
		return nil, err
	}

	if resolvedAtNull.Valid {
		issue.ResolvedAt = &resolvedAtNull.Time
	}

	// Load reporter details
	reporter, err := r.getUserByID(ctx, issue.ReportedBy)
	if err == nil {
		issue.Reporter = reporter
	}

	// Load booking details if booking ID is valid
	booking, err := r.getBookingByID(ctx, issue.BookingID)
	if err == nil {
		issue.Booking = booking
	}

	// Load tenant details if tenant ID is valid
	tenant, err := r.getTenantByID(ctx, issue.TenantID)
	if err == nil {
		issue.Tenant = tenant
	}

	return issue, nil
}

// List retrieves issues with pagination and optional filters
func (r *IssueRepository) List(ctx context.Context, status string, page, limit int) ([]*entity.Issue, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM issues i
		WHERE 1=1
	`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND i.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get issues with pagination
	query := `
		SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
		       i.status, i.reported_at, i.resolved_at
	` + baseQuery + filterQuery + `
		ORDER BY i.reported_at DESC 
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var issues []*entity.Issue
	for rows.Next() {
		issue := &entity.Issue{}
		var resolvedAtNull sql.NullTime

		err := rows.Scan(
			&issue.IssueID,
			&issue.BookingID,
			&issue.TenantID,
			&issue.ReportedBy,
			&issue.Description,
			&issue.Status,
			&issue.ReportedAt,
			&resolvedAtNull,
		)
		if err != nil {
			return nil, 0, err
		}

		if resolvedAtNull.Valid {
			issue.ResolvedAt = &resolvedAtNull.Time
		}

		// Load reporter details
		reporter, err := r.getUserByID(ctx, int(issue.ReportedBy))
		if err == nil {
			issue.Reporter = reporter
		}

		issues = append(issues, issue)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load related data for each issue
	for _, issue := range issues {
		// Load reporter details
		reporter, err := r.getUserByID(ctx, int(issue.ReportedBy))
		if err == nil {
			issue.Reporter = reporter
		}
	}

	return issues, total, nil
}

// UpdateStatus updates the status of an issue
func (r *IssueRepository) UpdateStatus(ctx context.Context, id int, status string, resolvedAt *time.Time) error {
	var query string
	var args []interface{}

	// Convert string status to the entity.IssueStatus type if needed
	issueStatus := entity.IssueStatus(status)

	if issueStatus == entity.IssueStatusResolved || issueStatus == entity.IssueStatusClosed {
		if resolvedAt == nil {
			now := time.Now()
			resolvedAt = &now
		}

		query = `
			UPDATE issues 
			SET status = $1, resolved_at = $2
			WHERE issue_id = $3
		`
		args = []interface{}{status, resolvedAt, id}
	} else {
		query = `
			UPDATE issues 
			SET status = $1, resolved_at = NULL
			WHERE issue_id = $2
		`
		args = []interface{}{status, id}
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("issue not found")
	}

	return nil
}

// Delete removes an issue
func (r *IssueRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM issues WHERE issue_id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("issue not found")
	}

	return nil
}

// Helper methods to load related entities

func (r *IssueRepository) getUserByID(ctx context.Context, id int) (*entity.User, error) {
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

func (r *IssueRepository) getBookingByID(ctx context.Context, id int) (*entity.Booking, error) {
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.booking_id = $1
	`

	booking := &entity.Booking{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.BookingID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return booking, nil
}

func (r *IssueRepository) getTenantByID(ctx context.Context, id int) (*entity.Tenant, error) {
	query := `
		SELECT t.tenant_id, t.user_id, u.email, u.full_name as name, tt.name as tenant_type, 
			t.gender, t.phone, t.address, t.created_at, t.updated_at
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.tenant_id = $1
	`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Email,
		&tenant.Name,
		&tenant.TenantType,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return tenant, nil
}
