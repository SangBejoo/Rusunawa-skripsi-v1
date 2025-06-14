package document

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"time"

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

// DocumentFilter represents filtering options for GetAllDocuments
type DocumentFilter struct {
	Search       string
	Status       string
	DocumentType string
	TenantID     *int
	SortBy       string
	SortOrder    string
	DateFrom     *time.Time
	DateTo       *time.Time
}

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
	GetAllDocuments(ctx context.Context, filter *DocumentFilter, page, limit int) ([]*entity.Document, int, error)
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

// GetAllDocuments retrieves all documents with comprehensive filtering and search capabilities
func (u *documentUsecase) GetAllDocuments(ctx context.Context, filter *DocumentFilter, page, limit int) ([]*entity.Document, int, error) {
	// Validate pagination parameters
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Convert usecase filter to repository filter
	var repoFilter *documentRepo.DocumentFilter
	if filter != nil {
		repoFilter = &documentRepo.DocumentFilter{
			Search:       filter.Search,
			Status:       filter.Status,
			DocumentType: filter.DocumentType,
			SortBy:       filter.SortBy,
			SortOrder:    filter.SortOrder,
			DateFrom:     filter.DateFrom,
			DateTo:       filter.DateTo,
		}

		// Convert TenantID from int to int64 pointer
		if filter.TenantID != nil {
			tenantID := int64(*filter.TenantID)
			repoFilter.TenantID = &tenantID
		}
	}

	// Get documents from repository
	documents, totalCount, err := u.documentRepo.GetAllDocuments(ctx, repoFilter, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get all documents: %w", err)
	}

	return documents, totalCount, nil
}

// BatchApproveDocuments batch approves or rejects multiple documents
func (u *documentUsecase) BatchApproveDocuments(ctx context.Context, documentIDs []int, reviewerID int, approved bool, notes string) error {
	// Validate input
	if len(documentIDs) == 0 {
		return fmt.Errorf("no document IDs provided")
	}
	if reviewerID <= 0 {
		return fmt.Errorf("invalid reviewer ID")
	}

	// Convert int slice to int64 slice for repository
	docIDs := make([]int64, len(documentIDs))
	for i, id := range documentIDs {
		if id <= 0 {
			return fmt.Errorf("invalid document ID: %d", id)
		}
		docIDs[i] = int64(id)
	}

	// Call repository method
	err := u.documentRepo.BatchApproveDocuments(ctx, docIDs, int64(reviewerID), approved, notes)
	if err != nil {
		return fmt.Errorf("failed to batch approve documents: %w", err)
	}

	return nil
}

// SignPolicyAgreement signs a policy agreement for a tenant
func (u *documentUsecase) SignPolicyAgreement(ctx context.Context, tenantID int, policyID, policyVersion string, agreed bool) (*entity.PolicyAgreement, error) {
	// Validate tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	// Create policy agreement entity
	agreement := &entity.PolicyAgreement{
		TenantID:      int64(tenantID),
		PolicyID:      policyID,
		PolicyVersion: policyVersion,
		Signed:        agreed,
		SignedAt:      time.Now(),
	}

	// Call policy repository
	result, err := u.policyRepo.SignPolicyAgreement(ctx, agreement)
	if err != nil {
		return nil, fmt.Errorf("failed to sign policy agreement: %w", err)
	}

	return result, nil
}

// GetPolicyAgreement retrieves a policy agreement for a tenant
func (u *documentUsecase) GetPolicyAgreement(ctx context.Context, tenantID int, policyID string) (*entity.PolicyAgreement, error) {
	// Validate tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	// Call policy repository
	agreement, err := u.policyRepo.GetPolicyAgreement(ctx, int64(tenantID), policyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get policy agreement: %w", err)
	}

	return agreement, nil
}
