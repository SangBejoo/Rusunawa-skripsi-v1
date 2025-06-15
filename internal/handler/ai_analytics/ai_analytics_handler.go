package ai_analytics

import (
	"context"
	"strconv"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	aiAnalyticsService "github.com/SangBejoo/Rusunawa/internal/service/ai_analytics"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Handler implements the AI Analytics gRPC service
type Handler struct {
	base.UnimplementedAIAnalyticsServer
	aiService aiAnalyticsService.Service
}

// NewHandler creates a new AI Analytics handler
func NewHandler(aiService aiAnalyticsService.Service) *Handler {
	return &Handler{
		aiService: aiService,
	}
}

// GetBusinessInsights provides overall business insights using AI analysis
func (h *Handler) GetBusinessInsights(ctx context.Context, req *emptypb.Empty) (*base.BusinessInsightsResponse, error) {
	insights, err := h.aiService.AnalyzeOverallMetrics(ctx)
	if err != nil {
		return &base.BusinessInsightsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	return &base.BusinessInsightsResponse{
		OverallPerformance: insights.Summary,
		RevenueInsight:     h.extractInsightByType(insights.KeyInsights, "revenue"),
		OccupancyInsight:   h.extractInsightByType(insights.KeyInsights, "occupancy"),
		PaymentInsight:     h.extractInsightByType(insights.KeyInsights, "payment"),
		KeyMetricsSummary:  insights.Summary,
		Recommendations:    insights.Recommendations,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Business insights generated successfully",
		},
	}, nil
}

// GetPerformanceAnalysis analyzes performance trends
func (h *Handler) GetPerformanceAnalysis(ctx context.Context, req *base.PerformanceAnalysisRequest) (*base.PerformanceAnalysisResponse, error) {
	// Convert request period to appropriate analysis
	var insights *entity.AIAnalyticsResponse
	var err error

	switch req.Period {
	case "daily":
		if req.StartDate != "" {
			date, parseErr := time.Parse("2006-01-02", req.StartDate)
			if parseErr != nil {
				date = time.Now()
			}
			insights, err = h.aiService.AnalyzeDailyTrends(ctx, date)
		} else {
			insights, err = h.aiService.AnalyzeDailyTrends(ctx, time.Now())
		}
	case "monthly":
		year, month := time.Now().Year(), int(time.Now().Month())
		if req.StartDate != "" {
			if date, parseErr := time.Parse("2006-01-02", req.StartDate); parseErr == nil {
				year, month = date.Year(), int(date.Month())
			}
		}
		insights, err = h.aiService.AnalyzeMonthlyPerformance(ctx, year, month)
	default:
		insights, err = h.aiService.AnalyzeOverallMetrics(ctx)
	}

	if err != nil {
		return &base.PerformanceAnalysisResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert trends to performance metrics
	metrics := make([]*base.PerformanceMetric, 0, len(insights.Trends))
	for _, trend := range insights.Trends {
		metrics = append(metrics, &base.PerformanceMetric{
			MetricName:       trend.Metric,
			CurrentValue:     trend.Percentage,
			PreviousValue:    0, // Would need historical data
			ChangePercentage: trend.Percentage,
			Trend:            trend.Direction,
		})
	}

	return &base.PerformanceAnalysisResponse{
		PerformanceSummary: insights.Summary,
		GrowthAnalysis:     h.extractInsightByType(insights.KeyInsights, "growth"),
		EfficiencyMetrics:  h.extractInsightByType(insights.KeyInsights, "efficiency"),
		Metrics:            metrics,
		Insights:           insights.KeyInsights,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Performance analysis completed successfully",
		},
	}, nil
}

// GetRevenueAnalysis analyzes revenue patterns and trends
func (h *Handler) GetRevenueAnalysis(ctx context.Context, req *base.RevenueAnalysisRequest) (*base.RevenueAnalysisResponse, error) {
	// Prepare filter for revenue analysis
	var filter *entity.AnalyticsFilter
	if req.StartDate != "" && req.EndDate != "" {
		startDate, _ := time.Parse("2006-01-02", req.StartDate)
		endDate, _ := time.Parse("2006-01-02", req.EndDate)
		filter = &entity.AnalyticsFilter{
			DateRange: &entity.DateRangeAnalytics{
				StartDate: startDate,
				EndDate:   endDate,
			},
		}
	}

	insights, err := h.aiService.AnalyzeRevenuePatterns(ctx, filter)
	if err != nil {
		return &base.RevenueAnalysisResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert insights to revenue insights
	revenueInsights := make([]*base.RevenueInsight, 0, len(insights.KeyInsights))
	for i, insight := range insights.KeyInsights {
		revenueInsights = append(revenueInsights, &base.RevenueInsight{
			Category:    "revenue_analysis",
			Description: insight,
			ImpactValue: float64(i + 1), // Placeholder impact value
			Priority:    "medium",       // Default priority
		})
	}

	return &base.RevenueAnalysisResponse{
		RevenueSummary:        insights.Summary,
		PaymentMethodAnalysis: h.extractInsightByType(insights.KeyInsights, "payment"),
		RevenueTrends:         h.extractInsightByType(insights.KeyInsights, "trend"),
		Insights:              revenueInsights,
		Recommendations:       insights.Recommendations,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Revenue analysis completed successfully",
		},
	}, nil
}

// GetOccupancyAnalysis analyzes room occupancy and utilization
func (h *Handler) GetOccupancyAnalysis(ctx context.Context, req *base.OccupancyAnalysisRequest) (*base.OccupancyAnalysisResponse, error) {
	// For occupancy analysis, we'll use overall metrics
	insights, err := h.aiService.AnalyzeOverallMetrics(ctx)
	if err != nil {
		return &base.OccupancyAnalysisResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert to occupancy metrics
	metrics := make([]*base.OccupancyMetric, 0)
	for _, trend := range insights.Trends {
		if trend.Metric == "occupancy" || trend.Metric == "utilization" {
			performanceLevel := "average"
			if trend.Percentage > 80 {
				performanceLevel = "excellent"
			} else if trend.Percentage > 60 {
				performanceLevel = "good"
			} else if trend.Percentage < 40 {
				performanceLevel = "poor"
			}

			metrics = append(metrics, &base.OccupancyMetric{
				MetricType:       trend.Metric,
				Value:            trend.Percentage,
				Benchmark:        "75%", // Industry benchmark
				PerformanceLevel: performanceLevel,
			})
		}
	}

	return &base.OccupancyAnalysisResponse{
		OccupancySummary:        insights.Summary,
		UtilizationAnalysis:     h.extractInsightByType(insights.KeyInsights, "utilization"),
		CapacityInsights:        h.extractInsightByType(insights.KeyInsights, "capacity"),
		Metrics:                 metrics,
		OptimizationSuggestions: insights.Recommendations,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Occupancy analysis completed successfully",
		},
	}, nil
}

// GetTrendAnalysis analyzes trends and provides forecasts
func (h *Handler) GetTrendAnalysis(ctx context.Context, req *base.TrendAnalysisRequest) (*base.TrendAnalysisResponse, error) {
	// Determine analysis type based on metric type and period
	var insights *entity.AIAnalyticsResponse
	var err error

	switch req.MetricType {
	case "revenue":
		var filter *entity.AnalyticsFilter
		if req.EndDate != "" {
			endDate, _ := time.Parse("2006-01-02", req.EndDate)
			// Calculate start date based on period
			var startDate time.Time
			switch req.Period {
			case "3months":
				startDate = endDate.AddDate(0, -3, 0)
			case "6months":
				startDate = endDate.AddDate(0, -6, 0)
			case "1year":
				startDate = endDate.AddDate(-1, 0, 0)
			default:
				startDate = endDate.AddDate(0, -3, 0)
			}
			filter = &entity.AnalyticsFilter{
				DateRange: &entity.DateRangeAnalytics{
					StartDate: startDate,
					EndDate:   endDate,
				},
			}
		}
		insights, err = h.aiService.AnalyzeRevenuePatterns(ctx, filter)
	default:
		insights, err = h.aiService.AnalyzeOverallMetrics(ctx)
	}

	if err != nil {
		return &base.TrendAnalysisResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}
	// Convert forecasts to trend points
	trendData := make([]*base.TrendPoint, 0, len(insights.Forecasts))
	for _, forecast := range insights.Forecasts {
		trendData = append(trendData, &base.TrendPoint{
			Date:                 forecast.ValidUntil.Format("2006-01-02"),
			Value:                forecast.Prediction,
			PredictionConfidence: strconv.FormatFloat(forecast.Confidence, 'f', 2, 64),
		})
	}

	return &base.TrendAnalysisResponse{
		TrendSummary:       insights.Summary,
		SeasonalPatterns:   h.extractInsightByType(insights.KeyInsights, "seasonal"),
		ForecastPrediction: h.extractInsightByType(insights.KeyInsights, "forecast"),
		TrendData:          trendData,
		StrategicInsights:  insights.KeyInsights,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Trend analysis completed successfully",
		},
	}, nil
}

