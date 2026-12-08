package payment

import (
	"context"
	"sync"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// InMemoryAuditLogger is an in-memory AuditLogger.
//
// There is no admin_action_logs table in
// migration/db/script/OPTIMIZED_SCHEMA.sql, so actions are kept in a
// mutex-guarded slice. It is suitable for single-process deployments;
// a DB-backed implementation can replace it without changing the
// AuditLogger contract (see the table note in the package docs).
type InMemoryAuditLogger struct {
	mu      sync.Mutex
	nextID  int
	entries []entity.AdminActionLog
}

var _ AuditLogger = (*InMemoryAuditLogger)(nil)

// NewInMemoryAuditLogger creates an empty in-memory audit logger.
func NewInMemoryAuditLogger() *InMemoryAuditLogger {
	return &InMemoryAuditLogger{}
}

// LogAction records an admin action.
func (l *InMemoryAuditLogger) LogAction(_ context.Context, adminID int, action string, resourceType string, resourceID int, details map[string]interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.nextID++
	l.entries = append(l.entries, entity.AdminActionLog{
		ID:           l.nextID,
		AdminID:      adminID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      details,
		CreatedAt:    time.Now(),
	})
	return nil
}

// GetActions returns matching entries newest-first, filtered by adminID
// (when non-zero) and the date range (when non-zero).
func (l *InMemoryAuditLogger) GetActions(_ context.Context, adminID int, dateRange entity.DateRange, page, limit int) ([]entity.AdminActionLog, int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var filtered []entity.AdminActionLog
	for i := len(l.entries) - 1; i >= 0; i-- {
		e := l.entries[i]
		if adminID != 0 && e.AdminID != adminID {
			continue
		}
		if !dateRange.From.IsZero() && e.CreatedAt.Before(dateRange.From) {
			continue
		}
		if !dateRange.To.IsZero() && e.CreatedAt.After(dateRange.To) {
			continue
		}
		filtered = append(filtered, e)
	}
	total := len(filtered)
	if limit <= 0 {
		return filtered, total, nil
	}
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * limit
	if start >= total {
		return []entity.AdminActionLog{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}
