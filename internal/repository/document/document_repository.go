package document

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

var (
	ErrDocumentNotFound     = errors.New("document not found")
	ErrDocumentAlreadyExist = errors.New("document already exists")
	ErrInvalidDocumentType  = errors.New("invalid document type")
)

// DocumentFilter represents filtering options for GetAllDocuments
type DocumentFilter struct {
	Search       string
	Status       string
	DocumentType string
	TenantID     *int64
	SortBy       string
	SortOrder    string
	DateFrom     *time.Time
	DateTo       *time.Time
}

// Repository defines the document repository interface
type Repository interface {
	// Document operations
	CreateDocument(ctx context.Context, document *entity.Document) (*entity.Document, error)
	GetDocumentByID(ctx context.Context, docID int64) (*entity.Document, error)
	GetDocumentsByTenantID(ctx context.Context, tenantID int64, docTypeID int64, page, limit int) ([]*entity.Document, int, error)
	UpdateDocument(ctx context.Context, document *entity.Document) (*entity.Document, error)
	DeleteDocument(ctx context.Context, docID, tenantID int64) error
	ReviewDocument(ctx context.Context, docID, reviewerID int64, approved bool, notes string) (*entity.Document, error)
	GetPendingDocuments(ctx context.Context, page, limit int) ([]*entity.Document, int, error)
	GetDocumentsByStatus(ctx context.Context, status string, page, limit int) ([]*entity.Document, int, error)
	GetAllDocuments(ctx context.Context, filter *DocumentFilter, page, limit int) ([]*entity.Document, int, error)
	BatchApproveDocuments(ctx context.Context, docIDs []int64, reviewerID int64, approved bool, notes string) error
}

// DocumentRepository implements the Repository interface
type DocumentRepository struct {
	db *sql.DB
}

// NewDocumentRepository creates a new document repository
func NewDocumentRepository(db *sql.DB) Repository {
	return &DocumentRepository{db: db}
}

// NewConcreteDocumentRepository creates a new concrete document repository for usecase dependencies
func NewConcreteDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

// CreateDocument creates a new document
func (r *DocumentRepository) CreateDocument(ctx context.Context, document *entity.Document) (*entity.Document, error) {
	query := `
		INSERT INTO tenant_documents (
			tenant_id, doc_type_id, file_url, file_name, file_type, content,
			is_image, status, notes, uploaded_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		) RETURNING doc_id, created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		document.TenantID, document.DocTypeID, document.FileURL, document.FileName,
		document.FileType, document.Content, document.IsImage, document.Status,
		document.Notes, document.UploadedAt,
	).Scan(&document.DocID, &document.CreatedAt, &document.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return document, nil
}

// GetDocumentByID gets a document by ID
func (r *DocumentRepository) GetDocumentByID(ctx context.Context, docID int64) (*entity.Document, error) {
	query := `
		SELECT d.doc_id, d.tenant_id, d.doc_type_id,
		       d.file_url, d.file_name, d.file_type,
		       d.content, d.is_image, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       u.user_id, u.full_name
		FROM tenant_documents d
		LEFT JOIN users u ON d.approved_by = u.user_id
		WHERE d.doc_id = $1
	`

	var document entity.Document
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime
	var approverId sql.NullInt64
	var approverName sql.NullString
	err := r.db.QueryRowContext(ctx, query, docID).Scan(
		&document.DocID, &document.TenantID, &document.DocTypeID,
		&document.FileURL, &document.FileName, &document.FileType,
		&document.Content, &document.IsImage, &document.Status,
		&document.Notes, &approvedBy, &approvedAt,
		&document.UploadedAt, &document.CreatedAt, &document.UpdatedAt,
		&approverId, &approverName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}

	document.ApprovedBy = approvedBy
	document.ApprovedAt = approvedAt

	if approvedBy.Valid && approverId.Valid && approverName.Valid {
		// Create approver User with correct field names
		document.Approver = &entity.User{
			ID:   int(approverId.Int64),
			Name: approverName.String,
		}
	}

	// Get document type
	docType, err := r.GetDocumentType(ctx, document.DocTypeID)
	if err == nil {
		document.DocType = docType
	}

	return &document, nil
}

// GetDocumentsByTenantID gets documents by tenant ID
func (r *DocumentRepository) GetDocumentsByTenantID(ctx context.Context, tenantID int64, docTypeID int64, page, limit int) ([]*entity.Document, int, error) {
	offset := (page - 1) * limit

	// Build WHERE clause for count query
	whereClause := "WHERE d.tenant_id = $1"
	countArgs := []interface{}{tenantID}
	paramIndex := 2

	if docTypeID > 0 {
		whereClause += fmt.Sprintf(" AND d.doc_type_id = $%d", paramIndex)
		countArgs = append(countArgs, docTypeID)
		paramIndex++
	}

	// Execute count query
	countQuery := `SELECT COUNT(*) FROM tenant_documents d ` + whereClause

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Build main query with correct parameter indices
	query := `
		SELECT d.doc_id, d.tenant_id, d.doc_type_id,
		       d.file_url, d.file_name, d.file_type,
		       d.content, d.is_image, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       dt.name as doc_type_name
		FROM tenant_documents d
		LEFT JOIN document_types dt ON d.doc_type_id = dt.doc_type_id
		` + whereClause + `
		ORDER BY d.created_at DESC
		LIMIT $` + fmt.Sprintf("%d", paramIndex) + ` OFFSET $` + fmt.Sprintf("%d", paramIndex+1) + `
	`

	// Build arguments for main query (reuse countArgs and add limit/offset)
	args := make([]interface{}, len(countArgs)+2)
	copy(args, countArgs)
	args[len(countArgs)] = limit
	args[len(countArgs)+1] = offset

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	documents := []*entity.Document{}
	for rows.Next() {
		var doc entity.Document
		var docTypeName string
		var approvedBy sql.NullInt64
		var approvedAt sql.NullTime
		err := rows.Scan(
			&doc.DocID, &doc.TenantID, &doc.DocTypeID,
			&doc.FileURL, &doc.FileName, &doc.FileType,
			&doc.Content, &doc.IsImage, &doc.Status,
			&doc.Notes, &approvedBy, &approvedAt,
			&doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
			&docTypeName,
		)
		if err != nil {
			return nil, 0, err
		}

		doc.ApprovedBy = approvedBy
		doc.ApprovedAt = approvedAt

		doc.DocType = &entity.DocumentType{
			DocTypeID: doc.DocTypeID,
			Name:      docTypeName,
		}
		documents = append(documents, &doc)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return documents, total, nil
}

// UpdateDocument updates a document
func (r *DocumentRepository) UpdateDocument(ctx context.Context, document *entity.Document) (*entity.Document, error) {
	query := `
		UPDATE tenant_documents SET
			doc_type_id = $1,
			file_name = $2,
			file_type = $3,
			content = $4,
			notes = $5,
			is_image = $6,
			updated_at = NOW()
		WHERE doc_id = $7 AND tenant_id = $8
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		document.DocTypeID, document.FileName, document.FileType, document.Content,
		document.Notes, document.IsImage, document.DocID, document.TenantID,
	).Scan(&document.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}

	return document, nil
}

