package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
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
		INSERT INTO issues (
			booking_id, tenant_id, reported_by, description, status, reported_at,
			priority, category, estimated_resolution_hours, has_image_attachment
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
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
		issue.Priority,
		issue.Category,
		issue.EstimatedResolutionHours,
		issue.HasImageAttachment,
	).Scan(&issue.IssueID)

	return err
}

// GetByID retrieves an issue by ID
func (r *IssueRepository) GetByID(ctx context.Context, id int) (*entity.Issue, error) {
	query := `
		SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
		       i.status, i.reported_at, i.resolved_at, i.image_file_url,
		       i.image_file_type, 
		       COALESCE(i.has_image_attachment, false) as has_image_attachment,
		       COALESCE(i.priority, 'medium') as priority,
		       COALESCE(i.category, '') as category,
		       COALESCE(i.estimated_resolution_hours, 0) as estimated_resolution_hours,
		       i.updated_at,
		       i.assigned_to, i.assigned_at,
		       i.last_updated_by, COALESCE(i.last_update_notes, '') as last_update_notes,
		       i.completion_verified_by, i.completion_verified_at,
		       i.tenant_satisfaction_rating, COALESCE(i.tenant_feedback, '') as tenant_feedback,
		       i.actual_resolution_hours
		FROM issues i
		WHERE i.issue_id = $1
	`
	issue := &entity.Issue{}
	var resolvedAtNull, updatedAtNull, assignedAtNull, completionVerifiedAtNull sql.NullTime
	var imageFileURLNull, imageFileTypeNull sql.NullString
	var bookingIDNull, tenantIDNull, assignedToNull, lastUpdatedByNull, completionVerifiedByNull sql.NullInt32
	var tenantSatisfactionRatingNull, actualResolutionHoursNull sql.NullInt32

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
		&issue.Priority,
		&issue.Category,
		&issue.EstimatedResolutionHours,
		&updatedAtNull,
		&assignedToNull,
		&assignedAtNull,
		&lastUpdatedByNull,
		&issue.LastUpdateNotes,
		&completionVerifiedByNull,
		&completionVerifiedAtNull,
		&tenantSatisfactionRatingNull,
		&issue.TenantFeedback,
		&actualResolutionHoursNull,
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

	if updatedAtNull.Valid {
		issue.UpdatedAt = &updatedAtNull.Time
	}

	// Handle assignment fields
	if assignedToNull.Valid {
		assignedTo := int(assignedToNull.Int32)
		issue.AssignedTo = &assignedTo
	}

	if assignedAtNull.Valid {
		issue.AssignedAt = &assignedAtNull.Time
	}

	// Handle tracking fields
	if lastUpdatedByNull.Valid {
		lastUpdatedBy := int(lastUpdatedByNull.Int32)
		issue.LastUpdatedBy = &lastUpdatedBy
	}

	if completionVerifiedByNull.Valid {
		completionVerifiedBy := int(completionVerifiedByNull.Int32)
		issue.CompletionVerifiedBy = &completionVerifiedBy
	}

	if completionVerifiedAtNull.Valid {
		issue.CompletionVerifiedAt = &completionVerifiedAtNull.Time
	}

	if tenantSatisfactionRatingNull.Valid {
		rating := int(tenantSatisfactionRatingNull.Int32)
		issue.TenantSatisfactionRating = &rating
	}

	if actualResolutionHoursNull.Valid {
		hours := int(actualResolutionHoursNull.Int32)
		issue.ActualResolutionHours = &hours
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

	// Image is URL-only: ImageFileURL already loaded above.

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

	// Allow unlimited fetch when limit = 0 (for dashboard stats)
	// If limit is negative, use default of 10
	// If limit is positive, use it for pagination
	applyLimit := limit > 0
	if limit < 0 {
		limit = 10 // Default limit for negative values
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
	// Get issues with conditional pagination
	var query string
	var rows *sql.Rows

	if applyLimit {
		// Apply pagination
		query = `
			SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
			       i.status, i.reported_at, i.resolved_at,
			       COALESCE(i.priority, 'medium') as priority,
			       COALESCE(i.category, '') as category,
			       COALESCE(i.estimated_resolution_hours, 0) as estimated_resolution_hours,
			       COALESCE(i.has_image_attachment, false) as has_image_attachment
		` + baseQuery + filterQuery + `
			ORDER BY i.reported_at DESC 
			LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

		args = append(args, limit, offset)
		rows, err = r.db.QueryContext(ctx, query, args...)
	} else {
		// No pagination - return all issues
		query = `
			SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
			       i.status, i.reported_at, i.resolved_at,
			       COALESCE(i.priority, 'medium') as priority,
			       COALESCE(i.category, '') as category,
			       COALESCE(i.estimated_resolution_hours, 0) as estimated_resolution_hours,
			       COALESCE(i.has_image_attachment, false) as has_image_attachment
		` + baseQuery + filterQuery + `
			ORDER BY i.reported_at DESC`

		rows, err = r.db.QueryContext(ctx, query, args...)
	}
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
			&issue.Priority,
			&issue.Category,
			&issue.EstimatedResolutionHours,
			&issue.HasImageAttachment,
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

// ListByTenantID retrieves issues for a specific tenant with pagination and optional
// filters (status, category, assignedTo). A limit <= 0 means unlimited, matching List.
func (r *IssueRepository) ListByTenantID(ctx context.Context, tenantID int, status, category, assignedTo string, page, limit int) ([]*entity.Issue, int, error) {
	if page < 1 {
		page = 1
	}

	applyLimit := limit > 0
	if limit < 0 {
		limit = 10 // Default limit for negative values
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM issues i
		WHERE i.tenant_id = $1
	`

	args := []interface{}{tenantID}
	argIndex := 2
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND i.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	if category != "" {
		filterQuery += fmt.Sprintf(" AND i.category = $%d", argIndex)
		args = append(args, category)
		argIndex++
	}

	// The issues table has an assigned_to column; filter on it directly.
	if assignedTo != "" {
		assignedToID, err := strconv.Atoi(assignedTo)
		if err != nil || assignedToID <= 0 {
			return nil, 0, fmt.Errorf("invalid assignedTo value: %q", assignedTo)
		}
		filterQuery += fmt.Sprintf(" AND i.assigned_to = $%d", argIndex)
		args = append(args, assignedToID)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := `
		SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description,
		       i.status, i.reported_at, i.resolved_at,
		       COALESCE(i.priority, 'medium') as priority,
		       COALESCE(i.category, '') as category,
		       COALESCE(i.estimated_resolution_hours, 0) as estimated_resolution_hours,
		       COALESCE(i.has_image_attachment, false) as has_image_attachment,
		       i.assigned_to
	`
	var query string
	var rows *sql.Rows

	if applyLimit {
		query = selectQuery + baseQuery + filterQuery + `
			ORDER BY i.reported_at DESC
			LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)
		args = append(args, limit, offset)
		rows, err = r.db.QueryContext(ctx, query, args...)
	} else {
		// No pagination - return all matching issues
		query = selectQuery + baseQuery + filterQuery + `
			ORDER BY i.reported_at DESC`
		rows, err = r.db.QueryContext(ctx, query, args...)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var issues []*entity.Issue
	for rows.Next() {
		issue := &entity.Issue{}
		var resolvedAtNull sql.NullTime
		var bookingIDNull, tenantIDNull, assignedToNull sql.NullInt32

		err := rows.Scan(
			&issue.IssueID,
			&bookingIDNull,
			&tenantIDNull,
			&issue.ReportedBy,
			&issue.Description,
			&issue.Status,
			&issue.ReportedAt,
			&resolvedAtNull,
			&issue.Priority,
			&issue.Category,
			&issue.EstimatedResolutionHours,
			&issue.HasImageAttachment,
			&assignedToNull,
		)
		if err != nil {
			return nil, 0, err
		}

		if bookingIDNull.Valid {
			bookingID := int(bookingIDNull.Int32)
			issue.BookingID = &bookingID
		}

		if tenantIDNull.Valid {
			tid := int(tenantIDNull.Int32)
			issue.TenantID = &tid
		}

		if resolvedAtNull.Valid {
			issue.ResolvedAt = &resolvedAtNull.Time
		}

		if assignedToNull.Valid {
			assignedToID := int(assignedToNull.Int32)
			issue.AssignedTo = &assignedToID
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
			SET status = $1, resolved_at = $2, updated_at = NOW()
			WHERE issue_id = $3
		`
		args = []interface{}{status, resolvedAt, id}
	} else {
		query = `
			UPDATE issues 
			SET status = $1, resolved_at = NULL, updated_at = NOW()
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

// UpdatePriority updates the priority of an issue
func (r *IssueRepository) UpdatePriority(ctx context.Context, id int, priority string, updatedBy int) error {
	query := `
		UPDATE issues 
		SET priority = $1, last_updated_by = $2, updated_at = NOW()
		WHERE issue_id = $3
	`

	result, err := r.db.ExecContext(ctx, query, priority, updatedBy, id)
	if err != nil {
		return fmt.Errorf("failed to update issue priority: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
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

// SaveIssueImage stores the image URL (URL-only storage) for an issue.
func (r *IssueRepository) SaveIssueImage(ctx context.Context, issueID int, imageURL string, fileType string) error {
	updateIssueQuery := `
		UPDATE issues 
		SET image_file_url = $1,
			image_file_type = $2,
			has_image_attachment = true
		WHERE issue_id = $3
	`
	_, err := r.db.ExecContext(ctx, updateIssueQuery, imageURL, fileType, issueID)
	return err
}

// GetImageByIssueID returns the image URL for an issue (URL-only storage).
func (r *IssueRepository) GetImageByIssueID(ctx context.Context, issueID int) (string, string, error) {
	checkQuery := `
		SELECT image_file_url, image_file_type FROM issues 
		WHERE issue_id = $1 AND has_image_attachment = true
	`
	var fileURL, fileType string
	err := r.db.QueryRowContext(ctx, checkQuery, issueID).Scan(&fileURL, &fileType)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", errors.New("issue does not have an image attachment")
		}
		return "", "", err
	}
	return fileURL, fileType, nil
}

// UpdateHasImageAttachment updates the has_image_attachment field based on actual attachments
func (r *IssueRepository) UpdateHasImageAttachment(ctx context.Context, issueID int) error {
	query := `
		UPDATE issues 
		SET has_image_attachment = (
			SELECT CASE 
				WHEN COUNT(*) > 0 THEN true 
				ELSE false 
			END
			FROM issue_attachments 
			WHERE issue_id = $1 AND (is_deleted = false OR is_deleted IS NULL)
		)
		WHERE issue_id = $1
	`
	_, err := r.db.ExecContext(ctx, query, issueID)
	return err
}

// FixAllHasImageAttachmentFlags fixes the has_image_attachment field for all issues
func (r *IssueRepository) FixAllHasImageAttachmentFlags(ctx context.Context) error {
	query := `
		UPDATE issues 
		SET has_image_attachment = (
			SELECT CASE 
				WHEN COUNT(*) > 0 THEN true 
				ELSE false 
			END
			FROM issue_attachments 
			WHERE issue_attachments.issue_id = issues.issue_id 
			AND (issue_attachments.is_deleted = false OR issue_attachments.is_deleted IS NULL)
		)
	`
	_, err := r.db.ExecContext(ctx, query)
	return err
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

// Enhanced Issue Attachment Methods for Multi-Image Flow

// CreateIssueAttachment creates a new issue attachment with enhanced metadata
func (r *IssueRepository) CreateIssueAttachment(ctx context.Context, attachment *entity.IssueAttachment) error {
	query := `
		INSERT INTO issue_attachments (
			issue_id, attachment_type, filename, file_type, mime_type, file_size_bytes, 
			file_url, is_primary, status_when_uploaded,
			uploaded_by, metadata, uploaded_at, context_description
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING attachment_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		attachment.IssueID,
		attachment.AttachmentType,
		attachment.Filename,
		attachment.FileType,
		attachment.MimeType, // Add mime_type field
		attachment.FileSize,
		attachment.FileURL,   // URL-only storage
		attachment.IsPrimary, // Use the value from the entity
		"open",               // Default status when uploaded
		attachment.UploadedBy,
		attachment.Metadata,
		time.Now(),
		attachment.Description, // Add context_description field
	).Scan(&attachment.AttachmentID)

	if err != nil {
		return err
	}

	// Update has_image_attachment field for the issue
	return r.UpdateHasImageAttachment(ctx, attachment.IssueID)
}

// UpdateStatusWithAttachments updates issue status and adds attachments in a transaction
func (r *IssueRepository) UpdateStatusWithAttachments(ctx context.Context, issueID int, newStatus string, changedBy int, attachments []*entity.IssueAttachment, notes string) error {
	// Start transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get current issue status for history
	var currentStatus string
	err = tx.QueryRowContext(ctx, "SELECT status FROM issues WHERE issue_id = $1", issueID).Scan(&currentStatus)
	if err != nil {
		return fmt.Errorf("failed to get current status: %w", err)
	}
	// Update issue status with comprehensive tracking fields
	var resolvedAt *time.Time
	issueStatus := entity.IssueStatus(newStatus)

	switch issueStatus {
	case entity.IssueStatusResolved, entity.IssueStatusClosed:
		now := time.Now()
		resolvedAt = &now

		// Enhanced update for resolved/closed status
		updateQuery := `
			UPDATE issues SET 
				status = $1, 
				resolved_at = $2, 
				updated_at = NOW(),
				last_updated_by = $3,
				last_update_notes = $4,
				actual_resolution_hours = EXTRACT(EPOCH FROM (NOW() - reported_at))/3600
			WHERE issue_id = $5`

		_, err = tx.ExecContext(ctx, updateQuery, newStatus, resolvedAt, changedBy, notes, issueID)

		// If marking as resolved, set completion verification
		if issueStatus == entity.IssueStatusResolved {
			_, err = tx.ExecContext(ctx,
				"UPDATE issues SET completion_verified_by = $1, completion_verified_at = NOW() WHERE issue_id = $2",
				changedBy, issueID)
		}

	case entity.IssueStatusInProgress:
		// For in-progress, set assignment fields
		_, err = tx.ExecContext(ctx, `
			UPDATE issues SET 
				status = $1, 
				resolved_at = NULL, 
				updated_at = NOW(),
				last_updated_by = $2,
				last_update_notes = $3,
				assigned_to = $2,
				assigned_at = NOW()
			WHERE issue_id = $4`,
			newStatus, changedBy, notes, issueID)
	default:
		// Basic status update for other transitions
		_, err = tx.ExecContext(ctx, `
			UPDATE issues SET 
				status = $1, 
				resolved_at = NULL, 
				updated_at = NOW(),
				last_updated_by = $2,
				last_update_notes = $3
			WHERE issue_id = $4`,
			newStatus, changedBy, notes, issueID)
	}
	if err != nil {
		return fmt.Errorf("failed to update issue status: %w", err)
	} // Record status history
	_, err = tx.ExecContext(ctx, `
		INSERT INTO issue_status_history (issue_id, old_status, new_status, changed_by, changed_at, change_reason)
		VALUES ($1, $2, $3, $4, NOW(), $5)`,
		issueID, currentStatus, newStatus, changedBy, notes)
	if err != nil {
		return fmt.Errorf("failed to record status history: %w", err)
	}

	// Add attachments if provided
	for _, attachment := range attachments {
		attachment.IssueID = issueID
		attachment.UploadedBy = changedBy
		attachment.UploadedAt = time.Now()

		// Determine attachment type based on status transition
		attachment.AttachmentType = r.getAttachmentTypeFromStatus(newStatus)
		_, err = tx.ExecContext(ctx, `
			INSERT INTO issue_attachments (
				issue_id, attachment_type, filename, file_type, file_size_bytes, 
				file_url, is_primary,
				uploaded_by, metadata, uploaded_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			attachment.IssueID,
			attachment.AttachmentType,
			attachment.Filename,
			attachment.FileType,
			attachment.FileSize,
			attachment.FileURL,
			attachment.IsPrimary,
			attachment.UploadedBy,
			attachment.Metadata,
			attachment.UploadedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to save attachment: %w", err)
		}
	}

	// Commit transaction
	return tx.Commit()
}

// UpdateToInProgressWithAttachments updates issue to in_progress with progress images
func (r *IssueRepository) UpdateToInProgressWithAttachments(ctx context.Context, issueID int, staffID int, progressImages []*entity.IssueAttachment, progressNotes string) error {
	for _, img := range progressImages {
		img.AttachmentType = "progress"
		img.Metadata = fmt.Sprintf(`{"progress_notes": "%s", "staff_id": %d}`, progressNotes, staffID)
	}

	return r.UpdateStatusWithAttachments(ctx, issueID, string(entity.IssueStatusInProgress), staffID, progressImages, progressNotes)
}

// UpdateToResolvedWithAttachments updates issue to resolved with completion images
func (r *IssueRepository) UpdateToResolvedWithAttachments(ctx context.Context, issueID int, staffID int, completionImages []*entity.IssueAttachment, completionNotes string) error {
	for _, img := range completionImages {
		img.AttachmentType = "completion"
		img.Metadata = fmt.Sprintf(`{"completion_notes": "%s", "staff_id": %d}`, completionNotes, staffID)
	}

	return r.UpdateStatusWithAttachments(ctx, issueID, string(entity.IssueStatusResolved), staffID, completionImages, completionNotes)
}

// UpdateToClosedWithAttachments updates issue to closed with feedback images and rating
func (r *IssueRepository) UpdateToClosedWithAttachments(ctx context.Context, issueID int, tenantID int, feedbackImages []*entity.IssueAttachment, feedbackNotes string, rating int) error {
	// Start transaction for comprehensive closure update
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Update issue with closure details including tenant feedback
	_, err = tx.ExecContext(ctx, `
		UPDATE issues SET 
			status = $1, 
			resolved_at = NOW(), 
			updated_at = NOW(),
			last_updated_by = $2,
			last_update_notes = $3,
			tenant_satisfaction_rating = $4,
			tenant_feedback = $3,
			actual_resolution_hours = EXTRACT(EPOCH FROM (NOW() - reported_at))/3600
		WHERE issue_id = $5`,
		string(entity.IssueStatusClosed), tenantID, feedbackNotes, rating, issueID)
	if err != nil {
		return fmt.Errorf("failed to update issue for closure: %w", err)
	}

	// Add feedback attachments
	for _, img := range feedbackImages {
		img.IssueID = issueID
		img.UploadedBy = tenantID
		img.UploadedAt = time.Now()
		img.AttachmentType = "feedback"
		img.Metadata = fmt.Sprintf(`{"feedback_notes": "%s", "tenant_id": %d, "rating": %d}`, feedbackNotes, tenantID, rating)

		_, err = tx.ExecContext(ctx, `
			INSERT INTO issue_attachments (
				issue_id, attachment_type, filename, file_type, file_size_bytes, 
				file_url, is_primary,
				uploaded_by, metadata, uploaded_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			img.IssueID, img.AttachmentType, img.Filename, img.FileType, img.FileSize,
			img.FileURL, img.IsPrimary, img.UploadedBy, img.Metadata, img.UploadedAt)
		if err != nil {
			return fmt.Errorf("failed to save feedback attachment: %w", err)
		}
	}

	// Record status history
	_, err = tx.ExecContext(ctx, `
		INSERT INTO issue_status_history (issue_id, old_status, new_status, changed_by, changed_at, change_reason)
		VALUES ($1, 'resolved', $2, $3, NOW(), $4)`,
		issueID, string(entity.IssueStatusClosed), tenantID, feedbackNotes)
	if err != nil {
		return fmt.Errorf("failed to record closure history: %w", err)
	}

	return tx.Commit()
}

// GetAttachmentsByStatusTransition retrieves attachments for a specific status transition
func (r *IssueRepository) GetAttachmentsByStatusTransition(ctx context.Context, issueID int, attachmentType string) ([]*entity.IssueAttachment, error) {
	return r.GetIssueAttachments(ctx, issueID, attachmentType)
}

// GetIssueStatusHistory retrieves the status change history for an issue
func (r *IssueRepository) GetIssueStatusHistory(ctx context.Context, issueID int) ([]*entity.IssueStatusHistory, error) {
	query := `
		SELECT history_id, issue_id, old_status, new_status, changed_by, changed_at, change_reason
		FROM issue_status_history 
		WHERE issue_id = $1
		ORDER BY changed_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*entity.IssueStatusHistory
	for rows.Next() {
		h := &entity.IssueStatusHistory{}
		err := rows.Scan(
			&h.HistoryID,
			&h.IssueID,
			&h.OldStatus,
			&h.NewStatus,
			&h.ChangedBy,
			&h.ChangedAt,
			&h.Reason,
		)
		if err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, nil
}

// GetIssueAttachments retrieves attachments for an issue, optionally filtered by type
func (r *IssueRepository) GetIssueAttachments(ctx context.Context, issueID int, attachmentType string) ([]*entity.IssueAttachment, error) {
	query := `
		SELECT attachment_id, issue_id, attachment_type, filename, file_type, 
		       file_size_bytes, file_url, is_primary, 
		       uploaded_by, metadata, uploaded_at
		FROM issue_attachments 
		WHERE issue_id = $1 AND (is_deleted = false OR is_deleted IS NULL)
	`

	var args []interface{}
	args = append(args, issueID)

	if attachmentType != "" {
		query += " AND attachment_type = $2"
		args = append(args, attachmentType)
	}

	query += " ORDER BY uploaded_at ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attachments []*entity.IssueAttachment
	for rows.Next() {
		attachment := &entity.IssueAttachment{}
		var fileURLNull, metadataNull sql.NullString
		var uploadedByNull sql.NullInt32

		err := rows.Scan(
			&attachment.AttachmentID,
			&attachment.IssueID,
			&attachment.AttachmentType,
			&attachment.Filename,
			&attachment.FileType,
			&attachment.FileSize,
			&fileURLNull,
			&attachment.IsPrimary,
			&uploadedByNull,
			&metadataNull,
			&attachment.UploadedAt,
		)
		if err != nil {
			return nil, err
		}

		if fileURLNull.Valid {
			attachment.FileURL = fileURLNull.String
		}

		if metadataNull.Valid {
			attachment.Metadata = metadataNull.String
		}
		if uploadedByNull.Valid {
			attachment.UploadedBy = int(uploadedByNull.Int32)
		}

		attachments = append(attachments, attachment)
	}

	return attachments, rows.Err()
}

// GetIssueAttachment retrieves a single attachment by ID
func (r *IssueRepository) GetIssueAttachment(ctx context.Context, attachmentID int) (*entity.IssueAttachment, error) {
	query := `
		SELECT attachment_id, issue_id, attachment_type, filename, file_type, 
		       file_size_bytes, file_url, is_primary, 
		       uploaded_by, metadata, uploaded_at
		FROM issue_attachments 
		WHERE attachment_id = $1 AND (is_deleted = false OR is_deleted IS NULL)
	`

	attachment := &entity.IssueAttachment{}
	var fileURLNull, metadataNull sql.NullString
	var uploadedByNull sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, attachmentID).Scan(
		&attachment.AttachmentID,
		&attachment.IssueID,
		&attachment.AttachmentType,
		&attachment.Filename,
		&attachment.FileType,
		&attachment.FileSize,
		&fileURLNull,
		&attachment.IsPrimary,
		&uploadedByNull,
		&metadataNull,
		&attachment.UploadedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("attachment with ID %d not found", attachmentID)
		}
		return nil, err
	}

	if fileURLNull.Valid {
		attachment.FileURL = fileURLNull.String
	}
	if metadataNull.Valid {
		attachment.Metadata = metadataNull.String
	}
	if uploadedByNull.Valid {
		attachment.UploadedBy = int(uploadedByNull.Int32)
	}

	return attachment, nil
}

// DeleteIssueAttachment soft deletes an attachment
func (r *IssueRepository) DeleteIssueAttachment(ctx context.Context, attachmentID int) error {
	query := `
		UPDATE issue_attachments 
		SET is_deleted = true, deleted_at = NOW()
		WHERE attachment_id = $1 AND (is_deleted = false OR is_deleted IS NULL)
	`

	result, err := r.db.ExecContext(ctx, query, attachmentID)
	if err != nil {
		return fmt.Errorf("failed to delete attachment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("attachment with ID %d not found or already deleted", attachmentID)
	}

	return nil
}

// CreateIssueComment creates a new comment for an issue
func (r *IssueRepository) CreateIssueComment(ctx context.Context, comment *entity.IssueComment) error {
	query := `
		INSERT INTO issue_comments (issue_id, commented_by, comment_text, is_internal, commented_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING comment_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		comment.IssueID,
		comment.UserID,
		comment.Comment,
		comment.IsInternal,
		comment.CreatedAt,
	).Scan(&comment.CommentID)

	return err
}

// GetIssueComments retrieves comments for an issue, optionally filtered by type
func (r *IssueRepository) GetIssueComments(ctx context.Context, issueID int, commentType string) ([]*entity.IssueComment, error) {
	query := `
		SELECT comment_id, issue_id, commented_by, comment_text, is_internal, commented_at
		FROM issue_comments 
		WHERE issue_id = $1
		ORDER BY commented_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*entity.IssueComment
	for rows.Next() {
		comment := &entity.IssueComment{}
		err := rows.Scan(
			&comment.CommentID,
			&comment.IssueID,
			&comment.UserID,
			&comment.Comment,
			&comment.IsInternal,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, rows.Err()
}

// getAttachmentTypeFromStatus determines attachment type based on status
func (r *IssueRepository) getAttachmentTypeFromStatus(status string) string {
	switch entity.IssueStatus(status) {
	case entity.IssueStatusOpen:
		return "report"
	case entity.IssueStatusInProgress:
		return "progress"
	case entity.IssueStatusResolved:
		return "completion"
	case entity.IssueStatusClosed:
		return "feedback"
	default:
		return "general"
	}
}

// Enhanced methods for getting issues with attachments

// GetIssueWithAttachments retrieves an issue with all its attachments and history
func (r *IssueRepository) GetIssueWithAttachments(ctx context.Context, issueID int) (*entity.Issue, []*entity.IssueAttachment, []*entity.IssueStatusHistory, error) {
	// Get the issue
	issue, err := r.GetByID(ctx, issueID)
	if err != nil {
		return nil, nil, nil, err
	}

	// Get all attachments
	attachments, err := r.GetIssueAttachments(ctx, issueID, "")
	if err != nil {
		return nil, nil, nil, err
	}

	// Get status history
	history, err := r.GetIssueStatusHistory(ctx, issueID)
	if err != nil {
		return nil, nil, nil, err
	}

	return issue, attachments, history, nil
}

// GetIssuesWithAttachmentsSummary retrieves issues with attachment count summary
func (r *IssueRepository) GetIssuesWithAttachmentsSummary(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Issue, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query with attachment counts
	baseQuery := `
		FROM issues i
		LEFT JOIN (
			SELECT issue_id, 
				   COUNT(*) as total_attachments,
				   COUNT(CASE WHEN attachment_type = 'report' THEN 1 END) as report_attachments,
				   COUNT(CASE WHEN attachment_type = 'progress' THEN 1 END) as progress_attachments,
				   COUNT(CASE WHEN attachment_type = 'completion' THEN 1 END) as completion_attachments,
				   COUNT(CASE WHEN attachment_type = 'feedback' THEN 1 END) as feedback_attachments
			FROM issue_attachments 
			WHERE is_deleted = false
			GROUP BY issue_id
		) att ON i.issue_id = att.issue_id
		WHERE i.tenant_id = $1
	`

	// Add filters if provided
	args := []interface{}{tenantID}
	argIndex := 2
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
	// Get issues with pagination and attachment summary
	query := `
		SELECT i.issue_id, i.booking_id, i.tenant_id, i.reported_by, i.description, 
		       i.status, i.reported_at, i.resolved_at,
		       COALESCE(i.priority, 'medium') as priority,
		       COALESCE(i.category, '') as category,
		       COALESCE(i.estimated_resolution_hours, 0) as estimated_resolution_hours,
		       COALESCE(i.has_image_attachment, false) as has_image_attachment,
		       COALESCE(att.total_attachments, 0) as total_attachments,
		       COALESCE(att.report_attachments, 0) as report_attachments,
		       COALESCE(att.progress_attachments, 0) as progress_attachments,
		       COALESCE(att.completion_attachments, 0) as completion_attachments,
		       COALESCE(att.feedback_attachments, 0) as feedback_attachments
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
		var bookingIDNull, tenantIDVal sql.NullInt32
		var totalAttachments, reportAttachments, progressAttachments, completionAttachments, feedbackAttachments int
		err := rows.Scan(
			&issue.IssueID,
			&bookingIDNull,
			&tenantIDVal,
			&issue.ReportedBy,
			&issue.Description,
			&issue.Status,
			&issue.ReportedAt,
			&resolvedAtNull,
			&issue.Priority,
			&issue.Category,
			&issue.EstimatedResolutionHours,
			&issue.HasImageAttachment,
			&totalAttachments,
			&reportAttachments, &progressAttachments,
			&completionAttachments,
			&feedbackAttachments,
		)
		if err != nil {
			return nil, 0, err
		}

		// Handle nullable fields
		if bookingIDNull.Valid {
			bookingID := int(bookingIDNull.Int32)
			issue.BookingID = &bookingID
		}
		if tenantIDVal.Valid {
			tenantID := int(tenantIDVal.Int32)
			issue.TenantID = &tenantID
		}

		if resolvedAtNull.Valid {
			issue.ResolvedAt = &resolvedAtNull.Time
		}

		// Store attachment counts - you could add these to entity if needed
		// For now we'll just ignore them to keep it simple

		issues = append(issues, issue) // Store attachment counts - you could add these to entity if needed
		// For now we'll just ignore them to keep it simple

		issues = append(issues, issue)
	}

	return issues, total, nil
}

// AutoAssignIssueToStaff assigns an issue to a staff member if not already assigned
func (r *IssueRepository) AutoAssignIssueToStaff(ctx context.Context, issueID int, staffID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE issues SET 
			assigned_to = $1,
			assigned_at = NOW(),
			updated_at = NOW()
		WHERE issue_id = $2 AND assigned_to IS NULL`,
		staffID, issueID)
	return err
}

// CalculateAndUpdateResolutionTime calculates actual resolution time
func (r *IssueRepository) CalculateAndUpdateResolutionTime(ctx context.Context, issueID int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE issues SET 
			actual_resolution_hours = EXTRACT(EPOCH FROM (resolved_at - reported_at))/3600
		WHERE issue_id = $1 AND resolved_at IS NOT NULL AND actual_resolution_hours IS NULL`,
		issueID)
	return err
}

// AssignIssue assigns an issue to a user (can overwrite existing assignment)
func (r *IssueRepository) AssignIssue(ctx context.Context, issueID, assignedTo, assignedBy int, notes string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE issues SET 
			assigned_to = $1,
			assigned_at = NOW(),
			last_updated_by = $2,
			last_update_notes = $3,
			updated_at = NOW()
		WHERE issue_id = $4`,
		assignedTo, assignedBy, notes, issueID)
	return err
}
