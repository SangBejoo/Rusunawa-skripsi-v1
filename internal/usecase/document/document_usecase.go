package usecase

import (
	"context"
	"errors"
	"mime"
	"path/filepath"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
)

type DocumentUsecase struct {
	documentRepo *documentRepo.DocumentRepository
	tenantRepo   *tenantRepo.TenantRepository
	policyRepo   *documentRepo.PolicyRepository
}

func NewDocumentUsecase(
	documentRepo *documentRepo.DocumentRepository,
	tenantRepo *tenantRepo.TenantRepository,
	policyRepo *documentRepo.PolicyRepository,
) *DocumentUsecase {
	return &DocumentUsecase{
		documentRepo: documentRepo,
		tenantRepo:   tenantRepo,
		policyRepo:   policyRepo,
	}
}

// UploadDocument handles document upload for a tenant
func (u *DocumentUsecase) UploadDocument(ctx context.Context, tenantID, documentType, fileName, fileType string, content []byte, description string) (*entity.Document, error) {
	// Verify tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Validate file type
	if !u.isValidFileType(fileType, fileName) {
		return nil, errors.New("invalid file type, allowed: JPG, PNG, PDF")
	}

	// Check file size (max 5MB)
	if len(content) > 5*1024*1024 {
		return nil, errors.New("file size exceeds maximum allowed (5MB)")
	}

	document := &entity.Document{
		TenantID:     tenantID,
		DocumentType: documentType,
		FileName:     fileName,
		FileType:     fileType,
		Content:      content,
		Status:       "pending", // Default status
		Notes:        description,
	}

	if err := u.documentRepo.Create(ctx, document); err != nil {
		return nil, err
	}

	return document, nil
}

// GetDocument retrieves a document by ID
func (u *DocumentUsecase) GetDocument(ctx context.Context, documentID string) (*entity.Document, error) {
	return u.documentRepo.GetByID(ctx, documentID)
}

// GetTenantDocuments retrieves all documents for a tenant
func (u *DocumentUsecase) GetTenantDocuments(ctx context.Context, tenantID string, documentType string, page, limit int) ([]*entity.Document, int, error) {
	// Verify tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, 0, errors.New("tenant not found")
	}

	return u.documentRepo.GetByTenantID(ctx, tenantID, documentType, page, limit)
}

// VerifyDocument checks the status of a document
func (u *DocumentUsecase) VerifyDocument(ctx context.Context, documentID string) (*entity.Document, error) {
	return u.documentRepo.GetByID(ctx, documentID)
}

// isValidFileType checks if the file type is allowed (JPG, PNG, PDF)
func (u *DocumentUsecase) isValidFileType(fileType, fileName string) bool {
	// If file type is provided, check against allowed types
	if fileType != "" {
		allowedTypes := map[string]bool{
			"image/jpeg":      true,
			"image/jpg":       true,
			"image/png":       true,
			"application/pdf": true,
		}
		return allowedTypes[fileType]
	}

	// If file type is not provided, try to determine from the file extension
	ext := strings.ToLower(filepath.Ext(fileName))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".pdf":  true,
	}

	if !allowedExts[ext] {
		return false
	}

	// Double check with mime type
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		return false
	}

	return strings.HasPrefix(mimeType, "image/") || strings.HasPrefix(mimeType, "application/pdf")
}