// DeleteDocument deletes a document
func (r *DocumentRepository) DeleteDocument(ctx context.Context, docID, tenantID int64) error {
	query := `DELETE FROM tenant_documents WHERE doc_id = $1 AND tenant_id = $2`

	result, err := r.db.ExecContext(ctx, query, docID, tenantID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrDocumentNotFound
	}

	return nil
}

// ReviewDocument reviews a document (approve/reject)
func (r *DocumentRepository) ReviewDocument(ctx context.Context, docID, reviewerID int64, approved bool, notes string) (*entity.Document, error) {
	status := entity.DocumentStatusApproved
	if !approved {
		status = entity.DocumentStatusRejected
	}

	query := `
		UPDATE tenant_documents SET
			status = $1,
			notes = $2,
			approved_by = $3,
			approved_at = NOW(),
			updated_at = NOW()
		WHERE doc_id = $4
		RETURNING doc_id, tenant_id, doc_type_id, file_url, file_name, file_type,
			content, is_image, status, notes, approved_by, approved_at, 
			uploaded_at, created_at, updated_at
	`

	var document entity.Document
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, status, notes, reviewerID, docID).Scan(
		&document.DocID, &document.TenantID, &document.DocTypeID,
		&document.FileURL, &document.FileName, &document.FileType,
		&document.Content, &document.IsImage, &document.Status,
		&document.Notes, &approvedBy, &approvedAt,
		&document.UploadedAt, &document.CreatedAt, &document.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}

	document.ApprovedBy = approvedBy
	document.ApprovedAt = approvedAt

	// Get document type
	docType, err := r.GetDocumentType(ctx, document.DocTypeID)
	if err == nil {
		document.DocType = docType
	}

	return &document, nil
}

// GetPendingDocuments gets pending documents
func (r *DocumentRepository) GetPendingDocuments(ctx context.Context, page, limit int) ([]*entity.Document, int, error) {
	return r.GetDocumentsByStatus(ctx, string(entity.DocumentStatusPending), page, limit)
}

