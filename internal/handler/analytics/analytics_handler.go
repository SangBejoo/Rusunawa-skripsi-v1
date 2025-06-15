package analytics

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	analyticsUseCase "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Handler struct {
	base.UnimplementedAnalyticsServer
	analyticsUC analyticsUseCase.UseCase
}

func NewHandler(analyticsUC analyticsUseCase.UseCase) *Handler {
	return &Handler{
		analyticsUC: analyticsUC,
	}
}

// GetOverallMetrics returns overall system metrics
func (h *Handler) GetOverallMetrics(ctx context.Context, req *emptypb.Empty) (*base.OverallMetricsResponse, error) {
	metrics, err := h.analyticsUC.GetOverallMetrics(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get overall metrics: %v", err)
	}

	return &base.OverallMetricsResponse{
		TotalRevenue:     metrics.TotalRevenue,
		TotalBookings:    int32(metrics.TotalBookings),
		TotalRooms:       int32(metrics.TotalRooms),
		ActiveBookings:   int32(metrics.ActiveBookings),
		AvailableRooms:   int32(metrics.AvailableRooms),
		PendingPayments:  int32(metrics.PendingPayments),
		VerifiedPayments: int32(metrics.VerifiedPayments),
		Status: &base.MessageStatusResponse{
			Message: "Overall metrics retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetDailyAnalytics returns analytics for a specific date
func (h *Handler) GetDailyAnalytics(ctx context.Context, req *base.DailyAnalyticsRequest) (*base.DailyAnalyticsResponse, error) {
	var date time.Time
	var err error

	if req.Date != "" {
		date, err = time.Parse("2006-01-02", req.Date)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid date format: %v", err)
		}
	} else {
		date = time.Now()
	}

	analytics, err := h.analyticsUC.GetDailyAnalytics(ctx, date)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get daily analytics: %v", err)
	}

	return &base.DailyAnalyticsResponse{
		Date:          analytics.Date.Format("2006-01-02"),
		DailyRevenue:  analytics.DailyRevenue,
		DailyBookings: int32(analytics.DailyBookings),
		DailyPayments: int32(analytics.DailyPayments),
		Status: &base.MessageStatusResponse{
			Message: "Daily analytics retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetMonthlyAnalytics returns analytics for a specific month
func (h *Handler) GetMonthlyAnalytics(ctx context.Context, req *base.MonthlyAnalyticsRequest) (*base.MonthlyAnalyticsResponse, error) {
	year := int(req.Year)
	month := int(req.Month)

	// Set defaults if not provided
	if year <= 0 {
		year = time.Now().Year()
	}
	if month <= 0 || month > 12 {
		month = int(time.Now().Month())
	}

	analytics, err := h.analyticsUC.GetMonthlyAnalytics(ctx, year, month)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get monthly analytics: %v", err)
	}

	return &base.MonthlyAnalyticsResponse{
		Year:            int32(analytics.Year),
		Month:           int32(analytics.Month),
		MonthlyRevenue:  analytics.MonthlyRevenue,
		MonthlyBookings: int32(analytics.MonthlyBookings),
		MonthlyPayments: int32(analytics.MonthlyPayments),
		Status: &base.MessageStatusResponse{
			Message: "Monthly analytics retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// GetRevenueByMethod returns revenue breakdown by payment method
func (h *Handler) GetRevenueByMethod(ctx context.Context, req *base.RevenueByMethodRequest) (*base.RevenueByMethodResponse, error) {
	var filter *entity.AnalyticsFilter

	// Parse date range if provided
	if req.StartDate != "" && req.EndDate != "" {
		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid start_date format: %v", err)
		}

		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid end_date format: %v", err)
		}

		if startDate.After(endDate) {
			return nil, status.Errorf(codes.InvalidArgument, "start_date must be before or equal to end_date")
		}

		filter = &entity.AnalyticsFilter{
			DateRange: &entity.DateRangeAnalytics{
				StartDate: startDate,
				EndDate:   endDate,
			},
		}
	}

	revenue, err := h.analyticsUC.GetRevenueByMethod(ctx, filter)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get revenue by method: %v", err)
	}

	// Convert to protobuf format
	var revenueItems []*base.RevenueByMethodItem
	for _, item := range revenue {
		revenueItems = append(revenueItems, &base.RevenueByMethodItem{
			PaymentMethod: item.PaymentMethod,
			Amount:        item.Amount,
			Count:         int32(item.Count),
		})
	}

	return &base.RevenueByMethodResponse{
		Revenue: revenueItems,
		Status: &base.MessageStatusResponse{
			Message: "Revenue by method retrieved successfully",
			Status:  "success",
		},
	}, nil
}
