package document

import (
	"context"
	"strconv"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// UploadApprovalDocument handles document upload requests
func (h *DocumentHandler) UploadApprovalDocument(ctx context.Context, req *base.UploadDocumentRequest) (*base.UploadDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UploadApprovalDocument", "handler")
	defer span.End()

	// Validate request - ensure tenant ID is provided
	if req.TenantId == 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}
	if req.FileName == "" {
		return nil, status.Error(codes.InvalidArgument, "file name is required")
	}
	if req.FileType == "" {
		return nil, status.Error(codes.InvalidArgument, "file type is required")
	}

	// Get document type from either ID or string field
	documentType := req.DocumentType
	if req.DocTypeId != 0 {
		// Look up document type by ID if needed in the future
		// For now, fall back to the string type if provided
	}

	if documentType == "" {
		return nil, status.Error(codes.InvalidArgument, "document type is required")
	}

	if req.Content == nil || len(req.Content) == 0 {
		return nil, status.Error(codes.InvalidArgument, "document content is required")
	}

	// Validate document size (prevent very large uploads)
	if len(req.Content) > 10*1024*1024 { // 10 MB limit
		return nil, status.Error(codes.InvalidArgument, "document size exceeds maximum allowed (10MB)")
	}

	// Convert tenant ID from int32 to string
	tenantID := strconv.Itoa(int(req.TenantId))

	doc, err := h.documentUsecase.UploadDocument(
		ctx,
		tenantID,
		documentType,
		req.FileName,
		req.FileType,
		req.Content,
		req.Description,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to upload document: %v", err)
	}

	return &base.UploadDocumentResponse{
		Document: doc.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document uploaded successfully",
		},
	}, nil
}

// GetDocument retrieves a document by ID
func (h *DocumentHandler) GetDocument(ctx context.Context, req *base.GetDocumentRequest) (*base.GetDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetDocument", "handler")
	defer span.End()

	// Validate request
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document ID is required")
	}

	doc, err := h.documentUsecase.GetDocument(ctx, req.DocumentId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to retrieve document: %v", err)
	}

	return &base.GetDocumentResponse{
		Document: doc.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document retrieved successfully",
		},
	}, nil
}

// GetTenantDocuments retrieves documents for a specific tenant
func (h *DocumentHandler) GetTenantDocuments(ctx context.Context, req *base.GetTenantDocumentsRequest) (*base.GetTenantDocumentsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenantDocuments", "handler")
	defer span.End()

	// Validate request
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}

	docs, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		req.TenantId,
		req.DocumentType,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve tenant documents: %v", err)
	}

	// Convert to proto
	protoDocuments := make([]*base.Document, len(docs))
	for i, doc := range docs {
		protoDocuments[i] = doc.ToProto()
	}

	return &base.GetTenantDocumentsResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant documents retrieved successfully",
		},
	}, nil
}

// UpdateDocument updates an existing document
func (h *DocumentHandler) UpdateDocument(ctx context.Context, req *base.UpdateDocumentRequest) (*base.UpdateDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateDocument", "handler")
	defer span.End()

	// Validate request
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document ID is required")
	}
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}

	// Validate document size if content is provided
	if req.Content != nil && len(req.Content) > 10*1024*1024 { // 10 MB limit
		return nil, status.Error(codes.InvalidArgument, "document size exceeds maximum allowed (10MB)")
	}

	doc, err := h.documentUsecase.UpdateDocument(
		ctx,
		req.DocumentId,
		req.TenantId,
		req.DocumentType,
		req.FileName,
		req.Content,
		req.Description,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to update document: %v", err)
	}

	return &base.UpdateDocumentResponse{
		Document: doc.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document updated successfully",
		},
	}, nil
}

// DeleteDocument removes a document
func (h *DocumentHandler) DeleteDocument(ctx context.Context, req *base.DeleteDocumentRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteDocument", "handler")
	defer span.End()

	// Validate request
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document ID is required")
	}
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}

	err := h.documentUsecase.DeleteDocument(ctx, req.DocumentId, req.TenantId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to delete document: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Document deleted successfully",
	}, nil
}

// ReviewDocument handles document approval or rejection
func (h *DocumentHandler) ReviewDocument(ctx context.Context, req *base.ReviewDocumentRequest) (*base.ReviewDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.ReviewDocument", "handler")
	defer span.End()

	// Validate request
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document ID is required")
	}
	if req.ReviewerId == "" {
		return nil, status.Error(codes.InvalidArgument, "reviewer ID is required")
	}

	// Use current time if not provided
	reviewedAt := req.ReviewedAt
	if reviewedAt == nil {
		reviewedAt = timestamppb.Now()
	}

	doc, err := h.documentUsecase.ReviewDocument(
		ctx,
		req.DocumentId,
		req.ReviewerId,
		req.Approved,
		req.Notes,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to review document: %v", err)
	}

	statusMsg := "Document rejected"
	if req.Approved {
		statusMsg = "Document approved"
	}

	return &base.ReviewDocumentResponse{
		Document: doc.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: statusMsg,
		},
	}, nil
}

// SignPolicyAgreement handles the signing of policy agreements
func (h *DocumentHandler) SignPolicyAgreement(ctx context.Context, req *base.SignPolicyRequest) (*base.SignPolicyResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.SignPolicyAgreement", "handler")
	defer span.End()

	// Validate request
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant ID is required")
	}
	if req.PolicyId == "" {
		return nil, status.Error(codes.InvalidArgument, "policy ID is required")
	}
	if req.PolicyVersion == "" {
		return nil, status.Error(codes.InvalidArgument, "policy version is required")
	}

	// Use current time if not provided
	signedAt := req.SignedAt
	if signedAt == nil {
		signedAt = timestamppb.Now()
	}

	agreement, err := h.documentUsecase.SignPolicyAgreement(
		ctx,
		req.TenantId,
		req.PolicyId,
		req.PolicyVersion,
		req.Agreed,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to sign policy agreement: %v", err)
	}

	return &base.SignPolicyResponse{
		Agreement: agreement.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Policy agreement signed successfully",
		},
	}, nil
}

// VerifyDocumentStatus checks the status of a document
func (h *DocumentHandler) VerifyDocumentStatus(ctx context.Context, req *base.VerifyDocumentRequest) (*base.VerifyDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.VerifyDocumentStatus", "handler")
	defer span.End()

	// Validate request
	if req.DocumentId == "" {
		return nil, status.Error(codes.InvalidArgument, "document ID is required")
	}

	doc, err := h.documentUsecase.VerifyDocumentStatus(ctx, req.DocumentId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to verify document status: %v", err)
	}

	return &base.VerifyDocumentResponse{
		Document: doc.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document status verified successfully",
		},
	}, nil
}
