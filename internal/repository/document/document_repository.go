package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/google/uuid"
)

type DocumentRepository struct {
	db *sql.DB
}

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

	// Default status is "pending" if not specified
	if doc.Status == "" {
		doc.Status = "pending"
	}

	query := `INSERT INTO tenant_documents 
		(id, tenant_id, file_name, file_type, document_type, status, content, document_url, notes, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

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
		doc.DocumentURL,
		doc.Notes,
		doc.CreatedAt,
		doc.UpdatedAt,
	)
	return err
}

// GetByID retrieves a document by ID
func (r *DocumentRepository) GetByID(ctx context.Context, id string) (*entity.Document, error) {
	query := `SELECT 
		id, tenant_id, file_name, file_type, document_type, status, 
		content, document_url, notes, created_at, updated_at 
		FROM tenant_documents WHERE id = $1`

	doc := &entity.Document{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&doc.ID,
		&doc.TenantID,
		&doc.FileName,
		&doc.FileType,
		&doc.DocumentType,
		&doc.Status,
		&doc.Content,
		&doc.DocumentURL,
		&doc.Notes,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("document not found")
		}
		return nil, err
	}

	return doc, nil
}

// GetByTenantID retrieves documents for a specific tenant with pagination
func (r *DocumentRepository) GetByTenantID(ctx context.Context, tenantID string, documentType string, page, limit int) ([]*entity.Document, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base queries with tenant_id filter
	countQuery := `SELECT COUNT(*) FROM tenant_documents WHERE tenant_id = $1`
	selectQuery := `
		SELECT id, tenant_id, file_name, file_type, document_type, status, 
		document_url, notes, created_at, updated_at
		FROM tenant_documents 
		WHERE tenant_id = $1`

	// Add document_type filter if provided
	countArgs := []interface{}{tenantID}
	selectArgs := []interface{}{tenantID}
	if documentType != "" {
		countQuery += ` AND document_type = $2`
		selectQuery += ` AND document_type = $2`
		countArgs = append(countArgs, documentType)
		selectArgs = append(selectArgs, documentType)
	}

	// Complete the select query with pagination
	selectQuery += ` ORDER BY created_at DESC LIMIT $` +
		string(rune('0'+len(selectArgs)+1)) + ` OFFSET $` +
		string(rune('0'+len(selectArgs)+2))
	selectArgs = append(selectArgs, limit, offset)

	// Get total count
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get documents with pagination
	rows, err := r.db.QueryContext(ctx, selectQuery, selectArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var documents []*entity.Document
	for rows.Next() {
		doc := &entity.Document{}
		err := rows.Scan(
			&doc.ID,
			&doc.TenantID,
			&doc.FileName,
			&doc.FileType,
			&doc.DocumentType,
			&doc.Status,
			&doc.DocumentURL,
			&doc.Notes,
			&doc.CreatedAt,
			&doc.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		// Leave Content field empty when listing to reduce payload size
		documents = append(documents, doc)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return documents, total, nil
}

// UpdateStatus updates the status of a document
func (r *DocumentRepository) UpdateStatus(ctx context.Context, id string, status string, notes string) error {
	query := `UPDATE tenant_documents SET status = $1, notes = $2, updated_at = $3 WHERE id = $4`
	_, err := r.db.ExecContext(ctx, query, status, notes, time.Now(), id)
	return err
}

// Delete removes a document by ID
func (r *DocumentRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM tenant_documents WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
