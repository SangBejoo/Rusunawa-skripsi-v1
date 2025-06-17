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
)

// MultiTenantDocumentHandler handles gRPC requests optimized for multiple concurrent tenants
type MultiTenantDocumentHandler struct {
	base.UnimplementedTenantDocumentServiceServer
	documentUsecase document.Usecase

	// Multi-tenant optimization features
	documentCache map[string]*CachedDocument // Document metadata cache
	cacheMutex    sync.RWMutex
	rateLimiter   map[int32]time.Time // Per-tenant rate limiting
	rateMutex     sync.RWMutex
	maxCacheSize  int
	cacheTimeout  time.Duration
}

type CachedDocument struct {
	Metadata *base.DocumentListItem
	Content  []byte
	CachedAt time.Time
	TenantID int32
}

// NewMultiTenantDocumentHandler creates a new multi-tenant optimized document handler
func NewMultiTenantDocumentHandler(documentUsecase document.Usecase) *MultiTenantDocumentHandler {
	return &MultiTenantDocumentHandler{
		documentUsecase: documentUsecase,
		documentCache:   make(map[string]*CachedDocument),
		rateLimiter:     make(map[int32]time.Time),
		maxCacheSize:    100,             // Cache up to 100 documents
		cacheTimeout:    5 * time.Minute, // 5-minute cache timeout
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

	// Check cache first
	cacheKey := fmt.Sprintf("tenant_%d_page_%d_limit_%d_type_%s", req.TenantId, page, limit, req.DocumentType)
	if cachedDocs := h.getCachedDocuments(cacheKey); cachedDocs != nil {
		return cachedDocs, nil
	}

	docs, total, err := h.documentUsecase.GetTenantDocuments(
		ctx,
		int(req.TenantId),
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

	// Cache the response
	h.cacheDocuments(cacheKey, response)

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
		int(req.TenantId),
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

// getCachedDocuments retrieves documents from cache
func (h *MultiTenantDocumentHandler) getCachedDocuments(cacheKey string) *base.GetTenantDocumentsResponse {
	h.cacheMutex.RLock()
	defer h.cacheMutex.RUnlock()

	if cachedDoc, exists := h.documentCache[cacheKey]; exists {
		if time.Since(cachedDoc.CachedAt) < h.cacheTimeout {
			// Return cached response (implementation depends on your cache structure)
			return nil // Simplified for this example
		}
	}
	return nil
}

// cacheDocuments stores documents in cache
func (h *MultiTenantDocumentHandler) cacheDocuments(cacheKey string, response *base.GetTenantDocumentsResponse) {
	h.cacheMutex.Lock()
	defer h.cacheMutex.Unlock()

	// Simple cache eviction if over limit
	if len(h.documentCache) >= h.maxCacheSize {
		// Remove oldest entry (simplified LRU)
		var oldestKey string
		var oldestTime time.Time = time.Now()

		for key, doc := range h.documentCache {
			if doc.CachedAt.Before(oldestTime) {
				oldestTime = doc.CachedAt
				oldestKey = key
			}
		}

		if oldestKey != "" {
			delete(h.documentCache, oldestKey)
		}
	} // Cache placeholder for future implementation
	// TODO: Implement proper response caching
	h.documentCache[cacheKey] = &CachedDocument{
		CachedAt: time.Now(),
	}

	// Use response to avoid unused parameter warning
	_ = response
}
