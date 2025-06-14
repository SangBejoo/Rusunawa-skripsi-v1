package analytics

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	analyticsRepo "github.com/SangBejoo/Rusunawa/internal/repository/analytics"
)

type AnalyticsUsecase struct {
	analyticsRepo *analyticsRepo.AnalyticsRepository
}

// NewAnalyticsUsecase creates a new analytics usecase
func NewAnalyticsUsecase(analyticsRepo *analyticsRepo.AnalyticsRepository) *AnalyticsUsecase {
	return &AnalyticsUsecase{
		analyticsRepo: analyticsRepo,
	}
}

// GetRevenueAnalytics retrieves revenue analytics data
func (u *AnalyticsUsecase) GetRevenueAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string, includeUnpaid bool) ([]*entity.RevenueData, float64, float64, error) {
	// Validate inputs
	if startDate.After(endDate) {
		return nil, 0, 0, errors.New("start date must be before end date")
	}

	// Validate groupBy parameter
	validGroupBy := map[string]bool{
		"daily":          true,
		"weekly":         true,
		"monthly":        true,
		"classification": true,
		"tenant_type":    true,
	}

	if !validGroupBy[groupBy] {
		return nil, 0, 0, errors.New("invalid group_by parameter")
	}

	// Get revenue data from repository
	data, err := u.analyticsRepo.GetRevenueData(ctx, startDate, endDate, groupBy)
	if err != nil {
		return nil, 0, 0, err
	}

	// Calculate totals and growth
	var totalRevenue float64
	for _, item := range data {
		totalRevenue += item.TotalRevenue
	}

	// For growth rate, we'd need to compare with previous period
	// Simple implementation for now - compare first and last points if available
	var growthRate float64
	if len(data) >= 2 {
		first := data[0].TotalRevenue
		last := data[len(data)-1].TotalRevenue

		if first > 0 {
			growthRate = ((last - first) / first) * 100
		}
	}

	return data, totalRevenue, growthRate, nil
}

// GetOccupancyAnalytics retrieves occupancy analytics data
func (u *AnalyticsUsecase) GetOccupancyAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.OccupancyData, float64, error) {
	// Validate inputs
	if startDate.After(endDate) {
		return nil, 0, errors.New("start date must be before end date")
	}

	// Validate groupBy parameter
	validGroupBy := map[string]bool{
		"daily":          true,
		"weekly":         true,
		"monthly":        true,
		"classification": true,
	}

	if !validGroupBy[groupBy] {
		return nil, 0, errors.New("invalid group_by parameter")
	}

	// Get occupancy data from repository
	data, err := u.analyticsRepo.GetOccupancyData(ctx, startDate, endDate, groupBy)
	if err != nil {
		return nil, 0, err
	}

	// Calculate average occupancy rate
	var totalRate float64
	for _, item := range data {
		totalRate += item.OccupancyRate
	}

	var averageRate float64
	if len(data) > 0 {
		averageRate = totalRate / float64(len(data))
	}

	return data, averageRate, nil
}

// GetBookingTrendsAnalytics retrieves booking trend analytics
func (u *AnalyticsUsecase) GetBookingTrendsAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.BookingTrendData, int, float64, error) {
	// Validate inputs
	if startDate.After(endDate) {
		return nil, 0, 0, errors.New("start date must be before end date")
	}

	// Validate groupBy parameter
	validGroupBy := map[string]bool{
		"daily":       true,
		"weekly":      true,
		"monthly":     true,
		"tenant_type": true,
	}

	if !validGroupBy[groupBy] {
		return nil, 0, 0, errors.New("invalid group_by parameter")
	}

	// Get booking trends data from repository
	data, err := u.analyticsRepo.GetBookingTrendsData(ctx, startDate, endDate, groupBy)
	if err != nil {
		return nil, 0, 0, err
	}

	// Calculate totals
	var totalBookings int
	var totalStayDuration float64
	var dataPointsWithDuration int

	for _, item := range data {
		totalBookings += item.NewBookings
		if item.AverageStayDuration > 0 {
			totalStayDuration += item.AverageStayDuration
			dataPointsWithDuration++
		}
	}

	// Calculate average stay duration
	var averageStayDuration float64
	if dataPointsWithDuration > 0 {
		averageStayDuration = totalStayDuration / float64(dataPointsWithDuration)
	}

	return data, totalBookings, averageStayDuration, nil
}