// GetDocumentsByStatus gets documents by status
func (r *DocumentRepository) GetDocumentsByStatus(ctx context.Context, status string, page, limit int) ([]*entity.Document, int, error) {
	offset := (page - 1) * limit

	countQuery := `SELECT COUNT(*) FROM tenant_documents WHERE status = $1`

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT d.doc_id, d.tenant_id, d.doc_type_id,
		       d.file_url, d.file_name, d.file_type,
		       d.content, d.is_image, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       dt.name as doc_type_name,
		       t.tenant_id, t.user_id, u.full_name as tenant_name
		FROM tenant_documents d
		LEFT JOIN document_types dt ON d.doc_type_id = dt.doc_type_id
		LEFT JOIN tenants t ON d.tenant_id = t.tenant_id
		LEFT JOIN users u ON t.user_id = u.user_id
		WHERE d.status = $1
		ORDER BY d.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	documents := []*entity.Document{}
	for rows.Next() {
		var doc entity.Document
		var docTypeName string
		var tenantID, userID int64
		var tenantName string
		var approvedBy sql.NullInt64
		var approvedAt sql.NullTime

		err := rows.Scan(
			&doc.DocID, &doc.TenantID, &doc.DocTypeID,
			&doc.FileURL, &doc.FileName, &doc.FileType,
			&doc.Content, &doc.IsImage, &doc.Status,
			&doc.Notes, &approvedBy, &approvedAt,
			&doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
			&docTypeName, &tenantID, &userID, &tenantName,
		)
		if err != nil {
			return nil, 0, err
		}

		doc.ApprovedBy = approvedBy
		doc.ApprovedAt = approvedAt

		doc.DocType = &entity.DocumentType{
			DocTypeID: doc.DocTypeID,
			Name:      docTypeName,
		}

		// Create tenant with correct field structure
		doc.Tenant = &entity.Tenant{
			ID:     int(tenantID),
			UserID: int(userID),
			Name:   tenantName,
		}

		documents = append(documents, &doc)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return documents, total, nil
}

// GetAllDocuments retrieves all documents with advanced filtering and sorting options
func (r *DocumentRepository) GetAllDocuments(ctx context.Context, filter *DocumentFilter, page, limit int) ([]*entity.Document, int, error) {
	// Default pagination values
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

	// Calculate offset
	offset := (page - 1) * limit // Build the base query with joins - simplified for document listing
	baseQuery := `
		SELECT 
			td.doc_id, td.tenant_id, td.doc_type_id,
			td.file_url, td.file_name, td.file_type,
			td.status, td.notes, td.approved_by, td.approved_at,
			td.uploaded_at, td.created_at, td.updated_at,
			dt.name as doc_type_name,
			tu.full_name as tenant_name, COALESCE(t.nim, '') as nim, tu.email as tenant_email,
			u.full_name as approver_name, u.email as approver_email
		FROM tenant_documents td
		JOIN document_types dt ON td.doc_type_id = dt.doc_type_id
		JOIN tenants t ON td.tenant_id = t.tenant_id
		JOIN users tu ON t.user_id = tu.user_id
		LEFT JOIN users u ON td.approved_by = u.user_id
	`

	// Build WHERE conditions
	var whereConditions []string
	var args []interface{}
	argIndex := 1

	if filter != nil { // Search filter (search in tenant name, document type, or file name)
		if filter.Search != "" {
			whereConditions = append(whereConditions,
				fmt.Sprintf("(tu.full_name ILIKE $%d OR dt.name ILIKE $%d OR td.file_name ILIKE $%d)", argIndex, argIndex, argIndex))
			args = append(args, "%"+filter.Search+"%")
			argIndex++
		}

		// Status filter
		if filter.Status != "" {
			whereConditions = append(whereConditions, fmt.Sprintf("td.status = $%d", argIndex))
			args = append(args, filter.Status)
			argIndex++
		}

		// Document type filter
		if filter.DocumentType != "" {
			whereConditions = append(whereConditions, fmt.Sprintf("dt.name ILIKE $%d", argIndex))
			args = append(args, "%"+filter.DocumentType+"%")
			argIndex++
		}

		// Tenant ID filter
		if filter.TenantID != nil {
			whereConditions = append(whereConditions, fmt.Sprintf("td.tenant_id = $%d", argIndex))
			args = append(args, *filter.TenantID)
			argIndex++
		}

		// Date range filters
		if filter.DateFrom != nil {
			whereConditions = append(whereConditions, fmt.Sprintf("td.uploaded_at >= $%d", argIndex))
			args = append(args, *filter.DateFrom)
			argIndex++
		}

		if filter.DateTo != nil {
			whereConditions = append(whereConditions, fmt.Sprintf("td.uploaded_at <= $%d", argIndex))
			args = append(args, *filter.DateTo)
			argIndex++
		}
	}
	// Add WHERE clause if there are conditions
	if len(whereConditions) > 0 {
		baseQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}
	// Add ORDER BY clause
	orderBy := "td.uploaded_at DESC" // default sorting
	if filter != nil && filter.SortBy != "" {
		validSortFields := map[string]string{
			"uploaded_at": "td.uploaded_at",
			"updated_at":  "td.updated_at",
			"status":      "td.status",
			"tenant_name": "tu.full_name",
			"doc_type":    "dt.name",
		}

		if sortField, exists := validSortFields[filter.SortBy]; exists {
			sortOrder := "DESC"
			if filter.SortOrder == "asc" {
				sortOrder = "ASC"
			}
			orderBy = fmt.Sprintf("%s %s", sortField, sortOrder)
		}
	}

	baseQuery += " ORDER BY " + orderBy

	// Get total count first
	countQuery := `
		SELECT COUNT(*)
		FROM tenant_documents td
		JOIN document_types dt ON td.doc_type_id = dt.doc_type_id
		JOIN tenants t ON td.tenant_id = t.tenant_id
		JOIN users tu ON t.user_id = tu.user_id
		LEFT JOIN users u ON td.approved_by = u.user_id
	`

	if len(whereConditions) > 0 {
		countQuery += " WHERE " + strings.Join(whereConditions, " AND ")
	}

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get document count: %w", err)
	}

	// Add conditional pagination to main query
	var finalQuery string
	var rows *sql.Rows

	if applyLimit {
		// Apply pagination
		finalQuery = baseQuery + fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
		args = append(args, limit, offset)
		rows, err = r.db.QueryContext(ctx, finalQuery, args...)
	} else {
		// No pagination - return all documents
		finalQuery = baseQuery
		rows, err = r.db.QueryContext(ctx, finalQuery, args...)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get documents: %w", err)
	}
	defer rows.Close()
	documents := []*entity.Document{}
	for rows.Next() {
		var doc entity.Document
		var docTypeName string
		var tenantName, tenantNim, tenantEmail string
		var approverName, approverEmail sql.NullString
		err := rows.Scan(
			&doc.DocID, &doc.TenantID, &doc.DocTypeID,
			&doc.FileURL, &doc.FileName, &doc.FileType,
			&doc.Status, &doc.Notes, &doc.ApprovedBy, &doc.ApprovedAt,
			&doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
			&docTypeName,
			&tenantName, &tenantNim, &tenantEmail,
			&approverName, &approverEmail,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan document: %w", err)
		}

		// Set document type
		doc.DocType = &entity.DocumentType{
			DocTypeID: doc.DocTypeID,
			Name:      docTypeName,
		} // Set tenant information
		tenant := &entity.Tenant{
			ID:    int(doc.TenantID),
			Name:  tenantName,
			Email: tenantEmail,
		}
		tenant.SetNIMValue(tenantNim)
		doc.Tenant = tenant // Set approver information if exists
		if doc.ApprovedBy.Valid && approverName.Valid && approverEmail.Valid {
			doc.Approver = &entity.User{
				ID:    int(doc.ApprovedBy.Int64),
				Name:  approverName.String,
				Email: approverEmail.String,
			}
		}

		documents = append(documents, &doc)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate documents: %w", err)
	}
	return documents, totalCount, nil
}

