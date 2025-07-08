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

// DocumentListItem represents a simplified document item for list views
type DocumentListItem struct {
	DocID        int64          `json:"doc_id"`
	TenantID     int64          `json:"tenant_id"`
	TenantName   string         `json:"tenant_name"`
	TenantNIM    string         `json:"tenant_nim"`
	TenantEmail  string         `json:"tenant_email"`
	DocTypeID    int64          `json:"doc_type_id"`
	DocTypeName  string         `json:"doc_type_name"`
	FileName     sql.NullString `json:"file_name"`
	FileType     sql.NullString `json:"file_type"`
	IsImage      bool           `json:"is_image"`
	Status       DocumentStatus `json:"status"`
	StatusText   string         `json:"status_text"`
	ApprovedBy   sql.NullInt64  `json:"approved_by"`
	ApprovedAt   sql.NullTime   `json:"approved_at"`
	ApproverName string         `json:"approver_name"`
	UploadedAt   time.Time      `json:"uploaded_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	HasThumbnail bool           `json:"has_thumbnail"`
	FileSize     int64          `json:"file_size"`
}

// DocumentSummary represents document statistics for dashboard views
type DocumentSummary struct {
	TotalDocuments  int            `json:"total_documents"`
	PendingCount    int            `json:"pending_count"`
	ApprovedCount   int            `json:"approved_count"`
	RejectedCount   int            `json:"rejected_count"`
	DocumentsByType map[string]int `json:"documents_by_type"`
	RecentUploads   int            `json:"recent_uploads_24h"`
	AwaitingReview  int            `json:"awaiting_review"`
}

// GetStatusText returns a human-readable status text
func (d *Document) GetStatusText() string {
	switch d.Status {
	case DocumentStatusPending:
		return "Menunggu Persetujuan"
	case DocumentStatusApproved:
		return "Disetujui"
	case DocumentStatusRejected:
		return "Ditolak"
	default:
		return "Status Tidak Diketahui"
	}
}

// GetFileSize returns the file size in bytes
func (d *Document) GetFileSize() int64 {
	return int64(len(d.Content))
}

// HasThumbnail checks if the document has a thumbnail
func (d *Document) HasThumbnail() bool {
	return d.ThumbnailURL.Valid && d.ThumbnailURL.String != ""
}

// IsRecentUpload checks if the document was uploaded within the last 24 hours
func (d *Document) IsRecentUpload() bool {
	return time.Since(d.UploadedAt) < 24*time.Hour
}

// GetProcessingDuration returns how long the document has been in processing
func (d *Document) GetProcessingDuration() time.Duration {
	if d.Status == DocumentStatusApproved || d.Status == DocumentStatusRejected {
		if d.ApprovedAt.Valid {
			return d.ApprovedAt.Time.Sub(d.UploadedAt)
		}
	}
	return time.Since(d.UploadedAt)
}

// ToListItem converts Document to DocumentListItem for efficient list operations
func (d *Document) ToListItem() *DocumentListItem {
	item := &DocumentListItem{
		DocID:        d.DocID,
		TenantID:     d.TenantID,
		DocTypeID:    d.DocTypeID,
		FileName:     d.FileName,
		FileType:     d.FileType,
		IsImage:      d.IsImage,
		Status:       d.Status,
		StatusText:   d.GetStatusText(),
		ApprovedBy:   d.ApprovedBy,
		ApprovedAt:   d.ApprovedAt,
		UploadedAt:   d.UploadedAt,
		UpdatedAt:    d.UpdatedAt,
		HasThumbnail: d.HasThumbnail(),
		FileSize:     d.GetFileSize(),
	}

	// Set tenant information if available
	if d.Tenant != nil {
		item.TenantName = d.Tenant.Name
		item.TenantNIM = d.Tenant.GetNIMValue()
		item.TenantEmail = d.Tenant.Email
	}

	// Set document type name if available
	if d.DocType != nil {
		item.DocTypeName = d.DocType.Name
	}

	// Set approver name if available
	if d.Approver != nil {
		item.ApproverName = d.Approver.Name
	}

	return item
}
