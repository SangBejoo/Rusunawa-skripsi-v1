package document

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"time"
	"database/sql"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
)

var (
	ErrUnauthorized        = errors.New("unauthorized access")
	ErrInvalidDocumentData = errors.New("invalid document data")
	ErrInvalidImageFormat  = errors.New("invalid image format, only JPEG and PNG are supported")
)

// Usecase defines the document usecase interface
type Usecase interface {
	// Document operations
	UploadDocument(ctx context.Context, tenantID, docTypeID int, fileName, fileType string, content []byte, description string) (*entity.Document, error)
	GetDocument(ctx context.Context, documentID int) (*entity.Document, error)
	GetTenantDocuments(ctx context.Context, tenantID int, documentType string, page, limit int) ([]*entity.Document, int, error)
	UpdateDocument(ctx context.Context, documentID, tenantID, docTypeID int, fileName string, content []byte, description string) (*entity.Document, error)
	DeleteDocument(ctx context.Context, documentID, tenantID int) error
	ReviewDocument(ctx context.Context, documentID, reviewerID int, approved bool, notes string) (*entity.Document, error)
	VerifyDocumentStatus(ctx context.Context, documentID int) (*entity.Document, error)

	// Document administration
	GetPendingDocuments(ctx context.Context, page, limit int) ([]*entity.Document, int, error)
	GetDocumentsByStatus(ctx context.Context, status string, page, limit int) ([]*entity.Document, int, error)
	BatchApproveDocuments(ctx context.Context, documentIDs []int, reviewerID int, approved bool, notes string) error

	// Policy agreement operations
	SignPolicyAgreement(ctx context.Context, tenantID int, policyID, policyVersion string, agreed bool) (*entity.PolicyAgreement, error)
	GetPolicyAgreement(ctx context.Context, tenantID int, policyID string) (*entity.PolicyAgreement, error)

	// Document image operations
	GetDocumentImage(ctx context.Context, documentID int) (*entity.Document, error)
	GetDocumentThumbnail(ctx context.Context, documentID int, size int) ([]byte, string, error)
}

type documentUsecase struct {
	documentRepo documentRepo.Repository
	policyRepo   documentRepo.PolicyRepository
	tenantRepo   tenantRepo.TenantRepository
	userRepo     userRepo.UserRepository
}

// NewDocumentUsecase creates a new document usecase
func NewDocumentUsecase(
	documentRepo documentRepo.Repository,
	policyRepo documentRepo.PolicyRepository,
	tenantRepo tenantRepo.TenantRepository,
	userRepo userRepo.UserRepository,
) Usecase {
	return &documentUsecase{
		documentRepo: documentRepo,
		policyRepo:   policyRepo,
		tenantRepo:   tenantRepo,
		userRepo:     userRepo,
	}
}

// UploadDocument uploads a document
func (u *documentUsecase) UploadDocument(ctx context.Context, tenantID, docTypeID int, fileName, fileType string, content []byte, description string) (*entity.Document, error) {
	if tenantID <= 0 || docTypeID <= 0 || len(content) == 0 {
		return nil, ErrInvalidDocumentData
	}

	// Determine if document is an image and process image metadata
	isImage := false
	var width, height int
	if strings.HasPrefix(fileType, "image/") {
		isImage = true

		// Parse image to get dimensions
		img, imgFormat, err := image.Decode(bytes.NewReader(content))
		if err == nil {
			bounds := img.Bounds()
			width = bounds.Dx()
			height = bounds.Dy()

			// Validate supported image formats
			if imgFormat != "jpeg" && imgFormat != "png" {
				return nil, ErrInvalidImageFormat
			}
		}
	}

	// Create document with proper type conversions
	doc := &entity.Document{
		TenantID:    int64(tenantID),
		DocTypeID:   int64(docTypeID),
		FileName:    sql.NullString{String: fileName, Valid: fileName != ""},
		FileType:    sql.NullString{String: fileType, Valid: fileType != ""},
		Content:     content,
		Status:      "pending", // Use string directly instead of entity.DocumentStatusPending
		Notes:       sql.NullString{String: description, Valid: description != ""},
		IsImage:     isImage,
		ImageWidth:  sql.NullInt32{Int32: int32(width), Valid: width != 0},
		ImageHeight: sql.NullInt32{Int32: int32(height), Valid: height != 0},
		UploadedAt:  time.Now(),
	}

	return u.documentRepo.CreateDocument(ctx, doc)
}