// GetRevenueForecasting provides revenue forecasts
func (u *AnalyticsUsecase) GetRevenueForecasting(ctx context.Context, forecastMonths int, startFrom time.Time) ([]*entity.ForecastData, string, float64, error) {
	if forecastMonths <= 0 || forecastMonths > 12 {
		return nil, "", 0, errors.New("forecast_months must be between 1 and 12")
	}

	// This is a simplified forecasting method
	// In a real application, you would use more sophisticated statistical models

	// Get historical revenue data for the past year
	oneYearAgo := startFrom.AddDate(-1, 0, 0)
	historicalData, err := u.analyticsRepo.GetRevenueData(ctx, oneYearAgo, startFrom, "monthly")
	if err != nil {
		return nil, "", 0, err
	}

	// Enhanced data validation and fallback strategies
	if len(historicalData) < 3 {
		// Try to get any available historical data from past 2 years
		twoYearsAgo := startFrom.AddDate(-2, 0, 0)
		extendedData, extErr := u.analyticsRepo.GetRevenueData(ctx, twoYearsAgo, startFrom, "monthly")
		if extErr != nil || len(extendedData) < 2 {
			// If still insufficient, create a basic forecast based on any available data
			return u.generateBasicForecast(ctx, forecastMonths, startFrom, historicalData)
		}
		historicalData = extendedData
	}

	// If we still have less than 3 months but more than 0, use available data
	if len(historicalData) < 3 && len(historicalData) > 0 {
		return u.generateLimitedDataForecast(ctx, forecastMonths, startFrom, historicalData)
	}

	// Simplified forecasting using moving average
	var forecast []*entity.ForecastData
	var lastValues []float64

	// Use the last 3 months for the moving average (or all available if less than 3)
	dataPoints := len(historicalData)
	startIndex := dataPoints - 3
	if startIndex < 0 {
		startIndex = 0
	}

	for i := startIndex; i < dataPoints; i++ {
		lastValues = append(lastValues, historicalData[i].TotalRevenue)
	}

	// Calculate the average
	var sum float64
	for _, value := range lastValues {
		sum += value
	}
	movingAvg := sum / float64(len(lastValues))

	// Calculate standard deviation for confidence intervals
	var variance float64
	for _, value := range lastValues {
		variance += math.Pow(value-movingAvg, 2)
	}
	variance /= float64(len(lastValues))
	stdDev := math.Sqrt(variance)

	// Calculate growth trend from historical data
	var growthRate float64
	if len(historicalData) >= 2 {
		first := historicalData[0].TotalRevenue
		last := historicalData[len(historicalData)-1].TotalRevenue
		months := float64(len(historicalData))
		if first > 0 && months > 1 {
			// Calculate compound monthly growth rate
			growthRate = math.Pow(last/first, 1/months) - 1
		}
	}

	// Limit growth rate to reasonable bounds (-10% to +20% per month)
	if growthRate > 0.2 {
		growthRate = 0.2
	} else if growthRate < -0.1 {
		growthRate = -0.1
	}

	// Generate forecast for each month
	currentMonth := startFrom
	for i := 0; i < forecastMonths; i++ {
		// Move to next month
		currentMonth = currentMonth.AddDate(0, 1, 0)

		// Enhanced forecast: base + growth trend + seasonal adjustment
		forecastValue := movingAvg * math.Pow(1+growthRate, float64(i+1))

		// Add seasonal adjustment (simple peak in middle months)
		month := int(currentMonth.Month())
		seasonalFactor := 1.0
		if month >= 6 && month <= 8 { // Peak season
			seasonalFactor = 1.15
		} else if month == 12 || month <= 2 { // Holiday/New Year season
			seasonalFactor = 1.1
		}
		forecastValue *= seasonalFactor

		// Ensure minimum realistic value
		if forecastValue < movingAvg*0.5 {
			forecastValue = movingAvg * 0.5
		}

		// Enhanced confidence intervals based on historical volatility
		confidenceMultiplier := 1.96 // 95% confidence interval
		confidenceLow := forecastValue - confidenceMultiplier*stdDev
		if confidenceLow < 0 {
			confidenceLow = forecastValue * 0.6 // At least 60% of forecast
		}
		confidenceHigh := forecastValue + confidenceMultiplier*stdDev

		forecast = append(forecast, &entity.ForecastData{
			Period:            currentMonth.Format("2006-01"),
			ForecastedRevenue: forecastValue,
			ConfidenceLow:     confidenceLow,
			ConfidenceHigh:    confidenceHigh,
		})

		// Update moving average for next iteration
		if len(lastValues) >= 3 {
			lastValues = append(lastValues[1:], forecastValue)
		} else {
			lastValues = append(lastValues, forecastValue)
		}
		sum = 0
		for _, value := range lastValues {
			sum += value
		}
		movingAvg = sum / float64(len(lastValues))
	}

	// Calculate accuracy score based on data quality
	accuracyScore := 0.7 // Base accuracy
	if len(historicalData) >= 6 {
		accuracyScore = 0.8
	}
	if len(historicalData) >= 12 {
		accuracyScore = 0.85
	}

	modelType := "enhanced_moving_average"
	if len(historicalData) < 6 {
		modelType = "limited_data_forecast"
	}

	return forecast, modelType, accuracyScore, nil
}

