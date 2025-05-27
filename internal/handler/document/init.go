package document

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	documentUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/document"
)

// DocumentHandler implements the TenantDocumentService
type DocumentHandler struct {
	base.UnimplementedTenantDocumentServiceServer
	documentUsecase *documentUsecase.DocumentUsecase
}

// NewDocumentHandler creates a new document handler instance
func NewDocumentHandler(documentUsecase *documentUsecase.DocumentUsecase) *DocumentHandler {
	return &DocumentHandler{
		documentUsecase: documentUsecase,
	}
}
