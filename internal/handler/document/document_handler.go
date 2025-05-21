package document

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UploadApprovalDocument handles document uploads from tenants
func (h *documentHandler) UploadApprovalDocument(ctx context.Context, req *base.UploadDocumentRequest) (*base.UploadDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UploadApprovalDocument", "handler")
	defer span.End()

	document, err := h.documentUsecase.UploadDocument(
		ctx,
		req.TenantId,
		req.DocumentType,
		req.FileName,
		req.FileType,
		req.Content,
		req.Description,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Document upload failed: %v", err)
	}

	return &base.UploadDocumentResponse{
		Document: document.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document uploaded successfully and pending review",
		},
	}, nil
}

// GetTenantDocuments retrieves documents for a tenant
func (h *documentHandler) GetTenantDocuments(ctx context.Context, req *base.GetTenantDocumentsRequest) (*base.GetTenantDocumentsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenantDocuments", "handler")
	defer span.End()

	documents, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		req.TenantId,
		req.DocumentType,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve documents: %v", err)
	}

	return &base.GetTenantDocumentsResponse{
		Documents:  entity.DocumentList(documents).ToProto(),
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Documents retrieved successfully",
		},
	}, nil
}

// SignPolicyAgreement handles tenant signing a policy agreement
func (h *documentHandler) SignPolicyAgreement(ctx context.Context, req *base.SignPolicyRequest) (*base.SignPolicyResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.SignPolicyAgreement", "handler")
	defer span.End()

	agreement, err := h.policyUsecase.SignPolicy(
		ctx,
		req.TenantId,
		req.PolicyId,
		req.PolicyVersion,
		req.Agreed,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to sign policy: %v", err)
	}

	return &base.SignPolicyResponse{
		Agreement: agreement.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Policy signed successfully",
		},
	}, nil
}

// VerifyDocumentStatus checks the status of a document
func (h *documentHandler) VerifyDocumentStatus(ctx context.Context, req *base.VerifyDocumentRequest) (*base.VerifyDocumentResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.VerifyDocumentStatus", "handler")
	defer span.End()

	document, err := h.documentUsecase.VerifyDocument(ctx, req.DocumentId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Document not found: %v", err)
	}

	return &base.VerifyDocumentResponse{
		Document: document.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Document status retrieved successfully",
		},
	}, nil
}