// GetRecommendations provides actionable business recommendations
func (h *Handler) GetRecommendations(ctx context.Context, req *base.RecommendationRequest) (*base.RecommendationResponse, error) {
	// Generate insights based on focus area
	var insights *entity.AIAnalyticsResponse
	var err error

	switch req.FocusArea {
	case "revenue":
		insights, err = h.aiService.AnalyzeRevenuePatterns(ctx, nil)
	case "occupancy":
		insights, err = h.aiService.AnalyzeOverallMetrics(ctx)
	default:
		insights, err = h.aiService.AnalyzeOverallMetrics(ctx)
	}

	if err != nil {
		return &base.RecommendationResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}
	// Convert recommendations to actionable format
	recommendations := make([]*base.ActionableRecommendation, 0, len(insights.Recommendations))
	for _, rec := range insights.Recommendations {
		recommendations = append(recommendations, &base.ActionableRecommendation{
			Title:               rec,
			Description:         rec,
			Impact:              "medium", // Default impact
			Effort:              "medium", // Default effort
			Timeline:            "1-3 months",
			ImplementationSteps: []string{rec},
			EstimatedRoi:        10.0, // Placeholder ROI
		})
	}

	return &base.RecommendationResponse{
		ExecutiveSummary:    insights.Summary,
		Recommendations:     recommendations,
		RiskAssessment:      h.buildRiskAssessment(insights.RiskAssessments),
		OpportunityAnalysis: h.extractInsightByType(insights.KeyInsights, "opportunity"),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Recommendations generated successfully",
		},
	}, nil
}

// Helper methods
func (h *Handler) extractInsightByType(insights []string, insightType string) string {
	for _, insight := range insights {
		if len(insight) > 0 {
			return insight // Return first available insight as placeholder
		}
	}
	return "No specific insights available for " + insightType
}

func (h *Handler) buildRiskAssessment(risks []entity.RiskAssessment) string {
	if len(risks) == 0 {
		return "No significant risks identified at this time."
	}

	result := "Risk Assessment Summary:\n"
	for _, risk := range risks {
		result += "- " + risk.RiskType + " (" + risk.Level + " risk): " + risk.Impact + "\n"
	}
	return result
}
