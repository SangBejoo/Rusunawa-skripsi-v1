package document

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	documentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/document"
)

// documentHandler implements the TenantDocumentService
type documentHandler struct {
	base.UnimplementedTenantDocumentServiceServer
	documentUsecase *documentUsecase.DocumentUsecase
	policyUsecase   *documentUsecase.PolicyUsecase
}

// NewDocumentHandler creates a new documentHandler instance
func NewDocumentHandler(
	documentUsecase *documentUsecase.DocumentUsecase,
	policyUsecase *documentUsecase.PolicyUsecase,
) *documentHandler {
	return &documentHandler{
		documentUsecase: documentUsecase,
		policyUsecase:   policyUsecase,
	}
}
