package document

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"github.com/SangBejoo/Rusunawa/internal/service/rbac"
	"github.com/SangBejoo/Rusunawa/internal/usecase/document"
)

// DocumentHandler handles gRPC requests for document management
type DocumentHandler struct {
	base.UnimplementedTenantDocumentServiceServer
	documentUsecase document.Usecase
	approvalService *rbac.ApprovalService
}

// NewDocumentHandler creates a new document handler
func NewDocumentHandler(documentUsecase document.Usecase) *DocumentHandler {
	return &DocumentHandler{
		documentUsecase: documentUsecase,
		approvalService: rbac.NewApprovalService(),
	}
}

// UploadApprovalDocument uploads a document for approval
func (h *DocumentHandler) UploadApprovalDocument(ctx context.Context, req *base.UploadDocumentRequest) (*base.UploadDocumentResponse, error) {
	doc, err := h.documentUsecase.UploadDocument(
		ctx,
		int(req.TenantId),  // Convert proto int32 to int
		int(req.DocTypeId), // Convert proto int32 to int
		req.FileName,
		req.FileType,
		req.Content,
		req.Description,
	)

	if err != nil {
		return &base.UploadDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.UploadDocumentResponse{
		Document: convertEntityDocumentToProto(doc),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document uploaded successfully",
		},
	}, nil
}

// GetTenantDocuments gets documents for a tenant with enhanced pagination
func (h *DocumentHandler) GetTenantDocuments(ctx context.Context, req *base.GetTenantDocumentsRequest) (*base.GetTenantDocumentsResponse, error) {
	// Set default pagination values with smaller limits to prevent large payloads
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}
	// Limit the maximum number of documents per request to prevent message size issues
	// For documents with large content, smaller pagination is better
	if limit <= 0 {
		limit = 5 // Reduced default from 10 to 5 for better performance
	}
	if limit > 20 { // Cap maximum at 20 documents per request
		limit = 20
	}

	docs, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		int(req.TenantId), // Convert proto int32 to int
		req.DocumentType,
		page,
		limit,
	)

	if err != nil {
		return &base.GetTenantDocumentsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	var protoDocuments []*base.Document
	for _, doc := range docs {
		protoDocuments = append(protoDocuments, convertEntityDocumentToProto(doc))
	}

	return &base.GetTenantDocumentsResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Documents retrieved successfully",
		},
	}, nil
}

// GetDocument gets a document by ID
func (h *DocumentHandler) GetDocument(ctx context.Context, req *base.GetDocumentRequest) (*base.GetDocumentResponse, error) {
	doc, err := h.documentUsecase.GetDocument(ctx, int(req.DocumentId)) // Convert proto int32 to int

	if err != nil {
		return &base.GetDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.GetDocumentResponse{
		Document: convertEntityDocumentToProto(doc),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document retrieved successfully",
		},
	}, nil
}

// UpdateDocument updates a document
func (h *DocumentHandler) UpdateDocument(ctx context.Context, req *base.UpdateDocumentRequest) (*base.UpdateDocumentResponse, error) {
	doc, err := h.documentUsecase.UpdateDocument(
		ctx,
		int(req.DocumentId), // Convert proto int32 to int
		int(req.TenantId),   // Convert proto int32 to int
		int(req.DocTypeId),  // Convert proto int32 to int
		req.FileName,
		req.Content,
		req.Description,
	)

	if err != nil {
		return &base.UpdateDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.UpdateDocumentResponse{
		Document: convertEntityDocumentToProto(doc),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document updated successfully",
		},
	}, nil
}

// DeleteDocument deletes a document
func (h *DocumentHandler) DeleteDocument(ctx context.Context, req *base.DeleteDocumentRequest) (*base.MessageStatusResponse, error) {
	err := h.documentUsecase.DeleteDocument(
		ctx,
		int(req.DocumentId), // Convert proto int32 to int
		int(req.TenantId),   // Convert proto int32 to int
	)

	if err != nil {
		return &base.MessageStatusResponse{
			Status:  "error",
			Message: err.Error(),
		}, nil
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Document deleted successfully",
	}, nil
}

