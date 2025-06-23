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
		INSERT INTO issue_images (issue_id, image_content, mime_type, image_width, image_height, image_filename)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (issue_id) DO UPDATE
		SET image_content = $2, mime_type = $3, image_width = $4, image_height = $5, image_filename = $6
	`
	// Convert filename from issue ID
	filename := fmt.Sprintf("issue_%d_image", issueID)

	_, err = r.db.ExecContext(
		ctx,
		imageQuery,
		issueID,
		imageContent,
		fileType,
		width,
		height,
		filename,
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
		SELECT image_content, mime_type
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

// Enhanced Issue Attachment Methods for Multi-Image Flow

// CreateIssueAttachment creates a new issue attachment with enhanced metadata
func (r *IssueRepository) CreateIssueAttachment(ctx context.Context, attachment *entity.IssueAttachment) error {
	query := `
		INSERT INTO issue_attachments (
			issue_id, attachment_type, filename, file_type, file_size_bytes, 
			content, thumbnail, status_when_uploaded, is_primary,
			uploaded_by, metadata, uploaded_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING attachment_id
	`

	return r.db.QueryRowContext(
		ctx, query,
		attachment.IssueID,
		attachment.AttachmentType,
		attachment.Filename,
		attachment.FileType,
		attachment.FileSize,
		attachment.Content, // Store binary content directly in database
		attachment.Thumbnail,
		"open",               // Default status when uploaded for now - could get from issue
		attachment.IsPrimary, // Use the value from the entity
		attachment.UploadedBy,
		attachment.Metadata,
		time.Now(),
	).Scan(&attachment.AttachmentID)
}

// GetIssueAttachments retrieves all attachments for an issue with optional type filtering
func (r *IssueRepository) GetIssueAttachments(ctx context.Context, issueID int, attachmentType string) ([]*entity.IssueAttachment, error) {
	var query string
	var args []interface{}

	if attachmentType == "" {
		query = `
			SELECT attachment_id, issue_id, attachment_type, filename, file_type,
				   file_size_bytes, uploaded_by, uploaded_at, content, thumbnail,
				   status_when_uploaded, is_primary, metadata
			FROM issue_attachments 
			WHERE issue_id = $1
			ORDER BY uploaded_at ASC
		`
		args = []interface{}{issueID}
	} else {
		query = `
			SELECT attachment_id, issue_id, attachment_type, filename, file_type,
				   file_size_bytes, uploaded_by, uploaded_at, content, thumbnail,
				   status_when_uploaded, is_primary, metadata
			FROM issue_attachments 
			WHERE issue_id = $1 AND attachment_type = $2
			ORDER BY uploaded_at ASC
		`
		args = []interface{}{issueID, attachmentType}
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attachments []*entity.IssueAttachment
	for rows.Next() {
		attachment := &entity.IssueAttachment{}
		var metadataStr sql.NullString
		var thumbnailData sql.NullString
		var statusWhenUploaded sql.NullString
		var isPrimary sql.NullBool

		err := rows.Scan(
			&attachment.AttachmentID,
			&attachment.IssueID,
			&attachment.AttachmentType,
			&attachment.Filename,
			&attachment.FileType,
			&attachment.FileSize,
			&attachment.UploadedBy,
			&attachment.UploadedAt,
			&attachment.Content, // Binary content from database
			&thumbnailData,
			&statusWhenUploaded,
			&isPrimary,
			&metadataStr,
		)
		if err != nil {
			return nil, err
		}
		// Set metadata directly as string
		if metadataStr.Valid {
			attachment.Metadata = metadataStr.String
		}

		// Set IsPrimary field
		if isPrimary.Valid {
			attachment.IsPrimary = isPrimary.Bool
		}

		// Set storage path to indicate database storage
		attachment.StoragePath = fmt.Sprintf("database://%d", attachment.IssueID)

		attachments = append(attachments, attachment)
	}

	return attachments, nil
}

// GetIssueAttachment retrieves a specific attachment by ID
func (r *IssueRepository) GetIssueAttachment(ctx context.Context, attachmentID int) (*entity.IssueAttachment, error) {
	query := `
		SELECT attachment_id, issue_id, attachment_type, filename, file_type, 
			   file_size_bytes, uploaded_by, uploaded_at, content,
			   thumbnail, is_primary, status_when_uploaded, metadata
		FROM issue_attachments 
		WHERE attachment_id = $1
	`
	attachment := &entity.IssueAttachment{}
	var metadataStr sql.NullString
	var thumbnail sql.NullString
	var statusWhenUploaded sql.NullString

	err := r.db.QueryRowContext(ctx, query, attachmentID).Scan(
		&attachment.AttachmentID,
		&attachment.IssueID,
		&attachment.AttachmentType,
		&attachment.Filename,
		&attachment.FileType,
		&attachment.FileSize,
		&attachment.UploadedBy,
		&attachment.UploadedAt,
		&attachment.Content,
		&thumbnail,
		&attachment.IsPrimary,
		&statusWhenUploaded,
		&metadataStr,
	)

	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if metadataStr.Valid {
		attachment.Metadata = metadataStr.String
	}
	if thumbnail.Valid {
		// Convert thumbnail data if needed
		// attachment.Thumbnail = []byte(thumbnail.String)
	}

	return attachment, nil
}

// DeleteIssueAttachment soft deletes an issue attachment
func (r *IssueRepository) DeleteIssueAttachment(ctx context.Context, attachmentID int) error {
	query := `
		UPDATE issue_attachments 
		SET deleted_at = NOW() 
		WHERE attachment_id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, attachmentID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("attachment not found or already deleted")
	}

	return nil
}

