package analytics

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
	analyticsUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
)

// AnalyticsHandler implements the AnalyticsService
type AnalyticsHandler struct {
	base.UnimplementedAnalyticsServiceServer
	analyticsUsecase *analyticsUsecase.AnalyticsUsecase
}

// NewAnalyticsHandler creates a new analytics handler instance
func NewAnalyticsHandler(analyticsUsecase *analyticsUsecase.AnalyticsUsecase) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsUsecase: analyticsUsecase,
	}
}