// ReviewDocument reviews a document (approve/reject)
func (h *DocumentHandler) ReviewDocument(ctx context.Context, req *base.ReviewDocumentRequest) (*base.ReviewDocumentResponse, error) {
	// CRITICAL SECURITY CHECK: Only wakil_direktorat can approve documents
	if err := h.approvalService.CanApproveDocument(ctx); err != nil {
		return &base.ReviewDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Document review permission denied: %v", err),
			},
		}, nil
	}

	// Get approval info for audit trail
	reviewerID, reviewerRole, err := h.approvalService.GetApprovalInfo(ctx)
	if err != nil {
		return &base.ReviewDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get reviewer info: %v", err),
			},
		}, nil
	}

	// Log review action for audit
	actionType := "approve"
	if !req.Approved {
		actionType = "reject"
	}

	oldStatus := "pending"
	newStatus := "approved"
	if !req.Approved {
		newStatus = "rejected"
	}

	// Perform the review action
	doc, err := h.documentUsecase.ReviewDocument(
		ctx,
		int(req.DocumentId),
		reviewerID, // Use actual reviewer ID from context
		req.Approved,
		req.Notes,
	)

	if err != nil {
		return &base.ReviewDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Log the review action for audit trail
	if err := h.approvalService.LogApprovalAction(
		ctx,
		rbac.EntityDocument,
		int(req.DocumentId),
		actionType,
		oldStatus,
		newStatus,
		req.Notes,
		fmt.Sprintf("Document %s by %s (ID: %d)", actionType, reviewerRole, reviewerID),
	); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: Failed to log review action: %v\n", err)
	}

	return &base.ReviewDocumentResponse{
		Document: convertEntityDocumentToProto(doc),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Document %s successfully by %s", actionType, reviewerRole),
		},
	}, nil
}

// SignPolicyAgreement signs a policy agreement
func (h *DocumentHandler) SignPolicyAgreement(ctx context.Context, req *base.SignPolicyRequest) (*base.SignPolicyResponse, error) {
	agreement, err := h.documentUsecase.SignPolicyAgreement(
		ctx,
		int(req.TenantId),
		req.PolicyId,
		req.PolicyVersion,
		req.Agreed,
	)

	if err != nil {
		return &base.SignPolicyResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.SignPolicyResponse{
		Agreement: convertEntityPolicyAgreementToProto(agreement),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Policy agreement signed successfully",
		},
	}, nil
}

// VerifyDocumentStatus verifies document status
func (h *DocumentHandler) VerifyDocumentStatus(ctx context.Context, req *base.VerifyDocumentRequest) (*base.VerifyDocumentResponse, error) {
	doc, err := h.documentUsecase.VerifyDocumentStatus(ctx, int(req.DocumentId))

	if err != nil {
		return &base.VerifyDocumentResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.VerifyDocumentResponse{
		Document: convertEntityDocumentToProto(doc),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document status verified",
		},
	}, nil
}

// GetPendingDocuments gets pending documents
func (h *DocumentHandler) GetPendingDocuments(ctx context.Context, req *base.GetPendingDocumentsRequest) (*base.GetDocumentsResponse, error) {
	// Set default pagination values if not provided
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	docs, total, err := h.documentUsecase.GetPendingDocuments(ctx, page, limit)

	if err != nil {
		return &base.GetDocumentsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	var protoDocuments []*base.Document
	for _, doc := range docs {
		protoDocuments = append(protoDocuments, convertEntityDocumentToProto(doc))
	}

	return &base.GetDocumentsResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Pending documents retrieved successfully",
		},
	}, nil
}

// GetDocumentsByStatus gets documents by status
func (h *DocumentHandler) GetDocumentsByStatus(ctx context.Context, req *base.GetDocumentsByStatusRequest) (*base.GetDocumentsResponse, error) {
	// Set default pagination values if not provided
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	docs, total, err := h.documentUsecase.GetDocumentsByStatus(ctx, req.Status, page, limit)

	if err != nil {
		return &base.GetDocumentsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	var protoDocuments []*base.Document
	for _, doc := range docs {
		protoDocuments = append(protoDocuments, convertEntityDocumentToProto(doc))
	}

	return &base.GetDocumentsResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Documents retrieved successfully",
		},
	}, nil
}