// BatchApproveDocuments batch approves or rejects documents
func (r *DocumentRepository) BatchApproveDocuments(ctx context.Context, docIDs []int64, reviewerID int64, approved bool, notes string) error {
	status := entity.DocumentStatusApproved
	if !approved {
		status = entity.DocumentStatusRejected
	}

	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
	}()

	// For PostgreSQL, you need to convert the docIDs slice to a PostgreSQL array
	// Since standard database/sql doesn't support arrays directly, we'll use string formatting
	// This is a simplified approach and might need proper escaping in production

	placeholders := ""
	args := make([]interface{}, 0, len(docIDs))
	for i, id := range docIDs {
		if i > 0 {
			placeholders += ","
		}
		placeholders += fmt.Sprintf("$%d", i+4)
		args = append(args, id)
	}

	query := fmt.Sprintf(`
		UPDATE tenant_documents SET
			status = $1,
			notes = $2,
			approved_by = $3,
			approved_at = NOW(),
			updated_at = NOW()
		WHERE doc_id IN (%s)
	`, placeholders)

	// Prepend status, notes, reviewerID to args
	args = append([]interface{}{status, notes, reviewerID}, args...)

	_, err = tx.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetDocumentType gets a document type by ID (helper method)
func (r *DocumentRepository) GetDocumentType(ctx context.Context, docTypeID int64) (*entity.DocumentType, error) {
	query := `
		SELECT doc_type_id, name
		FROM document_types 
		WHERE doc_type_id = $1
	`

	var docType entity.DocumentType
	err := r.db.QueryRowContext(ctx, query, docTypeID).Scan(
		&docType.DocTypeID,
		&docType.Name,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrInvalidDocumentType
		}
		return nil, err
	}

	return &docType, nil
}
