package document

import (
	"log"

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
	if documentUsecase == nil {
		log.Fatal("document usecase cannot be nil")
	}

	handler := &DocumentHandler{
		documentUsecase: documentUsecase,
	}

	// Log that the document handler has been initialized
	log.Println("Document handler initialized successfully")

	return handler
}