// BatchApproveDocuments batch approves documents
func (h *DocumentHandler) BatchApproveDocuments(ctx context.Context, req *base.BatchApproveDocumentsRequest) (*base.MessageStatusResponse, error) {
	// CRITICAL SECURITY CHECK: Only wakil_direktorat can approve documents
	if err := h.approvalService.CanApproveDocument(ctx); err != nil {
		return &base.MessageStatusResponse{
			Status:  "error",
			Message: fmt.Sprintf("Batch document approval permission denied: %v", err),
		}, nil
	}

	// Get approval info for audit trail
	reviewerID, reviewerRole, err := h.approvalService.GetApprovalInfo(ctx)
	if err != nil {
		return &base.MessageStatusResponse{
			Status:  "error",
			Message: fmt.Sprintf("Failed to get reviewer info: %v", err),
		}, nil
	}

	// Convert document IDs
	var documentIDs []int
	for _, id := range req.DocumentIds {
		documentIDs = append(documentIDs, int(id))
	}

	// Log batch action for audit
	actionType := "approve"
	if !req.Approved {
		actionType = "reject"
	}

	oldStatus := "pending"
	newStatus := "approved"
	if !req.Approved {
		newStatus = "rejected"
	}

	// Perform the batch approval action
	err = h.documentUsecase.BatchApproveDocuments(ctx, documentIDs, reviewerID, req.Approved, req.Notes)

	if err != nil {
		return &base.MessageStatusResponse{
			Status:  "error",
			Message: err.Error(),
		}, nil
	}

	// Log the batch action for audit trail (for each document)
	for _, docID := range documentIDs {
		if err := h.approvalService.LogApprovalAction(
			ctx,
			rbac.EntityDocument,
			docID,
			actionType,
			oldStatus,
			newStatus,
			req.Notes,
			fmt.Sprintf("Batch document %s by %s (ID: %d)", actionType, reviewerRole, reviewerID),
		); err != nil {
			// Log error but don't fail the operation
			fmt.Printf("Warning: Failed to log batch action for document %d: %v\n", docID, err)
		}
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: fmt.Sprintf("Batch documents %s successfully by %s", actionType, reviewerRole),
	}, nil
}

// GetDocumentImage gets a document image
func (h *DocumentHandler) GetDocumentImage(ctx context.Context, req *base.GetDocumentImageRequest) (*base.DocumentImageResponse, error) {
	doc, err := h.documentUsecase.GetDocumentImage(ctx, int(req.DocumentId))

	if err != nil {
		return &base.DocumentImageResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.DocumentImageResponse{
		Content:  doc.Content,
		FileType: doc.FileType.String,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Image retrieved successfully",
		},
	}, nil
}

// GetDocumentThumbnail gets a document thumbnail
func (h *DocumentHandler) GetDocumentThumbnail(ctx context.Context, req *base.GetDocumentThumbnailRequest) (*base.DocumentImageResponse, error) {
	thumbnailBytes, fileType, err := h.documentUsecase.GetDocumentThumbnail(ctx, int(req.DocumentId), int(req.Size))

	if err != nil {
		return &base.DocumentImageResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.DocumentImageResponse{
		Content:  thumbnailBytes,
		FileType: fileType,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Thumbnail generated successfully",
		},
	}, nil
}

// Helper functions to convert between entity and proto models

func convertEntityDocumentToProto(doc *entity.Document) *base.Document {
	if doc == nil {
		return nil
	}
	result := &base.Document{
		DocId:        int32(doc.DocID),
		TenantId:     int32(doc.TenantID),
		DocTypeId:    int32(doc.DocTypeID),
		FileUrl:      doc.FileURL.String,  // Use .String to get the string value from sql.NullString
		FileName:     doc.FileName.String, // Use .String to get the string value from sql.NullString
		FileType:     doc.FileType.String, // Use .String to get the string value from sql.NullString
		Status:       string(doc.Status),
		Notes:        doc.Notes.String, // Use .String to get the string value from sql.NullString
		UploadedAt:   timestampFromTime(doc.UploadedAt),
		CreatedAt:    timestampFromTime(doc.CreatedAt),
		UpdatedAt:    timestampFromTime(doc.UpdatedAt),
		IsImage:      doc.IsImage,
		ImageWidth:   doc.ImageWidth.Int32,    // Use .Int32 to get the int32 value from sql.NullInt32
		ImageHeight:  doc.ImageHeight.Int32,   // Use .Int32 to get the int32 value from sql.NullInt32
		ThumbnailUrl: doc.ThumbnailURL.String, // Use .String to get the string value from sql.NullString
		Content:      doc.Content,             // Add the missing Content field mapping
	}

	if doc.ApprovedBy.Valid {
		result.ApprovedByUserId = int32(doc.ApprovedBy.Int64)
	}

	if doc.ApprovedAt.Valid {
		result.ApprovedAt = timestampFromTime(doc.ApprovedAt.Time)
	}

	if doc.DocType != nil {
		result.DocumentType = &base.DocumentType{
			DocTypeId: int32(doc.DocType.DocTypeID),
			Name:      doc.DocType.Name,
		}
	}

	// Check if Approver exists - update the field access
	if doc.Approver != nil {
		result.Approver = &base.User{
			UserId:   int32(doc.Approver.ID),
			FullName: doc.Approver.Name, // Changed from FullName to Name
		}
	}

	return result
}

