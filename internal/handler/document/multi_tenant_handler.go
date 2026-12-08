package document

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/usecase/document"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
)

// MultiTenantDocumentHandler handles gRPC requests optimized for multiple concurrent tenants
type MultiTenantDocumentHandler struct {
	base.UnimplementedTenantDocumentServiceServer
	documentUsecase document.Usecase

	// Per-tenant rate limiting
	rateLimiter map[int32]time.Time
	rateMutex   sync.RWMutex
}

// NewMultiTenantDocumentHandler creates a new multi-tenant optimized document handler
func NewMultiTenantDocumentHandler(documentUsecase document.Usecase) *MultiTenantDocumentHandler {
	return &MultiTenantDocumentHandler{
		documentUsecase: documentUsecase,
		rateLimiter:     make(map[int32]time.Time),
	}
}

// GetTenantDocumentsOptimized gets documents for a tenant with multi-tenant optimization
func (h *MultiTenantDocumentHandler) GetTenantDocumentsOptimized(ctx context.Context, req *base.GetTenantDocumentsRequest) (*base.GetTenantDocumentsResponse, error) {
	// Rate limiting check
	if err := h.checkRateLimit(req.TenantId); err != nil {
		return nil, err
	}

	// Ultra-conservative pagination for concurrent tenants
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}

	// Very small limits for concurrent access - prioritize responsiveness
	if limit <= 0 {
		limit = 3 // Only 3 documents per request by default
	}
	if limit > 5 { // Hard cap at 5 documents for multi-tenant environment
		limit = 5
	}


	docs, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		jwt.ResolveTenantID(ctx, int(req.TenantId)),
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
		// Use the existing function from the main handler
		protoDocuments = append(protoDocuments, convertEntityDocumentToProto(doc))
	}

	response := &base.GetTenantDocumentsResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d documents (optimized for multi-tenant)", len(protoDocuments)),
		},
	}


	return response, nil
}

// GetTenantDocumentsMetadata gets only metadata without content for fast listing
func (h *MultiTenantDocumentHandler) GetTenantDocumentsMetadata(ctx context.Context, req *base.GetTenantDocumentsRequest) (*base.GetDocumentListResponse, error) {
	// Rate limiting check
	if err := h.checkRateLimit(req.TenantId); err != nil {
		return nil, err
	}

	// Larger pagination for metadata-only requests
	page := int(req.Page)
	limit := int(req.Limit)

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20 // Higher default for metadata-only
	}
	if limit > 50 { // Cap at 50 for metadata
		limit = 50
	}

	docs, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		jwt.ResolveTenantID(ctx, int(req.TenantId)),
		req.DocumentType,
		page,
		limit,
	)

	if err != nil {
		return &base.GetDocumentListResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}
	var protoDocuments []*base.DocumentListItem
	for _, doc := range docs {
		// Use the existing function from the main handler
		protoDocuments = append(protoDocuments, convertEntityDocumentToListItem(doc))
	}

	return &base.GetDocumentListResponse{
		Documents:  protoDocuments,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Retrieved %d document metadata items", len(protoDocuments)),
		},
	}, nil
}

// checkRateLimit implements per-tenant rate limiting
func (h *MultiTenantDocumentHandler) checkRateLimit(tenantID int32) error {
	h.rateMutex.Lock()
	defer h.rateMutex.Unlock()

	lastRequest, exists := h.rateLimiter[tenantID]
	now := time.Now()

	if exists && now.Sub(lastRequest) < 100*time.Millisecond {
		return status.Errorf(codes.ResourceExhausted, "Rate limit exceeded for tenant %d", tenantID)
	}

	h.rateLimiter[tenantID] = now
	return nil
}
