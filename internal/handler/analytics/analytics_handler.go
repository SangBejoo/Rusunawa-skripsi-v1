package analytics

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetRevenueAnalytics handles revenue analytics requests
func (h *AnalyticsHandler) GetRevenueAnalytics(ctx context.Context, req *base.RevenueAnalyticsRequest) (*base.RevenueAnalyticsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRevenueAnalytics", "handler")
	defer span.End()

	// Validate request
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Default groupBy to monthly if not specified
	groupBy := req.GroupBy
	if groupBy == "" {
		groupBy = "monthly"
	}

	// Call usecase
	revenueData, totalRevenue, growthRate, err := h.analyticsUsecase.GetRevenueAnalytics(
		ctx,
		startDate,
		endDate,
		groupBy,
		req.IncludeUnpaid,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get revenue analytics: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.RevenueData, len(revenueData))
	for i, data := range revenueData {
		protoData[i] = data.ToProto()
	}

	// Calculate average revenue
	var averageRevenue float64
	if len(protoData) > 0 {
		averageRevenue = totalRevenue / float64(len(protoData))
	}

	return &base.RevenueAnalyticsResponse{
		RevenueData:    protoData,
		TotalRevenue:   totalRevenue,
		AverageRevenue: averageRevenue,
		GrowthRate:     growthRate,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Revenue analytics retrieved successfully",
		},
	}, nil
}

// GetOccupancyAnalytics handles occupancy analytics requests
func (h *AnalyticsHandler) GetOccupancyAnalytics(ctx context.Context, req *base.OccupancyAnalyticsRequest) (*base.OccupancyAnalyticsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetOccupancyAnalytics", "handler")
	defer span.End()

	// Validate request
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Default groupBy to monthly if not specified
	groupBy := req.GroupBy
	if groupBy == "" {
		groupBy = "monthly"
	}

	// Call usecase
	occupancyData, averageRate, err := h.analyticsUsecase.GetOccupancyAnalytics(
		ctx,
		startDate,
		endDate,
		groupBy,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get occupancy analytics: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.OccupancyData, len(occupancyData))
	for i, data := range occupancyData {
		protoData[i] = data.ToProto()
	}

	return &base.OccupancyAnalyticsResponse{
		OccupancyData:        protoData,
		AverageOccupancyRate: averageRate,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Occupancy analytics retrieved successfully",
		},
	}, nil
}

// GetBookingTrendsAnalytics handles booking trends analytics requests
func (h *AnalyticsHandler) GetBookingTrendsAnalytics(ctx context.Context, req *base.BookingTrendsRequest) (*base.BookingTrendsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetBookingTrendsAnalytics", "handler")
	defer span.End()

	// Validate request
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Default groupBy to monthly if not specified
	groupBy := req.GroupBy
	if groupBy == "" {
		groupBy = "monthly"
	}

	// Call usecase
	bookingData, totalBookings, averageDuration, err := h.analyticsUsecase.GetBookingTrendsAnalytics(
		ctx,
		startDate,
		endDate,
		groupBy,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get booking trends analytics: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.BookingTrendData, len(bookingData))
	for i, data := range bookingData {
		protoData[i] = data.ToProto()
	}

	return &base.BookingTrendsResponse{
		BookingData:         protoData,
		TotalBookings:       int32(totalBookings),
		AverageStayDuration: averageDuration,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking trends analytics retrieved successfully",
		},
	}, nil
}

// GetRevenueForecasting handles revenue forecasting requests
func (h *AnalyticsHandler) GetRevenueForecasting(ctx context.Context, req *base.RevenueForecastingRequest) (*base.RevenueForecastingResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRevenueForecasting", "handler")
	defer span.End()

	// Validate forecast months
	if req.ForecastMonths <= 0 {
		return nil, status.Error(codes.InvalidArgument, "forecast_months must be greater than 0")
	}

	// Set start date to now if not provided
	startFrom := time.Now()
	if req.StartFrom != nil {
		startFrom = req.StartFrom.AsTime()
	}

	// Call usecase
	forecastData, modelType, accuracy, err := h.analyticsUsecase.GetRevenueForecasting(
		ctx,
		int(req.ForecastMonths),
		startFrom,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get revenue forecasting: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.ForecastData, len(forecastData))
	for i, data := range forecastData {
		protoData[i] = data.ToProto()
	}

	return &base.RevenueForecastingResponse{
		Forecast:      protoData,
		ModelType:     modelType,
		AccuracyScore: accuracy,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Revenue forecasting completed successfully",
		},
	}, nil
}

// GetPopularRoomsAnalytics handles popular rooms analytics requests
func (h *AnalyticsHandler) GetPopularRoomsAnalytics(ctx context.Context, req *base.PopularRoomsRequest) (*base.PopularRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetPopularRoomsAnalytics", "handler")
	defer span.End()

	// Validate request
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Default limit to 10 if not specified or invalid
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}

	// Call usecase
	popularRooms, err := h.analyticsUsecase.GetPopularRoomsAnalytics(
		ctx,
		startDate,
		endDate,
		limit,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get popular rooms analytics: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.RoomPopularityData, len(popularRooms))
	for i, data := range popularRooms {
		protoData[i] = data.ToProto()
	}

	return &base.PopularRoomsResponse{
		PopularRooms: protoData,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Popular rooms analytics retrieved successfully",
		},
	}, nil
}

// GetTenantDemographics handles tenant demographics analytics requests
func (h *AnalyticsHandler) GetTenantDemographics(ctx context.Context, req *base.TenantDemographicsRequest) (*base.TenantDemographicsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetTenantDemographics", "handler")
	defer span.End()

	// Validate request
	if req.StartDate == nil || req.EndDate == nil {
		return nil, status.Error(codes.InvalidArgument, "start_date and end_date are required")
	}

	startDate := req.StartDate.AsTime()
	endDate := req.EndDate.AsTime()

	// Call usecase
	demographics, totalTenants, err := h.analyticsUsecase.GetTenantDemographics(
		ctx,
		startDate,
		endDate,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get tenant demographics: %v", err)
	}

	// Convert data to proto
	protoData := make([]*base.DemographicData, len(demographics))
	for i, data := range demographics {
		protoData[i] = data.ToProto()
	}

	return &base.TenantDemographicsResponse{
		Demographics: protoData,
		TotalTenants: int32(totalTenants),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant demographics retrieved successfully",
		},
	}, nil
}

// GetDashboardSummary handles the dashboard summary request
func (h *AnalyticsHandler) GetDashboardSummary(ctx context.Context, req *base.DashboardSummaryRequest) (*base.DashboardSummaryResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetDashboardSummary", "handler")
	defer span.End()

	// Default to "today" if not specified
	timeRange := req.TimeRange
	if timeRange == "" {
		timeRange = "today"
	}

	// Call usecase
	summary, err := h.analyticsUsecase.GetDashboardSummary(ctx, timeRange)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get dashboard summary: %v", err)
	}

	return summary.ToProto(), nil
}
