package entity

import (
	"database/sql"
	"time"
)

// DocumentStatus represents the document approval status
type DocumentStatus string

const (
	DocumentStatusPending  DocumentStatus = "pending"
	DocumentStatusApproved DocumentStatus = "approved"
	DocumentStatusRejected DocumentStatus = "rejected"
)

// DocumentType represents a document type from the document_types table
type DocumentType struct {
	DocTypeID int64  `db:"doc_type_id"`
	Name      string `db:"name"`
}

// Document represents a tenant document from the tenant_documents table
type Document struct {
	DocID        int64          `db:"doc_id"`
	TenantID     int64          `db:"tenant_id"`
	DocTypeID    int64          `db:"doc_type_id"`
	FileURL      sql.NullString `db:"file_url"`
	FileName     sql.NullString `db:"file_name"`
	FileType     sql.NullString `db:"file_type"`
	Content      []byte         `db:"content"`
	IsImage      bool           `db:"is_image"`
	ImageWidth   sql.NullInt32  `db:"image_width"`
	ImageHeight  sql.NullInt32  `db:"image_height"`
	ThumbnailURL sql.NullString `db:"thumbnail_url"`
	Status       DocumentStatus `db:"status"`
	Notes        sql.NullString `db:"notes"`
	ApprovedBy   sql.NullInt64  `db:"approved_by"`
	ApprovedAt   sql.NullTime   `db:"approved_at"`
	UploadedAt   time.Time      `db:"uploaded_at"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`

	// Relations
	Tenant   *Tenant       `db:"-"`
	DocType  *DocumentType `db:"-"`
	Approver *User         `db:"-"`
}

// PolicyAgreement represents a tenant's agreement to policies
type PolicyAgreement struct {
	ID            string    `db:"id"`
	TenantID      int64     `db:"tenant_id"`
	PolicyID      string    `db:"policy_id"`
	PolicyName    string    `db:"policy_name"`
	PolicyVersion string    `db:"policy_version"`
	Signed        bool      `db:"signed"`
	SignedAt      time.Time `db:"signed_at"`
	ExpiresAt     time.Time `db:"expires_at"`

	// Relations
	Tenant *Tenant `db:"-"`
}
