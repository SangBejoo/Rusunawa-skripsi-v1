package document

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

var (
	ErrDocumentNotFound     = errors.New("document not found")
	ErrDocumentAlreadyExist = errors.New("document already exists")
	ErrInvalidDocumentType  = errors.New("invalid document type")
)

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

// CreateDocument creates a new document
func (r *DocumentRepository) CreateDocument(ctx context.Context, document *entity.Document) (*entity.Document, error) {
	query := `
		INSERT INTO tenant_documents (
			tenant_id, doc_type_id, file_url, file_name, file_type, content,
			is_image, image_width, image_height, status, notes, uploaded_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		) RETURNING doc_id, created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		document.TenantID, document.DocTypeID, document.FileURL, document.FileName,
		document.FileType, document.Content, document.IsImage, document.ImageWidth,
		document.ImageHeight, document.Status, document.Notes, document.UploadedAt,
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
		       d.content, d.is_image, d.image_width,
		       d.image_height, d.thumbnail_url, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       u.id, u.full_name
		FROM tenant_documents d
		LEFT JOIN users u ON d.approved_by = u.id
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
		&document.Content, &document.IsImage, &document.ImageWidth,
		&document.ImageHeight, &document.ThumbnailURL, &document.Status,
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

	whereClause := "WHERE d.tenant_id = $1"
	args := []interface{}{tenantID}
	paramIndex := 2

	if docTypeID > 0 {
		whereClause += fmt.Sprintf(" AND d.doc_type_id = $%d", paramIndex)
		args = append(args, docTypeID)
		paramIndex++
	}

	countQuery := `SELECT COUNT(*) FROM tenant_documents d ` + whereClause

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT d.doc_id, d.tenant_id, d.doc_type_id,
		       d.file_url, d.file_name, d.file_type,
		       d.content, d.is_image, d.image_width,
		       d.image_height, d.thumbnail_url, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       dt.name as doc_type_name
		FROM tenant_documents d
		LEFT JOIN document_types dt ON d.doc_type_id = dt.doc_type_id
		` + whereClause + `
		ORDER BY d.created_at DESC
		LIMIT $` + fmt.Sprintf("%d", paramIndex) + ` OFFSET $` + fmt.Sprintf("%d", paramIndex+1) + `
	`
	args = append(args, limit, offset)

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
			&doc.Content, &doc.IsImage, &doc.ImageWidth,
			&doc.ImageHeight, &doc.ThumbnailURL, &doc.Status,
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
			image_width = $7,
			image_height = $8,
			updated_at = NOW()
		WHERE doc_id = $9 AND tenant_id = $10
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		document.DocTypeID, document.FileName, document.FileType, document.Content,
		document.Notes, document.IsImage, document.ImageWidth, document.ImageHeight,
		document.DocID, document.TenantID,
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
			content, is_image, image_width, image_height, thumbnail_url, status,
			notes, approved_by, approved_at, uploaded_at, created_at, updated_at
	`

	var document entity.Document
	var approvedBy sql.NullInt64
	var approvedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, status, notes, reviewerID, docID).Scan(
		&document.DocID, &document.TenantID, &document.DocTypeID,
		&document.FileURL, &document.FileName, &document.FileType,
		&document.Content, &document.IsImage, &document.ImageWidth,
		&document.ImageHeight, &document.ThumbnailURL, &document.Status,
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
		       d.content, d.is_image, d.image_width,
		       d.image_height, d.thumbnail_url, d.status,
		       d.notes, d.approved_by, d.approved_at,
		       d.uploaded_at, d.created_at, d.updated_at,
		       dt.name as doc_type_name,
		       t.tenant_id, t.user_id, u.full_name as tenant_name
		FROM tenant_documents d
		LEFT JOIN document_types dt ON d.doc_type_id = dt.doc_type_id
		LEFT JOIN tenants t ON d.tenant_id = t.tenant_id
		LEFT JOIN users u ON t.user_id = u.id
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
			&doc.Content, &doc.IsImage, &doc.ImageWidth,
			&doc.ImageHeight, &doc.ThumbnailURL, &doc.Status,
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

// GetDocumentType gets a document type by ID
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