// GetDocument gets a document by ID
func (u *documentUsecase) GetDocument(ctx context.Context, documentID int) (*entity.Document, error) {
	return u.documentRepo.GetDocumentByID(ctx, int64(documentID))
}

// GetTenantDocuments gets documents by tenant ID
func (u *documentUsecase) GetTenantDocuments(ctx context.Context, tenantID int, documentType string, page, limit int) ([]*entity.Document, int, error) {
	var docTypeID int = 0

	// If document type is specified, look up the document type ID
	if documentType != "" {
		docType, err := u.getDocTypeByName(ctx, documentType)
		if err == nil && docType != nil {
			docTypeID = int(docType.DocTypeID)
		}
	}

	return u.documentRepo.GetDocumentsByTenantID(ctx, int64(tenantID), int64(docTypeID), page, limit)
}

// Helper method to get document type by name
func (u *documentUsecase) getDocTypeByName(_ context.Context, name string) (*entity.DocumentType, error) {
	// This is a simplified approach - in a real implementation,
	// you'd probably have a method to get document types by name

	// For now, handle the common document types
	if strings.EqualFold(name, "ktp") {
		return &entity.DocumentType{DocTypeID: 1, Name: "ktp"}, nil
	} else if strings.EqualFold(name, "surat_perjanjian") {
		return &entity.DocumentType{DocTypeID: 2, Name: "surat_perjanjian"}, nil
	}

	return nil, documentRepo.ErrInvalidDocumentType
}

// UpdateDocument updates a document
func (u *documentUsecase) UpdateDocument(ctx context.Context, documentID, tenantID, docTypeID int, fileName string, content []byte, description string) (*entity.Document, error) {
	// Verify document exists and belongs to tenant
	existingDoc, err := u.documentRepo.GetDocumentByID(ctx, int64(documentID))
	if err != nil {
		return nil, err
	}

	if existingDoc.TenantID != int64(tenantID) {
		return nil, ErrUnauthorized
	}

	// Only update if status is pending
	if existingDoc.Status != "pending" {
		return nil, errors.New("cannot update document with non-pending status")
	}

	// Determine if document is an image and process image metadata
	isImage := existingDoc.IsImage
	var width, height int
	fileType := existingDoc.FileType

	if len(content) > 0 && strings.HasPrefix(fileType.String, "image/") {
		isImage = true

		// Parse image to get dimensions
		img, imgFormat, err := image.Decode(bytes.NewReader(content))
		if err == nil {
			bounds := img.Bounds()
			width = bounds.Dx()
			height = bounds.Dy()

			// Validate supported image formats
			if imgFormat != "jpeg" && imgFormat != "png" {
				return nil, ErrInvalidImageFormat
			}
		}
	}

	// Update document fields
	existingDoc.DocTypeID = int64(docTypeID)
	existingDoc.FileName = sql.NullString{String: fileName, Valid: fileName != ""}
	if len(content) > 0 {
		existingDoc.Content = content
	}
	existingDoc.Notes = sql.NullString{String: description, Valid: description != ""}
	existingDoc.IsImage = isImage
	existingDoc.ImageWidth = sql.NullInt32{Int32: int32(width), Valid: width != 0}
	existingDoc.ImageHeight = sql.NullInt32{Int32: int32(height), Valid: height != 0}

	return u.documentRepo.UpdateDocument(ctx, existingDoc)
}

// DeleteDocument deletes a document
func (u *documentUsecase) DeleteDocument(ctx context.Context, documentID, tenantID int) error {
	return u.documentRepo.DeleteDocument(ctx, int64(documentID), int64(tenantID))
}

// ReviewDocument reviews a document
func (u *documentUsecase) ReviewDocument(ctx context.Context, documentID, reviewerID int, approved bool, notes string) (*entity.Document, error) {
	if documentID <= 0 || reviewerID <= 0 {
		return nil, ErrInvalidDocumentData
	}

	return u.documentRepo.ReviewDocument(ctx, int64(documentID), int64(reviewerID), approved, notes)
}

