package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

// DocumentRepository handles database operations for tenant documents
type DocumentRepository struct {
	db *sql.DB
}

// NewDocumentRepository creates a new document repository
func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{
		db: db,
	}
}

// Create inserts a new document into the database
func (r *DocumentRepository) Create(ctx context.Context, doc *entity.Document) error {
	if doc.ID == "" {
		doc.ID = uuid.New().String()
	}

	now := time.Now()
	doc.CreatedAt = now
	doc.UpdatedAt = now
	doc.Status = "pending" // Default status for new documents

	query := `
		INSERT INTO tenant_documents (
			document_id, tenant_id, file_name, file_type, document_type,
			status, content, notes, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		doc.ID,
		doc.TenantID,
		doc.FileName,
		doc.FileType,
		doc.DocumentType,
		doc.Status,
		doc.Content,
		doc.Notes,
		doc.CreatedAt,
		doc.UpdatedAt,
	)

	return err
}

// GetByID retrieves a document by ID
func (r *DocumentRepository) GetByID(ctx context.Context, id string) (*entity.Document, error) {
	query := `
		SELECT 
			document_id, tenant_id, file_name, file_type, document_type,
			status, content, notes, approved_by, approved_at,
			created_at, updated_at
		FROM tenant_documents
		WHERE document_id = $1
	`

	doc := &entity.Document{}
	var approvedByNull sql.NullString
	var approvedAtNull sql.NullTime
	var contentBytes []byte // Handle content as bytes

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&doc.ID,
		&doc.TenantID,
		&doc.FileName,
		&doc.FileType,
		&doc.DocumentType,
		&doc.Status,
		&contentBytes,
		&doc.Notes,
		&approvedByNull,
		&approvedAtNull,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("document not found")
		}
		return nil, err
	}

	// Set content if it's not too large
	doc.Content = contentBytes

	if approvedByNull.Valid {
		doc.ApprovedBy = approvedByNull.String
	}

	if approvedAtNull.Valid {
		doc.ApprovedAt = approvedAtNull.Time
	}

	// If document has been approved, fetch approver details
	if doc.Status == "approved" && doc.ApprovedBy != "" {
		approver, err := r.getApprover(ctx, doc.ApprovedBy)
		if err == nil {
			doc.Approver = approver
		}
	}

	return doc, nil
}

// getApprover fetches the user information for an approver
func (r *DocumentRepository) getApprover(ctx context.Context, userID string) (*entity.User, error) {
	query := `
		SELECT u.user_id, r.name, u.full_name, u.email, u.created_at, u.updated_at
		FROM users u
		JOIN roles r ON u.role_id = r.role_id
		WHERE u.user_id = $1
	`

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Role,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("approver not found")
		}
		return nil, err
	}

	return user, nil
}

// GetTenantDocuments retrieves documents for a specific tenant
func (r *DocumentRepository) GetTenantDocuments(ctx context.Context, tenantID, documentType string, page, limit int) ([]*entity.Document, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM tenant_documents
		WHERE tenant_id = $1
	`

	// Add filter by document type if provided
	args := []interface{}{tenantID}
	argIndex := 2
	filterQuery := ""

	if documentType != "" {
		filterQuery += " AND document_type = $" + string(rune('0'+argIndex))
		args = append(args, documentType)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get documents with pagination - don't select content to avoid large payloads
	query := `
		SELECT 
			document_id, tenant_id, file_name, file_type, document_type,
			status, notes, approved_by, approved_at,
			created_at, updated_at
	` + baseQuery + filterQuery + `
		ORDER BY created_at DESC 
		LIMIT $` + string(rune('0'+argIndex)) + ` OFFSET $` + string(rune('0'+argIndex+1))

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var documents []*entity.Document
	for rows.Next() {
		doc := &entity.Document{}
		var approvedByNull sql.NullString
		var approvedAtNull sql.NullTime

		err := rows.Scan(
			&doc.ID,
			&doc.TenantID,
			&doc.FileName,
			&doc.FileType,
			&doc.DocumentType,
			&doc.Status,
			&doc.Notes,
			&approvedByNull,
			&approvedAtNull,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if approvedByNull.Valid {
			doc.ApprovedBy = approvedByNull.String
		}

		if approvedAtNull.Valid {
			doc.ApprovedAt = approvedAtNull.Time
		}

		documents = append(documents, doc)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Fetch approver details for approved documents
	for _, doc := range documents {
		if doc.Status == "approved" && doc.ApprovedBy != "" {
			approver, err := r.getApprover(ctx, doc.ApprovedBy)
			if err == nil {
				doc.Approver = approver
			}
		}
	}

	return documents, total, nil
}

// Update updates document information
func (r *DocumentRepository) Update(ctx context.Context, doc *entity.Document) error {
	doc.UpdatedAt = time.Now()

	query := `
		UPDATE tenant_documents
		SET 
			file_name = $1,
			file_type = $2,
			document_type = $3,
			content = $4,
			notes = $5,
			updated_at = $6
		WHERE document_id = $7 AND tenant_id = $8
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		doc.FileName,
		doc.FileType,
		doc.DocumentType,
		doc.Content,
		doc.Notes,
		doc.UpdatedAt,
		doc.ID,
		doc.TenantID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("document not found or tenant ID mismatch")
	}

	return nil
}

// Delete removes a document by ID
func (r *DocumentRepository) Delete(ctx context.Context, id, tenantID string) error {
	query := `DELETE FROM tenant_documents WHERE document_id = $1 AND tenant_id = $2`

	result, err := r.db.ExecContext(ctx, query, id, tenantID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("document not found or tenant ID mismatch")
	}

	return nil
}

// UpdateStatus updates the status of a document
func (r *DocumentRepository) UpdateStatus(ctx context.Context, id string, status string, notes string, approverID string) error {
	now := time.Now()

	query := `
		UPDATE tenant_documents
		SET 
			status = $1,
			notes = $2,
			approved_by = $3,
			approved_at = $4,
			updated_at = $5
		WHERE document_id = $6
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		status,
		notes,
		approverID,
		now,
		now,
		id,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("document not found")
	}

	return nil
}