// Enhanced Status History Methods

// CreateIssueStatusHistory records status changes
func (r *IssueRepository) CreateIssueStatusHistory(ctx context.Context, history *entity.IssueStatusHistory) error {
	query := `
		INSERT INTO issue_status_history (
			issue_id, old_status, new_status, changed_by, 
			change_reason, metadata, changed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING history_id
	`
	// Enhanced entity uses simplified metadata as string, not map
	metadataStr := ""

	return r.db.QueryRowContext(
		ctx, query,
		history.IssueID,
		history.OldStatus,
		history.NewStatus,
		history.ChangedBy,
		history.Reason,
		metadataStr,
		time.Now(),
	).Scan(&history.HistoryID)
}

// GetIssueStatusHistory retrieves status history for an issue
func (r *IssueRepository) GetIssueStatusHistory(ctx context.Context, issueID int) ([]*entity.IssueStatusHistory, error) {
	query := `
		SELECT h.history_id, h.issue_id, h.old_status, h.new_status,
			   h.changed_by, h.change_reason, h.metadata, h.changed_at,
			   u.name as changer_name
		FROM issue_status_history h
		LEFT JOIN users u ON h.changed_by = u.user_id
		WHERE h.issue_id = $1
		ORDER BY h.changed_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []*entity.IssueStatusHistory
	for rows.Next() {
		history := &entity.IssueStatusHistory{}
		var metadataJSON []byte
		var changerName sql.NullString

		err := rows.Scan(
			&history.HistoryID,
			&history.IssueID,
			&history.OldStatus,
			&history.NewStatus,
			&history.ChangedBy,
			&history.Reason,
			&metadataJSON,
			&history.ChangedAt,
			&changerName,
		)
		if err != nil {
			return nil, err
		}

		// Skip metadata handling for now - enhanced entity uses string metadata
		// if len(metadataJSON) > 0 {
		//     history.Metadata = string(metadataJSON)
		// }

		// For now, we don't have ChangerName in enhanced entity
		// if changerName.Valid {
		//     // Could store in Notes field if needed
		// }

		histories = append(histories, history)
	}

	return histories, nil
}

// Enhanced Comment Methods

// CreateIssueComment creates a new comment
func (r *IssueRepository) CreateIssueComment(ctx context.Context, comment *entity.IssueComment) error {
	query := `
		INSERT INTO issue_comments (
			issue_id, user_id, content, comment_type, is_internal, 
			metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING comment_id
	`
	// Enhanced entity uses simplified structure
	return r.db.QueryRowContext(
		ctx, query,
		comment.IssueID,
		comment.UserID,
		comment.Comment, // Field is called Comment, not Content
		"standard",      // Default comment type since enhanced entity doesn't have CommentType
		comment.IsInternal,
		"", // Empty metadata string
		time.Now(),
	).Scan(&comment.CommentID)
}

// GetIssueComments retrieves comments for an issue
func (r *IssueRepository) GetIssueComments(ctx context.Context, issueID int, commentType string) ([]*entity.IssueComment, error) {
	var query string
	var args []interface{}

	if commentType == "" {
		query = `
			SELECT c.comment_id, c.issue_id, c.user_id, c.content, c.comment_type,
				   c.is_internal, c.metadata, c.created_at, c.updated_at,
				   u.name as user_name, u.email as user_email
			FROM issue_comments c
			LEFT JOIN users u ON c.user_id = u.user_id
			WHERE c.issue_id = $1 AND c.deleted_at IS NULL
			ORDER BY c.created_at ASC
		`
		args = []interface{}{issueID}
	} else {
		query = `
			SELECT c.comment_id, c.issue_id, c.user_id, c.content, c.comment_type,
				   c.is_internal, c.metadata, c.created_at, c.updated_at,
				   u.name as user_name, u.email as user_email
			FROM issue_comments c
			LEFT JOIN users u ON c.user_id = u.user_id
			WHERE c.issue_id = $1 AND c.comment_type = $2 AND c.deleted_at IS NULL
			ORDER BY c.created_at ASC
		`
		args = []interface{}{issueID, commentType}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*entity.IssueComment
	for rows.Next() {
		comment := &entity.IssueComment{}
		var metadataJSON []byte
		var commentType string // temporary variable for unused field
		var userName, userEmail sql.NullString

		err := rows.Scan(
			&comment.CommentID,
			&comment.IssueID,
			&comment.UserID,
			&comment.Comment, // Correct field name
			&commentType,     // Skip this field
			&comment.IsInternal,
			&metadataJSON,
			&comment.CreatedAt,
			&comment.UpdatedAt,
			&userName, &userEmail,
		)
		if err != nil {
			return nil, err
		}

		// Skip metadata handling - enhanced entity doesn't have Metadata field
		// if len(metadataJSON) > 0 {
		//     // Could store in a custom field if needed
		// }

		// Set user info if available
		if userName.Valid && userEmail.Valid {
			comment.User = &entity.User{
				Name:  userName.String,
				Email: userEmail.String,
			}
		}

		comments = append(comments, comment)
	}

	return comments, nil
}

// Enhanced Issue Update Methods

// UpdateIssueWithTracking updates issue with enhanced tracking
func (r *IssueRepository) UpdateIssueWithTracking(ctx context.Context, issue *entity.Issue, userID int, reason string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get current issue for comparison
	currentIssue, err := r.GetByID(ctx, issue.IssueID)
	if err != nil {
		return err
	}

	// Update the issue
	updateQuery := `
		UPDATE issues 
		SET status = $2, resolved_at = $3, updated_at = NOW()
		WHERE issue_id = $1
	`

	_, err = tx.ExecContext(ctx, updateQuery, issue.IssueID, issue.Status, issue.ResolvedAt)
	if err != nil {
		return err
	}
	// Record status history if status changed
	if currentIssue.Status != issue.Status {
		// Ensure userID is valid (fallback to 1 if somehow invalid)
		if userID <= 0 {
			userID = 1 // Fallback to admin user
		}

		historyQuery := `
			INSERT INTO issue_status_history (
				issue_id, old_status, new_status, changed_by, 
				change_reason, changed_at
			) VALUES ($1, $2, $3, $4, $5, NOW())
		`

		_, err = tx.ExecContext(ctx, historyQuery,
			issue.IssueID, currentIssue.Status, issue.Status, userID, reason)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Enhanced Analytics Methods

// GetIssueAnalytics retrieves comprehensive issue analytics
func (r *IssueRepository) GetIssueAnalytics(ctx context.Context, startDate, endDate time.Time) (*entity.IssueAnalytics, error) {
	analytics := &entity.IssueAnalytics{
		ByCategory:   make(map[string]int),
		ByPriority:   make(map[string]int),
		RecentTrends: []entity.IssueTrend{},
	}

	// Get basic counts
	countsQuery := `
		SELECT 
			COUNT(*) as total_issues,
			COUNT(CASE WHEN status = 'open' THEN 1 END) as open_issues,
			COUNT(CASE WHEN status = 'resolved' THEN 1 END) as resolved_issues,
			COUNT(CASE WHEN status = 'closed' THEN 1 END) as closed_issues,
			AVG(EXTRACT(EPOCH FROM (resolved_at - reported_at))) as avg_resolution_time
		FROM issues 
		WHERE reported_at BETWEEN $1 AND $2
	`
	var avgResolutionSeconds sql.NullFloat64
	err := r.db.QueryRowContext(ctx, countsQuery, startDate, endDate).Scan(
		&analytics.TotalIssues,
		&analytics.OpenIssues,
		&analytics.ResolvedIssues,
		&analytics.ClosedIssues,
		&avgResolutionSeconds,
	)
	if err != nil {
		return nil, err
	}

	if avgResolutionSeconds.Valid {
		analytics.AvgResolutionTime = avgResolutionSeconds.Float64 / 3600 // Convert seconds to hours
	}

	return analytics, nil
}
