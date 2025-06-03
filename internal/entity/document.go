package entity

import (
	"strconv"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Document represents a tenant document in the system
type Document struct {
	ID           string    `db:"id" json:"id"`
	TenantID     string    `db:"tenant_id" json:"tenant_id"`
	FileName     string    `db:"file_name" json:"file_name"`
	FileType     string    `db:"file_type" json:"file_type"`
	DocumentType string    `db:"document_type" json:"document_type"`
	Status       string    `db:"status" json:"status"`
	Content      []byte    `db:"content" json:"-"` // Store content directly in DB
	DocumentURL  string    `db:"-" json:"-"`       // No longer needed
	Notes        string    `db:"notes" json:"notes"`
	ApprovedBy   string    `db:"approved_by" json:"approved_by"`
	ApprovedAt   time.Time `db:"approved_at" json:"approved_at"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	Approver     *User     `db:"-" json:"approver,omitempty"`
}

// ToProto converts a Document entity to a Document proto message
func (d *Document) ToProto() *base.Document {
	if d == nil {
		return nil
	}

	// Convert string IDs to int32 with better error handling
	var tenantId int32
	if id, err := strconv.ParseInt(d.TenantID, 10, 32); err == nil {
		tenantId = int32(id)
	}

	// For doc_id, try to parse as int if possible
	var docId int32
	if id, err := strconv.ParseInt(d.ID, 10, 32); err == nil {
		docId = int32(id)
	}

	doc := &base.Document{
		DocId:    docId,
		TenantId: tenantId,
		FileName: d.FileName,
		FileType: d.FileType,
		DocumentType: &base.DocumentType{
			Name: d.DocumentType,
		},
		Status:     d.Status,
		Notes:      d.Notes,
		ApprovedBy: d.ApprovedBy,
		CreatedAt:  timestamppb.New(d.CreatedAt),
		UpdatedAt:  timestamppb.New(d.UpdatedAt),
	}

	// Only include content if available
	if len(d.Content) > 0 {
		// To avoid sending large binary data, we could optionally set a flag instead
		// doc.IsImage = (d.FileType == "image/jpeg" || d.FileType == "image/png")
		doc.Content = d.Content
	}

	// Add approved_at if available
	if !d.ApprovedAt.IsZero() {
		doc.ApprovedAt = timestamppb.New(d.ApprovedAt)
	}

	// Add approver info if available
	if d.Approver != nil {
		doc.Approver = d.Approver.ToProto()
	}

	return doc
}

// PolicyAgreement represents a tenant policy agreement
type PolicyAgreement struct {
	ID            string    `db:"id" json:"id"`
	TenantID      string    `db:"tenant_id" json:"tenant_id"`
	PolicyID      string    `db:"policy_id" json:"policy_id"`
	PolicyName    string    `db:"policy_name" json:"policy_name"`
	PolicyVersion string    `db:"policy_version" json:"policy_version"`
	Signed        bool      `db:"signed" json:"signed"`
	SignedAt      time.Time `db:"signed_at" json:"signed_at"`
	ExpiresAt     time.Time `db:"expires_at" json:"expires_at"`
}

// ToProto converts a PolicyAgreement entity to a PolicyAgreement proto message
func (p *PolicyAgreement) ToProto() *base.PolicyAgreement {
	if p == nil {
		return nil
	}

	agreement := &base.PolicyAgreement{
		Id:            p.ID,
		TenantId:      p.TenantID,
		PolicyId:      p.PolicyID,
		PolicyName:    p.PolicyName,
		PolicyVersion: p.PolicyVersion,
		Signed:        p.Signed,
	}

	if !p.SignedAt.IsZero() {
		agreement.SignedAt = timestamppb.New(p.SignedAt)
	}

	if !p.ExpiresAt.IsZero() {
		agreement.ExpiresAt = timestamppb.New(p.ExpiresAt)
	}

	return agreement
}

// DocumentList represents a list of documents
type DocumentList []*Document

// ToProto converts a DocumentList to a slice of proto Document messages
func (dl DocumentList) ToProto() []*base.Document {
	if dl == nil {
		return nil
	}

	documents := make([]*base.Document, len(dl))
	for i, doc := range dl {
		documents[i] = doc.ToProto()
	}

	return documents
}
