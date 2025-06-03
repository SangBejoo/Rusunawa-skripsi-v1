package document

import (
	"context"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	docRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	userRepo "github.com/SangBejoo/Rusunawa/internal/repository/user"
)

// DocumentUsecase handles document-related business logic
type DocumentUsecase struct {
	documentRepo *docRepo.DocumentRepository
	policyRepo   *docRepo.PolicyRepository
	tenantRepo   *tenantRepo.TenantRepository
	userRepo     *userRepo.UserRepository
}

// NewDocumentUsecase creates a new document usecase
func NewDocumentUsecase(
	documentRepo *docRepo.DocumentRepository,
	policyRepo *docRepo.PolicyRepository,
	tenantRepo *tenantRepo.TenantRepository,
	userRepo *userRepo.UserRepository,
) *DocumentUsecase {
	return &DocumentUsecase{
		documentRepo: documentRepo,
		policyRepo:   policyRepo,
		tenantRepo:   tenantRepo,
		userRepo:     userRepo,
	}
}

// UploadDocument uploads a document for a tenant
func (u *DocumentUsecase) UploadDocument(ctx context.Context, tenantID, documentType, fileName, fileType string, content []byte, description string) (*entity.Document, error) {
	// Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Validate document type
	if !isValidDocumentType(documentType) {
		return nil, errors.New("invalid document type")
	}

	// Create document record with content stored directly
	doc := &entity.Document{
		TenantID:     tenantID,
		FileName:     fileName,
		FileType:     fileType,
		DocumentType: documentType,
		Status:       "pending", // Default status
		Content:      content,   // Store content directly in the database
		Notes:        description,
	}

	// Save to database
	if err := u.documentRepo.Create(ctx, doc); err != nil {
		return nil, errors.New("failed to create document record")
	}

	// Don't return the content in the response to avoid large payloads
	doc.Content = nil

	return doc, nil
}

// GetDocument retrieves a document by ID
func (u *DocumentUsecase) GetDocument(ctx context.Context, documentID string) (*entity.Document, error) {
	doc, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	return doc, nil
}

// GetTenantDocuments retrieves documents for a specific tenant
func (u *DocumentUsecase) GetTenantDocuments(ctx context.Context, tenantID, documentType string, page, limit int) ([]*entity.Document, int, error) {
	// Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, 0, errors.New("tenant not found")
	}

	return u.documentRepo.GetTenantDocuments(ctx, tenantID, documentType, page, limit)
}

// UpdateDocument updates document information
func (u *DocumentUsecase) UpdateDocument(ctx context.Context, documentID, tenantID, documentType, fileName string, content []byte, description string) (*entity.Document, error) {
	// Get existing document
	doc, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	// Verify ownership
	if doc.TenantID != tenantID {
		return nil, errors.New("access denied: tenant ID mismatch")
	}

	// Check status - only allow updates to pending documents
	if doc.Status != "pending" {
		return nil, errors.New("cannot update document: only pending documents can be modified")
	}

	// Update document fields if provided
	if documentType != "" {
		if !isValidDocumentType(documentType) {
			return nil, errors.New("invalid document type")
		}
		doc.DocumentType = documentType
	}

	if fileName != "" {
		doc.FileName = fileName
	}

	if description != "" {
		doc.Notes = description
	}

	// Update content if provided - fix the nil check
	if len(content) > 0 {
		doc.Content = content
	}

	// Update database record
	if err := u.documentRepo.Update(ctx, doc); err != nil {
		return nil, errors.New("failed to update document record")
	}

	// Don't return the content in the response
	doc.Content = nil

	return doc, nil
}

// DeleteDocument removes a document
func (u *DocumentUsecase) DeleteDocument(ctx context.Context, documentID, tenantID string) error {
	// Get existing document
	doc, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return err
	}

	// Verify ownership
	if doc.TenantID != tenantID {
		return errors.New("access denied: tenant ID mismatch")
	}

	// Check status - disallow deleting approved documents
	if doc.Status == "approved" {
		return errors.New("cannot delete approved documents")
	}

	// Delete from database
	return u.documentRepo.Delete(ctx, documentID, tenantID)
}

// ReviewDocument approves or rejects a document
func (u *DocumentUsecase) ReviewDocument(ctx context.Context, documentID, reviewerID string, approved bool, notes string) (*entity.Document, error) {
	// Get existing document
	_, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	// Verify reviewer is valid user (and has admin role)
	reviewer, err := u.userRepo.GetByID(ctx, reviewerID)
	if err != nil {
		return nil, errors.New("invalid reviewer ID")
	}

	// Check if user has admin privileges
	if !isAdminRole(reviewer.Role) {
		return nil, errors.New("access denied: reviewer must have admin privileges")
	}

	// Update document status based on approval
	status := "rejected"
	if approved {
		status = "approved"
	}

	// Update status in database
	if err := u.documentRepo.UpdateStatus(ctx, documentID, status, notes, reviewerID); err != nil {
		return nil, err
	}

	// Get updated document with approval details
	updatedDoc, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	// Don't return the content in the response
	updatedDoc.Content = nil

	return updatedDoc, nil
}

// SignPolicyAgreement creates a policy agreement for a tenant
func (u *DocumentUsecase) SignPolicyAgreement(ctx context.Context, tenantID, policyID, policyVersion string, agreed bool) (*entity.PolicyAgreement, error) {
	// Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Check for existing active agreement
	existingAgreement, err := u.policyRepo.GetPolicyAgreement(ctx, tenantID, policyID)
	if err == nil && existingAgreement != nil && existingAgreement.PolicyVersion == policyVersion && existingAgreement.Signed {
		// Already signed this version
		return existingAgreement, nil
	}

	// Create new agreement
	agreement := &entity.PolicyAgreement{
		TenantID:      tenantID,
		PolicyID:      policyID,
		PolicyName:    getPolicyName(policyID), // Helper function to get policy name
		PolicyVersion: policyVersion,
		Signed:        agreed,
		SignedAt:      time.Now(),
		ExpiresAt:     time.Now().AddDate(1, 0, 0), // Default 1 year expiry
	}

	if err := u.policyRepo.CreatePolicyAgreement(ctx, agreement); err != nil {
		return nil, errors.New("failed to create policy agreement")
	}

	return agreement, nil
}

// VerifyDocumentStatus checks the status of a document
func (u *DocumentUsecase) VerifyDocumentStatus(ctx context.Context, documentID string) (*entity.Document, error) {
	document, err := u.documentRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	// Don't return content in the response
	document.Content = nil

	return document, nil
}

// Helper functions

// isValidDocumentType checks if the document type is valid
func isValidDocumentType(docType string) bool {
	validTypes := map[string]bool{
		"approval":  true,
		"identity":  true, // KTP, identitas
		"contract":  true,
		"payment":   true,
		"residence": true,
		"academic":  true,
		"other":     true,
	}

	return validTypes[docType]
}

// isAdminRole checks if the role has admin privileges
func isAdminRole(role string) bool {
	adminRoles := map[string]bool{
		"admin":       true,
		"super_admin": true,
		"manager":     true,
	}

	return adminRoles[role]
}

// getPolicyName maps policy IDs to human-readable names
func getPolicyName(policyID string) string {
	policyNames := map[string]string{
		"terms_of_service": "Terms of Service",
		"privacy_policy":   "Privacy Policy",
		"residence_rules":  "Residence Rules",
		"payment_policy":   "Payment Policy",
	}

	name, exists := policyNames[policyID]
	if !exists {
		return policyID
	}
	return name
}
