package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Document represents a document uploaded by a tenant
type Document struct {
	ID           string    `db:"id"`
	TenantID     string    `db:"tenant_id"`
	FileName     string    `db:"file_name"`
	FileType     string    `db:"file_type"`     // MIME type: image/jpeg, image/png, application/pdf
	DocumentType string    `db:"document_type"` // e.g., "approval", "identity", etc.
	Status       string    `db:"status"`        // "pending", "approved", "rejected"
	Content      []byte    `db:"content"`
	DocumentURL  string    `db:"document_url"`
	Notes        string    `db:"notes"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// ToProto converts a Document entity to a Document proto message
func (d *Document) ToProto() *base.Document {
	if d == nil {
		return nil
	}

	return &base.Document{
		Id:           d.ID,
		TenantId:     d.TenantID,
		FileName:     d.FileName,
		FileType:     d.FileType,
		DocumentType: d.DocumentType,
		Status:       d.Status,
		Content:      d.Content,
		DocumentUrl:  d.DocumentURL,
		Notes:        d.Notes,
		CreatedAt:    timestamppb.New(d.CreatedAt),
		UpdatedAt:    timestamppb.New(d.UpdatedAt),
	}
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

// PolicyAgreement represents a policy that has been signed by a tenant
type PolicyAgreement struct {
	ID            string    `db:"id"`
	TenantID      string    `db:"tenant_id"`
	PolicyID      string    `db:"policy_id"`
	PolicyName    string    `db:"policy_name"`
	PolicyVersion string    `db:"policy_version"`
	Signed        bool      `db:"signed"`
	SignedAt      time.Time `db:"signed_at"`
	ExpiresAt     time.Time `db:"expires_at"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

// ToProto converts a PolicyAgreement entity to a PolicyAgreement proto message
func (p *PolicyAgreement) ToProto() *base.PolicyAgreement {
	if p == nil {
		return nil
	}

	proto := &base.PolicyAgreement{
		Id:            p.ID,
		TenantId:      p.TenantID,
		PolicyId:      p.PolicyID,
		PolicyName:    p.PolicyName,
		PolicyVersion: p.PolicyVersion,
		Signed:        p.Signed,
	}

	if !p.SignedAt.IsZero() {
		proto.SignedAt = timestamppb.New(p.SignedAt)
	}

	if !p.ExpiresAt.IsZero() {
		proto.ExpiresAt = timestamppb.New(p.ExpiresAt)
	}

	return proto
}

// Policy represents a policy that tenants must agree to
type Policy struct {
	ID              string    `db:"id"`
	Name            string    `db:"name"`
	Version         string    `db:"version"`
	Content         string    `db:"content"`
	IsActive        bool      `db:"is_active"`
	RequiresSigning bool      `db:"requires_signing"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}
