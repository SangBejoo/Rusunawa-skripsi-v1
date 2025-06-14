package repository

import (
	"context"
	"database/sql"
	"encoding/base64"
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
		       i.status, i.reported_at, i.resolved_at, i.image_file_url,
		       i.image_file_type, 
		       COALESCE(i.has_image_attachment, false) as has_image_attachment
		FROM issues i
		WHERE i.issue_id = $1
	`
	issue := &entity.Issue{}
	var resolvedAtNull sql.NullTime
	var imageFileURLNull, imageFileTypeNull sql.NullString
	var bookingIDNull, tenantIDNull sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&issue.IssueID,
		&bookingIDNull,
		&tenantIDNull,
		&issue.ReportedBy,
		&issue.Description,
		&issue.Status,
		&issue.ReportedAt,
		&resolvedAtNull,
		&imageFileURLNull,
		&imageFileTypeNull,
		&issue.HasImageAttachment,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("issue not found")
		}
		return nil, err
	}

	// Handle nullable fields
	if bookingIDNull.Valid {
		bookingID := int(bookingIDNull.Int32)
		issue.BookingID = &bookingID
	}

	if tenantIDNull.Valid {
		tenantID := int(tenantIDNull.Int32)
		issue.TenantID = &tenantID
	}
	if resolvedAtNull.Valid {
		issue.ResolvedAt = &resolvedAtNull.Time
	}

	// Handle image fields
	if imageFileURLNull.Valid {
		issue.ImageFileURL = imageFileURLNull.String
	} else {
		issue.ImageFileURL = ""
	}

	if imageFileTypeNull.Valid {
		issue.ImageFileType = imageFileTypeNull.String
	} else {
		issue.ImageFileType = ""
	}

	// Set deprecated thumbnail URL (always empty)
	issue.ImageThumbnailURL = ""

	// Load image content if available
	if issue.HasImageAttachment {
		imageContent, _, err := r.GetImageByIssueID(ctx, issue.IssueID)
		if err == nil {
			issue.ImageContent = imageContent
		}
	}

	// Load reporter details
	reporter, err := r.getUserByID(ctx, issue.ReportedBy)
	if err == nil {
		issue.Reporter = reporter
	}
	// Load booking details if booking ID is valid
	if issue.BookingID != nil {
		booking, err := r.getBookingByID(ctx, *issue.BookingID)
		if err == nil {
			issue.Booking = booking
		}
	}

	// Load tenant details if tenant ID is valid
	if issue.TenantID != nil {
		tenant, err := r.getTenantByID(ctx, *issue.TenantID)
		if err == nil {
			issue.Tenant = tenant
		}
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
		var bookingIDNull, tenantIDNull sql.NullInt32

		err := rows.Scan(
			&issue.IssueID,
			&bookingIDNull,
			&tenantIDNull,
			&issue.ReportedBy,
			&issue.Description,
			&issue.Status,
			&issue.ReportedAt,
			&resolvedAtNull,
		)
		if err != nil {
			return nil, 0, err
		}

		// Handle nullable fields
		if bookingIDNull.Valid {
			bookingID := int(bookingIDNull.Int32)
			issue.BookingID = &bookingID
		}

		if tenantIDNull.Valid {
			tenantID := int(tenantIDNull.Int32)
			issue.TenantID = &tenantID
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

// SaveIssueImage saves image content for an issue
func (r *IssueRepository) SaveIssueImage(ctx context.Context, issueID int, imageContent []byte, fileType string, width, height int, thumbnail []byte) error {
	// First, update the issue record to mark that it has an image
	updateIssueQuery := `
		UPDATE issues 
		SET image_file_url = $1,
			image_file_type = $2,
			has_image_attachment = true
		WHERE issue_id = $3
	`
	fileURL := "issues/" + fmt.Sprintf("%d", issueID) + "/image"

	_, err := r.db.ExecContext(
		ctx,
		updateIssueQuery,
		fileURL,
		fileType,
		issueID,
	)

	if err != nil {
		return err
	}

	// Store the actual binary content in issue_images table
	imageQuery := `
		INSERT INTO issue_images (issue_id, content, file_type, image_width, image_height, base64_thumbnail)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (issue_id) DO UPDATE
		SET content = $2, file_type = $3, image_width = $4, image_height = $5, base64_thumbnail = $6
	`

	// Convert thumbnail to base64 if provided
	var base64Thumbnail *string
	if thumbnail != nil && len(thumbnail) > 0 {
		thumbnailB64 := base64.StdEncoding.EncodeToString(thumbnail)
		base64Thumbnail = &thumbnailB64
	}

	_, err = r.db.ExecContext(
		ctx,
		imageQuery,
		issueID,
		imageContent,
		fileType,
		width,
		height,
		base64Thumbnail,
	)

	return err
}

// GetImageByIssueID retrieves image content for an issue
// All image content is now stored in the database (issue_images table)
func (r *IssueRepository) GetImageByIssueID(ctx context.Context, issueID int) ([]byte, string, error) {
	// First check if the issue has an image attachment
	checkQuery := `
		SELECT image_file_type FROM issues 
		WHERE issue_id = $1 AND has_image_attachment = true
	`

	var fileType string
	err := r.db.QueryRowContext(ctx, checkQuery, issueID).Scan(&fileType)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("issue does not have an image attachment")
		}
		return nil, "", err
	}

	// Get the actual image content from issue_images table
	imageQuery := `
		SELECT content, file_type
		FROM issue_images
		WHERE issue_id = $1
	`

	var content []byte
	var actualFileType string
	err = r.db.QueryRowContext(ctx, imageQuery, issueID).Scan(&content, &actualFileType)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("no image content found for this issue")
		}
		return nil, "", err
	}

	return content, actualFileType, nil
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
