package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	analyticsRepo "github.com/SangBejoo/Rusunawa/internal/repository/analytics"
)

type UseCase interface {
	GetOverallMetrics(ctx context.Context) (*entity.AnalyticsMetrics, error)
	GetDailyAnalytics(ctx context.Context, date time.Time) (*entity.DailyAnalytics, error)
	GetMonthlyAnalytics(ctx context.Context, year, month int) (*entity.MonthlyAnalytics, error)
	GetRevenueByMethod(ctx context.Context, filter *entity.AnalyticsFilter) ([]entity.RevenueByMethod, error)
}

type useCase struct {
	analyticsRepo analyticsRepo.Repository
}

func NewUseCase(analyticsRepo analyticsRepo.Repository) UseCase {
	return &useCase{
		analyticsRepo: analyticsRepo,
	}
}

func (uc *useCase) GetOverallMetrics(ctx context.Context) (*entity.AnalyticsMetrics, error) {
	metrics, err := uc.analyticsRepo.GetOverallMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get overall metrics: %w", err)
	}

	return metrics, nil
}

func (uc *useCase) GetDailyAnalytics(ctx context.Context, date time.Time) (*entity.DailyAnalytics, error) {
	// Validate date
	if date.IsZero() {
		date = time.Now()
	}

	analytics, err := uc.analyticsRepo.GetDailyAnalytics(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily analytics for %s: %w", date.Format("2006-01-02"), err)
	}

	return analytics, nil
}

func (uc *useCase) GetMonthlyAnalytics(ctx context.Context, year, month int) (*entity.MonthlyAnalytics, error) {
	// Validate year and month
	if year <= 0 {
		year = time.Now().Year()
	}
	if month <= 0 || month > 12 {
		month = int(time.Now().Month())
	}

	analytics, err := uc.analyticsRepo.GetMonthlyAnalytics(ctx, year, month)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly analytics for %d-%02d: %w", year, month, err)
	}

	return analytics, nil
}

func (uc *useCase) GetRevenueByMethod(ctx context.Context, filter *entity.AnalyticsFilter) ([]entity.RevenueByMethod, error) {
	// Set default filter if none provided
	if filter == nil {
		filter = &entity.AnalyticsFilter{}
	}

	revenue, err := uc.analyticsRepo.GetRevenueByMethod(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by method: %w", err)
	}

	return revenue, nil
}
