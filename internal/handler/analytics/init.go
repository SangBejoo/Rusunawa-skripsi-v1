package analytics

import (
	"database/sql"

	analyticsRepo "github.com/SangBejoo/Rusunawa/internal/repository/analytics"
	analyticsUC "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
)

// InitAnalyticsHandler initializes the analytics handler with all dependencies
func InitAnalyticsHandler(db *sql.DB) *Handler {
	// Initialize repository
	repo := analyticsRepo.NewRepository(db)

	// Initialize use case
	useCase := analyticsUC.NewUseCase(repo)

	// Initialize handler
	handler := NewHandler(useCase)

	return handler
}