// VerifyDocumentStatus verifies document status
func (u *documentUsecase) VerifyDocumentStatus(ctx context.Context, documentID int) (*entity.Document, error) {
	return u.documentRepo.GetDocumentByID(ctx, int64(documentID))
}

// GetPendingDocuments gets pending documents
func (u *documentUsecase) GetPendingDocuments(ctx context.Context, page, limit int) ([]*entity.Document, int, error) {
	return u.documentRepo.GetPendingDocuments(ctx, page, limit)
}

// GetDocumentsByStatus gets documents by status
func (u *documentUsecase) GetDocumentsByStatus(ctx context.Context, status string, page, limit int) ([]*entity.Document, int, error) {
	return u.documentRepo.GetDocumentsByStatus(ctx, status, page, limit)
}

// BatchApproveDocuments batch approves documents
func (u *documentUsecase) BatchApproveDocuments(ctx context.Context, documentIDs []int, reviewerID int, approved bool, notes string) error {
	if len(documentIDs) == 0 || reviewerID <= 0 {
		return ErrInvalidDocumentData
	}

	// Convert []int to []int64
	documentIDs64 := make([]int64, len(documentIDs))
	for i, id := range documentIDs {
		documentIDs64[i] = int64(id)
	}
	return u.documentRepo.BatchApproveDocuments(ctx, documentIDs64, int64(reviewerID), approved, notes)
}

// SignPolicyAgreement signs a policy agreement
func (u *documentUsecase) SignPolicyAgreement(ctx context.Context, tenantID int, policyID, policyVersion string, agreed bool) (*entity.PolicyAgreement, error) {
	if tenantID <= 0 || policyID == "" || policyVersion == "" {
		return nil, ErrInvalidDocumentData
	}

	// Create policy agreement
	now := time.Now()
	expiresAt := now.AddDate(1, 0, 0) // Default expiry: 1 year

	agreement := &entity.PolicyAgreement{
		TenantID:      int64(tenantID),
		PolicyID:      policyID,
		PolicyName:    fmt.Sprintf("Policy %s", policyID),
		PolicyVersion: policyVersion,
		Signed:        agreed,
		SignedAt:      now,
		ExpiresAt:     expiresAt,
	}

	return u.policyRepo.SignPolicyAgreement(ctx, agreement)
}

// GetPolicyAgreement gets a policy agreement
func (u *documentUsecase) GetPolicyAgreement(ctx context.Context, tenantID int, policyID string) (*entity.PolicyAgreement, error) {
	if tenantID <= 0 || policyID == "" {
		return nil, ErrInvalidDocumentData
	}

	return u.policyRepo.GetPolicyAgreement(ctx, int64(tenantID), policyID)
}

// GetDocumentImage gets a document image
func (u *documentUsecase) GetDocumentImage(ctx context.Context, documentID int) (*entity.Document, error) {
	doc, err := u.documentRepo.GetDocumentByID(ctx, int64(documentID))
	if err != nil {
		return nil, err
	}

	if !doc.IsImage {
		return nil, errors.New("document is not an image")
	}

	return doc, nil
}

// GetDocumentThumbnail gets a document thumbnail
func (u *documentUsecase) GetDocumentThumbnail(ctx context.Context, documentID int, size int) ([]byte, string, error) {
	doc, err := u.documentRepo.GetDocumentByID(ctx, int64(documentID))
	if err != nil {
		return nil, "", err
	}

	if !doc.IsImage {
		return nil, "", errors.New("document is not an image")
	}

	// Use default thumbnail size if not specified
	if size <= 0 {
		size = 200
	}

	// Parse the original image
	img, format, err := image.Decode(bytes.NewReader(doc.Content))
	if err != nil {
		return nil, "", err
	}

	// Since github.com/nfnt/resize is not installed,
	// we'll use a basic approach without creating a thumbnail
	// In a real implementation, you would install the package and use it

	// Create a buffer to store the image
	buf := new(bytes.Buffer)

	switch format {
	case "jpeg":
		err = jpeg.Encode(buf, img, nil)
		if err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/jpeg", nil
	case "png":
		err = png.Encode(buf, img)
		if err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/png", nil
	default:
		return nil, "", ErrInvalidImageFormat
	}
}