// convertEntityPolicyAgreementToProto converts entity.PolicyAgreement to proto
func convertEntityPolicyAgreementToProto(agreement *entity.PolicyAgreement) *base.PolicyAgreement {
	if agreement == nil {
		return nil
	}
	return &base.PolicyAgreement{
		Id:            agreement.ID,
		TenantId:      fmt.Sprintf("%d", agreement.TenantID),
		PolicyId:      agreement.PolicyID,
		PolicyName:    agreement.PolicyName,
		PolicyVersion: agreement.PolicyVersion,
		Signed:        agreement.Signed,
		SignedAt:      timestampFromTime(agreement.SignedAt),
		ExpiresAt:     timestampFromTime(agreement.ExpiresAt),
	}
}

// timestampFromTime converts time.Time to proto timestamp
func timestampFromTime(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

// GetAllDocuments retrieves all documents with comprehensive filtering
func (h *DocumentHandler) GetAllDocuments(ctx context.Context, req *base.GetAllDocumentsRequest) (*base.GetDocumentListResponse, error) {
	// Set default pagination if not provided
	page := int(req.Page)
	limit := int(req.Limit)
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	// Build filter from request
	var filter *document.DocumentFilter
	if req.Search != "" || req.Status != "" || req.DocumentType != "" ||
		req.TenantId != 0 || req.SortBy != "" || req.SortOrder != "" ||
		req.DateFrom != nil || req.DateTo != nil {

		filter = &document.DocumentFilter{
			Search:       req.Search,
			Status:       req.Status,
			DocumentType: req.DocumentType,
			SortBy:       req.SortBy,
			SortOrder:    req.SortOrder,
		}

		// Set tenant ID if provided
		if req.TenantId != 0 {
			tenantID := int(req.TenantId)
			filter.TenantID = &tenantID
		}

		// Convert proto timestamps to time.Time
		if req.DateFrom != nil {
			dateFrom := req.DateFrom.AsTime()
			filter.DateFrom = &dateFrom
		}

		if req.DateTo != nil {
			dateTo := req.DateTo.AsTime()
			filter.DateTo = &dateTo
		}
	}

	// Get documents from usecase
	docs, totalCount, err := h.documentUsecase.GetAllDocuments(ctx, filter, page, limit)
	if err != nil {
		return &base.GetDocumentListResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get documents: %v", err),
			},
		}, nil
	}

	// Convert entity documents to proto document list items
	protoDocs := make([]*base.DocumentListItem, len(docs))
	for i, doc := range docs {
		protoDocs[i] = convertEntityDocumentToListItem(doc)
	}
	return &base.GetDocumentListResponse{
		Documents:  protoDocs,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Successfully retrieved %d documents", len(docs)),
		},
	}, nil
}

// convertEntityDocumentToListItem converts entity.Document to proto DocumentListItem
func convertEntityDocumentToListItem(doc *entity.Document) *base.DocumentListItem {
	docListItem := &base.DocumentListItem{
		DocId:      int32(doc.DocID),
		TenantId:   int32(doc.TenantID),
		DocTypeId:  int32(doc.DocTypeID),
		FileName:   doc.FileName.String,
		FileType:   doc.FileType.String,
		Status:     string(doc.Status),
		Notes:      doc.Notes.String,
		UploadedAt: timestamppb.New(doc.UploadedAt),
		CreatedAt:  timestamppb.New(doc.CreatedAt),
		UpdatedAt:  timestamppb.New(doc.UpdatedAt),
		IsImage:    doc.IsImage,
	}

	// Add document type if available
	if doc.DocType != nil {
		docListItem.DocumentType = &base.DocumentType{
			DocTypeId: int32(doc.DocType.DocTypeID),
			Name:      doc.DocType.Name,
		}
	}

	// Add approver information if available
	if doc.ApprovedBy.Valid && doc.Approver != nil {
		docListItem.ApprovedByUserId = int32(doc.ApprovedBy.Int64)
		docListItem.Approver = &base.User{
			UserId:   int32(doc.Approver.ID),
			FullName: doc.Approver.Name,
			Email:    doc.Approver.Email,
		}
	}

	// Add approved at timestamp if available
	if doc.ApprovedAt.Valid {
		docListItem.ApprovedAt = timestamppb.New(doc.ApprovedAt.Time)
	}

	// Add tenant information if available
	if doc.Tenant != nil {
		docListItem.Tenant = &base.Tenant{
			TenantId: int32(doc.Tenant.ID),
			UserId:   int32(doc.Tenant.UserID),
			Gender:   doc.Tenant.Gender,
			Phone:    doc.Tenant.Phone,
			Address:  doc.Tenant.Address,
			Nim:      doc.Tenant.GetNIMValue(),
		}
	}

	return docListItem
}