// generateBasicForecast creates a basic forecast when very little historical data is available
func (u *AnalyticsUsecase) generateBasicForecast(ctx context.Context, forecastMonths int, startFrom time.Time, historicalData []*entity.RevenueData) ([]*entity.ForecastData, string, float64, error) {
	_ = ctx                           // explicitly mark ctx as used to avoid linter warning
	var baseRevenue float64 = 1000000 // Default base revenue

	// If we have any historical data, use the average
	if len(historicalData) > 0 {
		var sum float64
		for _, data := range historicalData {
			sum += data.TotalRevenue
		}
		baseRevenue = sum / float64(len(historicalData))
	}

	var forecast []*entity.ForecastData
	currentMonth := startFrom

	for i := 0; i < forecastMonths; i++ {
		currentMonth = currentMonth.AddDate(0, 1, 0)

		// Simple forecast with minimal growth and high uncertainty
		forecastValue := baseRevenue * (1 + float64(i)*0.02) // 2% monthly growth
		confidenceLow := forecastValue * 0.5                 // High uncertainty
		confidenceHigh := forecastValue * 1.5

		forecast = append(forecast, &entity.ForecastData{
			Period:            currentMonth.Format("2006-01"),
			ForecastedRevenue: forecastValue,
			ConfidenceLow:     confidenceLow,
			ConfidenceHigh:    confidenceHigh,
		})
	}

	return forecast, "basic_trend", 0.4, nil // Low accuracy due to limited data
}

// generateLimitedDataForecast handles forecasting with 1-2 months of data
func (u *AnalyticsUsecase) generateLimitedDataForecast(ctx context.Context, forecastMonths int, startFrom time.Time, historicalData []*entity.RevenueData) ([]*entity.ForecastData, string, float64, error) {
	_ = ctx // explicitly mark ctx as used to avoid linter warning
	var sum float64
	for _, data := range historicalData {
		sum += data.TotalRevenue
	}
	avgRevenue := sum / float64(len(historicalData))

	// Calculate simple growth if we have 2+ months
	var growthRate float64
	if len(historicalData) >= 2 {
		first := historicalData[0].TotalRevenue
		last := historicalData[len(historicalData)-1].TotalRevenue
		if first > 0 {
			growthRate = (last - first) / first / float64(len(historicalData)-1)
		}
	}

	// Limit growth to reasonable bounds
	if growthRate > 0.15 {
		growthRate = 0.15
	} else if growthRate < -0.1 {
		growthRate = -0.1
	}

	var forecast []*entity.ForecastData
	currentMonth := startFrom

	for i := 0; i < forecastMonths; i++ {
		currentMonth = currentMonth.AddDate(0, 1, 0)

		forecastValue := avgRevenue * (1 + growthRate*float64(i+1))
		confidenceLow := forecastValue * 0.6 // Moderate uncertainty
		confidenceHigh := forecastValue * 1.4

		forecast = append(forecast, &entity.ForecastData{
			Period:            currentMonth.Format("2006-01"),
			ForecastedRevenue: forecastValue,
			ConfidenceLow:     confidenceLow,
			ConfidenceHigh:    confidenceHigh,
		})
	}

	return forecast, "limited_data_trend", 0.5, nil
}

// GetPopularRoomsAnalytics retrieves data about the most popular rooms
func (u *AnalyticsUsecase) GetPopularRoomsAnalytics(ctx context.Context, startDate, endDate time.Time, limit int) ([]*entity.RoomPopularityData, error) {
	// Validate inputs
	if startDate.After(endDate) {
		return nil, errors.New("start date must be before end date")
	}

	if limit <= 0 {
		limit = 10 // Default limit
	}

	return u.analyticsRepo.GetPopularRoomsData(ctx, startDate, endDate, limit)
}

// GetTenantDemographics retrieves demographic information about tenants
func (u *AnalyticsUsecase) GetTenantDemographics(ctx context.Context, startDate, endDate time.Time) ([]*entity.DemographicData, int, error) {
	// Validate inputs
	if startDate.After(endDate) {
		return nil, 0, errors.New("start date must be before end date")
	}

	data, err := u.analyticsRepo.GetTenantDemographicsData(ctx, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Calculate total tenants
	var totalTenants int
	if len(data) > 0 {
		// Find the total from the first category group
		currentCategory := data[0].Category
		for _, item := range data {
			if item.Category == currentCategory {
				totalTenants += item.Count
			}
		}
	}

	return data, totalTenants, nil
}

// GetDashboardSummary retrieves summary data for the dashboard
func (u *AnalyticsUsecase) GetDashboardSummary(ctx context.Context, timeRange string) (*entity.DashboardSummary, error) {
	// Validate timeRange parameter
	validTimeRanges := map[string]bool{
		"today":      true,
		"this_week":  true,
		"this_month": true,
		"this_year":  true,
	}

	if !validTimeRanges[timeRange] {
		return nil, errors.New("invalid time_range parameter")
	}

	return u.analyticsRepo.GetDashboardSummary(ctx, timeRange)
}
