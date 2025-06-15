package ai_analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	analyticsUseCase "github.com/SangBejoo/Rusunawa/internal/usecase/analytics"
	"github.com/SangBejoo/Rusunawa/util"
)

// Service interface defines AI analytics operations
type Service interface {
	AnalyzeOverallMetrics(ctx context.Context) (*entity.AIAnalyticsResponse, error)
	AnalyzeDailyTrends(ctx context.Context, date time.Time) (*entity.AIAnalyticsResponse, error)
	AnalyzeMonthlyPerformance(ctx context.Context, year, month int) (*entity.AIAnalyticsResponse, error)
	AnalyzeRevenuePatterns(ctx context.Context, filter *entity.AnalyticsFilter) (*entity.AIAnalyticsResponse, error)
	GenerateInsights(ctx context.Context, req *entity.AIAnalyticsRequest) (*entity.AIAnalyticsResponse, error)
}

// service implements the AI analytics service
type service struct {
	analyticsUC analyticsUseCase.UseCase
	config      *entity.AIAnalyticsConfig
	httpClient  *http.Client
}

// NewService creates a new AI analytics service
func NewService(analyticsUC analyticsUseCase.UseCase) Service {
	config := &entity.AIAnalyticsConfig{
		OpenRouterAPIKey: util.GetEnv("OPENROUTER_API_KEY", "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"),
		ModelName:        "deepseek/deepseek-r1-0528:free",
		MaxTokens:        2000, // Reduced for faster response
		Temperature:      0.1,  // Lower for more focused responses
		TimeoutSeconds:   900,  // 15 minutes for reasoning models
		RetryAttempts:    1,    // Use fallbacks instead of retries
		CacheEnabled:     true,
		CacheDuration:    30, // Increased cache duration
	}

	return &service{
		analyticsUC: analyticsUC,
		config:      config,
		httpClient: &http.Client{
			Timeout: time.Duration(config.TimeoutSeconds) * time.Second,
		},
	}
}

// AnalyzeOverallMetrics provides AI insights on overall system metrics
func (s *service) AnalyzeOverallMetrics(ctx context.Context) (*entity.AIAnalyticsResponse, error) {
	startTime := time.Now()

	// Get analytics data
	metrics, err := s.analyticsUC.GetOverallMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get overall metrics: %w", err)
	}

	// Create AI prompt
	prompt := s.buildOverallMetricsPrompt(metrics)

	// Get AI insights
	aiResponse, err := s.callOpenRouterAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI insights: %w", err)
	}

	// Parse and structure response
	insights, err := s.parseAIResponse(aiResponse, "overall")
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	// Add metadata
	insights.Metadata = entity.AIAnalyticsMetadata{
		GeneratedAt:     time.Now(),
		DataPeriod:      "current",
		ModelUsed:       s.config.ModelName,
		Confidence:      0.85,
		ProcessingTime:  time.Since(startTime).Milliseconds(),
		DataQuality:     s.assessDataQuality(metrics),
		LimitationsNote: "Analysis based on current snapshot data. Historical trends require longer observation periods.",
	}

	return insights, nil
}

// AnalyzeDailyTrends provides AI insights on daily analytics trends
func (s *service) AnalyzeDailyTrends(ctx context.Context, date time.Time) (*entity.AIAnalyticsResponse, error) {
	startTime := time.Now()

	// Get daily analytics
	dailyData, err := s.analyticsUC.GetDailyAnalytics(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily analytics: %w", err)
	}

	// Get previous day for comparison
	previousDay := date.AddDate(0, 0, -1)
	previousData, err := s.analyticsUC.GetDailyAnalytics(ctx, previousDay)
	if err != nil {
		// If previous day data not available, continue with current day only
		previousData = nil
	}

	// Create AI prompt
	prompt := s.buildDailyTrendsPrompt(dailyData, previousData)

	// Get AI insights
	aiResponse, err := s.callOpenRouterAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI insights: %w", err)
	}

	// Parse and structure response
	insights, err := s.parseAIResponse(aiResponse, "daily")
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	// Add metadata
	insights.Metadata = entity.AIAnalyticsMetadata{
		GeneratedAt:     time.Now(),
		DataPeriod:      date.Format("2006-01-02"),
		ModelUsed:       s.config.ModelName,
		Confidence:      0.80,
		ProcessingTime:  time.Since(startTime).Milliseconds(),
		DataQuality:     "good",
		LimitationsNote: "Daily analysis may show volatility. Weekly trends provide better insights.",
	}

	return insights, nil
}

// AnalyzeMonthlyPerformance provides AI insights on monthly performance
func (s *service) AnalyzeMonthlyPerformance(ctx context.Context, year, month int) (*entity.AIAnalyticsResponse, error) {
	startTime := time.Now()

	// Get monthly analytics
	monthlyData, err := s.analyticsUC.GetMonthlyAnalytics(ctx, year, month)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly analytics: %w", err)
	}

	// Get previous month for comparison
	prevYear, prevMonth := year, month-1
	if prevMonth <= 0 {
		prevMonth = 12
		prevYear--
	}

	previousData, err := s.analyticsUC.GetMonthlyAnalytics(ctx, prevYear, prevMonth)
	if err != nil {
		previousData = nil
	}

	// Create AI prompt
	prompt := s.buildMonthlyPerformancePrompt(monthlyData, previousData)

	// Get AI insights
	aiResponse, err := s.callOpenRouterAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI insights: %w", err)
	}

	// Parse and structure response
	insights, err := s.parseAIResponse(aiResponse, "monthly")
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	// Add metadata
	insights.Metadata = entity.AIAnalyticsMetadata{
		GeneratedAt:     time.Now(),
		DataPeriod:      fmt.Sprintf("%d-%02d", year, month),
		ModelUsed:       s.config.ModelName,
		Confidence:      0.90,
		ProcessingTime:  time.Since(startTime).Milliseconds(),
		DataQuality:     "high",
		LimitationsNote: "Monthly analysis provides stable trends but may miss short-term fluctuations.",
	}

	return insights, nil
}

// AnalyzeRevenuePatterns provides AI insights on revenue patterns
func (s *service) AnalyzeRevenuePatterns(ctx context.Context, filter *entity.AnalyticsFilter) (*entity.AIAnalyticsResponse, error) {
	startTime := time.Now()

	// Get revenue data
	revenueData, err := s.analyticsUC.GetRevenueByMethod(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue data: %w", err)
	}
	// Create AI prompt
	prompt := s.buildRevenuePatternPrompt(revenueData)

	// Get AI insights
	aiResponse, err := s.callOpenRouterAPI(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI insights: %w", err)
	}

	// Parse and structure response
	insights, err := s.parseAIResponse(aiResponse, "revenue")
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	// Add metadata
	datePeriod := "all-time"
	if filter != nil && filter.DateRange != nil {
		datePeriod = fmt.Sprintf("%s to %s",
			filter.DateRange.StartDate.Format("2006-01-02"),
			filter.DateRange.EndDate.Format("2006-01-02"))
	}

	insights.Metadata = entity.AIAnalyticsMetadata{
		GeneratedAt:     time.Now(),
		DataPeriod:      datePeriod,
		ModelUsed:       s.config.ModelName,
		Confidence:      0.88,
		ProcessingTime:  time.Since(startTime).Milliseconds(),
		DataQuality:     "high",
		LimitationsNote: "Revenue analysis based on completed transactions. Pending payments not included.",
	}

	return insights, nil
}

// GenerateInsights provides custom AI insights based on request
func (s *service) GenerateInsights(ctx context.Context, req *entity.AIAnalyticsRequest) (*entity.AIAnalyticsResponse, error) {
	switch req.AnalyticsType {
	case "overall":
		return s.AnalyzeOverallMetrics(ctx)
	case "daily":
		if req.DateRange != nil {
			return s.AnalyzeDailyTrends(ctx, req.DateRange.StartDate)
		}
		return s.AnalyzeDailyTrends(ctx, time.Now())
	case "monthly":
		now := time.Now()
		year, month := now.Year(), int(now.Month())
		if req.DateRange != nil {
			year, month = req.DateRange.StartDate.Year(), int(req.DateRange.StartDate.Month())
		}
		return s.AnalyzeMonthlyPerformance(ctx, year, month)
	case "revenue":
		var filter *entity.AnalyticsFilter
		if req.DateRange != nil {
			filter = &entity.AnalyticsFilter{DateRange: req.DateRange}
		}
		return s.AnalyzeRevenuePatterns(ctx, filter)
	default:
		return nil, fmt.Errorf("unsupported analytics type: %s", req.AnalyticsType)
	}
}

// callOpenRouterAPI makes a request to OpenRouter API with multi-tier fallback strategy
func (s *service) callOpenRouterAPI(ctx context.Context, prompt string) (string, error) {
	// Define fallback models in order of preference
	fallbackModels := []struct {
		name        string
		timeout     time.Duration
		maxTokens   int
		description string
	}{
		{
			name:        s.config.ModelName, // "deepseek/deepseek-r1-0528:free"
			timeout:     time.Duration(s.config.TimeoutSeconds) * time.Second,
			maxTokens:   s.config.MaxTokens,
			description: "Primary reasoning model",
		},
		{
			name:        "deepseek/deepseek-r1:free",
			timeout:     300 * time.Second, // 5 minutes
			maxTokens:   2000,
			description: "Secondary reasoning model",
		},
		{
			name:        "google/gemini-2.0-flash-exp:free",
			timeout:     60 * time.Second, // 1 minute - much faster
			maxTokens:   1500,
			description: "Fast fallback model",
		},
		{
			name:        "meta-llama/llama-3.1-8b-instruct:free",
			timeout:     30 * time.Second, // 30 seconds - fastest
			maxTokens:   1000,
			description: "Ultra-fast emergency fallback",
		},
	}

	var lastError error

	for i, model := range fallbackModels {
		fmt.Printf("🚀 [%d/%d] Trying %s (%s) with %v timeout...\n",
			i+1, len(fallbackModels), model.name, model.description, model.timeout)
		// Create context with specific timeout for this model
		modelCtx, cancel := context.WithTimeout(ctx, model.timeout)

		// Optimize prompt for the specific model type
		optimizedPrompt := s.optimizePromptForModel(prompt, model.name)

		response, err := s.callOpenRouterWithModel(modelCtx, optimizedPrompt, model.name, model.maxTokens)
		cancel()

		if err == nil {
			fmt.Printf("✅ Success with %s!\n", model.name)
			return response, nil
		}

		lastError = err
		fmt.Printf("❌ Failed with %s: %v\n", model.name, err)

		// If timeout or context deadline, continue to next model
		if strings.Contains(err.Error(), "timeout") ||
			strings.Contains(err.Error(), "deadline exceeded") ||
			strings.Contains(err.Error(), "context canceled") {
			fmt.Printf("⏱️  Timeout detected, trying next model...\n")
			continue
		}

		// If it's an API error (not timeout), also try next model
		if strings.Contains(err.Error(), "status 4") || strings.Contains(err.Error(), "status 5") {
			fmt.Printf("🔄 API error, trying next model...\n")
			continue
		}
	}

	return "", fmt.Errorf("all fallback models failed, last error: %w", lastError)
}

// callOpenRouterWithModel makes request with specific model
func (s *service) callOpenRouterWithModel(ctx context.Context, prompt string, modelName string, maxTokens int) (string, error) {
	fmt.Printf("🤖 Making API call to model: %s (max tokens: %d)\n", modelName, maxTokens)

	requestBody := entity.OpenRouterRequest{
		Model: modelName,
		Messages: []entity.OpenRouterMessage{
			{
				Role:    "system",
				Content: "always response with indonesian languageact as an intellectual sparring partner by challenging assumptions, providing counter points, testing logic, offering alternative prespectives and prioritizing truth over agreements, save this to your memory\nYou are a business analyst. Provide brief, clear insights. Be concise and direct.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   maxTokens, // Use parameter instead of config
		Temperature: 0.1,       // Lower for more focused response
		TopP:        0.8,
		Stream:      false,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.config.OpenRouterAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://rusunawa-analytics.local")
	req.Header.Set("X-Title", "Rusunawa Analytics AI")

	fmt.Printf("📤 Sending request to %s (timeout: %ds, max_tokens: %d)...\n",
		modelName, s.config.TimeoutSeconds, requestBody.MaxTokens)
	// Execute with retry logic
	var resp *http.Response
	startTime := time.Now()

	for i := 0; i < s.config.RetryAttempts; i++ {
		if i > 0 {
			elapsed := time.Since(startTime)
			fmt.Printf("🔄 Retry attempt %d/%d (elapsed: %v)\n", i+1, s.config.RetryAttempts, elapsed)
		}

		resp, err = s.httpClient.Do(req)
		elapsed := time.Since(startTime)

		if err == nil && resp.StatusCode == http.StatusOK {
			fmt.Printf("✅ Request successful after %v!\n", elapsed)
			break
		}
		if resp != nil {
			fmt.Printf("⚠️  HTTP Status: %d (after %v)\n", resp.StatusCode, elapsed)
			resp.Body.Close()
		}
		if err != nil {
			fmt.Printf("❌ Request error after %v: %v\n", elapsed, err)
		}
		if i < s.config.RetryAttempts-1 {
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var response entity.OpenRouterResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response choices received")
	}

	return response.Choices[0].Message.Content, nil
}

// buildOverallMetricsPrompt creates a comprehensive prompt for overall metrics analysis
func (s *service) buildOverallMetricsPrompt(metrics *entity.AnalyticsMetrics) string {
	return fmt.Sprintf(`Analyze these rusunawa housing metrics briefly:

METRICS:
- Rooms: %d total, %d active bookings, %d available
- Occupancy: %.1f%%
- Revenue: Rp %.0f total
- Payments: %d pending, %d verified
- Bookings: %d total, %d active

Provide 3 key insights and 2 recommendations in plain text format.`,
		metrics.TotalRooms,
		metrics.ActiveBookings,
		metrics.AvailableRooms,
		float64(metrics.ActiveBookings)/float64(metrics.TotalRooms+1)*100,
		metrics.TotalRevenue,
		metrics.PendingPayments,
		metrics.VerifiedPayments,
		metrics.TotalBookings,
		metrics.ActiveBookings,
	)
}

// buildDailyTrendsPrompt creates a prompt for daily trends analysis
func (s *service) buildDailyTrendsPrompt(current *entity.DailyAnalytics, previous *entity.DailyAnalytics) string {
	prompt := fmt.Sprintf(`
Analyze the following daily rusunawa business trends:

TODAY'S METRICS:
- Date: %s
- Daily Bookings: %d
- Daily Revenue: Rp %.2f
- Daily Payments: %d`,
		current.Date.Format("2006-01-02"),
		current.DailyBookings,
		current.DailyRevenue,
		current.DailyPayments,
	)

	if previous != nil {
		prompt += fmt.Sprintf(`

YESTERDAY'S COMPARISON:
- Previous Bookings: %d
- Previous Revenue: Rp %.2f
- Previous Payments: %d`,
			previous.DailyBookings,
			previous.DailyRevenue,
			previous.DailyPayments,
		)
	}

	prompt += `

Provide daily trend analysis in the same JSON format as overall metrics, focusing on:
1. Day-over-day changes and their significance
2. Daily patterns and anomalies
3. Short-term recommendations
4. Risk factors for tomorrow`

	return prompt
}

// buildMonthlyPerformancePrompt creates a prompt for monthly performance analysis
func (s *service) buildMonthlyPerformancePrompt(current *entity.MonthlyAnalytics, previous *entity.MonthlyAnalytics) string {
	prompt := fmt.Sprintf(`
Analyze the following monthly rusunawa performance data:

THIS MONTH:
- Month: %02d/%d
- Monthly Revenue: Rp %.2f
- Monthly Bookings: %d
- Monthly Payments: %d`,
		current.Month, current.Year,
		current.MonthlyRevenue,
		current.MonthlyBookings,
		current.MonthlyPayments,
	)

	if previous != nil {
		prompt += fmt.Sprintf(`

PREVIOUS MONTH COMPARISON:
- Previous Revenue: Rp %.2f
- Previous Bookings: %d
- Previous Payments: %d`,
			previous.MonthlyRevenue,
			previous.MonthlyBookings,
			previous.MonthlyPayments,
		)
	}

	prompt += `

Provide monthly performance analysis focusing on:
1. Month-over-month growth/decline patterns
2. Seasonal trends and factors
3. Performance benchmarks and goals
4. Strategic recommendations for next month`

	return prompt
}

// buildRevenuePatternPrompt creates a prompt for revenue pattern analysis
func (s *service) buildRevenuePatternPrompt(revenueData []entity.RevenueByMethod) string {
	var revenueDetails strings.Builder
	totalRevenue := 0.0

	for _, revenue := range revenueData {
		revenueDetails.WriteString(fmt.Sprintf("- %s: Rp %.2f (%d transactions)\n",
			revenue.PaymentMethod, revenue.Amount, revenue.Count))
		totalRevenue += revenue.Amount
	}

	return fmt.Sprintf(`
Analyze the following revenue patterns for rusunawa:

REVENUE BY PAYMENT METHOD:
%s
TOTAL REVENUE: Rp %.2f

Provide revenue pattern analysis focusing on:
1. Payment method preferences and trends
2. Revenue optimization opportunities  
3. Payment method performance
4. Recommendations for payment strategy
5. Risk assessment for revenue streams

Return your analysis in a structured format with clear insights and actionable recommendations.`,
		revenueDetails.String(),
		totalRevenue,
	)
}

// parseAIResponse parses the AI response and structures it into AIAnalyticsResponse
func (s *service) parseAIResponse(response, analysisType string) (*entity.AIAnalyticsResponse, error) {
	// Try to extract JSON from the response
	var result entity.AIAnalyticsResponse

	// Look for JSON content in the response
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")

	if start == -1 || end == -1 || start >= end {
		// If no JSON found, create a structured response from text
		return s.parseTextResponse(response, analysisType)
	}

	jsonContent := response[start : end+1]

	// Try to unmarshal as our expected structure
	var parsed struct {
		Summary         string                  `json:"summary"`
		KeyInsights     []string                `json:"key_insights"`
		Recommendations []string                `json:"recommendations"`
		Trends          []entity.TrendAnalysis  `json:"trends"`
		RiskAssessments []entity.RiskAssessment `json:"risk_assessments"`
		Forecasts       []entity.Forecast       `json:"forecasts"`
	}

	if err := json.Unmarshal([]byte(jsonContent), &parsed); err != nil {
		// If JSON parsing fails, parse as text
		return s.parseTextResponse(response, analysisType)
	}

	// Convert parsed data to our response structure
	result.Summary = parsed.Summary
	result.KeyInsights = parsed.KeyInsights
	result.Recommendations = parsed.Recommendations
	result.Trends = parsed.Trends
	result.RiskAssessments = parsed.RiskAssessments
	result.Forecasts = parsed.Forecasts

	// Add performance analysis
	result.Performance = entity.PerformanceAnalysis{
		OverallScore:     s.calculateOverallScore(parsed.Trends),
		CategoryScores:   s.calculateCategoryScores(parsed.Trends),
		Benchmarks:       s.getBenchmarks(),
		ComparisonPeriod: "previous_period",
		Improvements:     s.extractImprovements(parsed.Recommendations),
	}

	return &result, nil
}

// parseTextResponse creates structured response from text when JSON parsing fails
func (s *service) parseTextResponse(response, analysisType string) (*entity.AIAnalyticsResponse, error) {
	lines := strings.Split(response, "\n")

	result := &entity.AIAnalyticsResponse{
		Summary:         "AI analysis completed successfully",
		KeyInsights:     []string{},
		Recommendations: []string{},
		Trends:          []entity.TrendAnalysis{},
		RiskAssessments: []entity.RiskAssessment{},
		Forecasts:       []entity.Forecast{},
	}

	var currentSection string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Detect sections
		lower := strings.ToLower(line)
		if strings.Contains(lower, "summary") || strings.Contains(lower, "overview") {
			currentSection = "summary"
			continue
		} else if strings.Contains(lower, "insight") || strings.Contains(lower, "finding") {
			currentSection = "insights"
			continue
		} else if strings.Contains(lower, "recommend") || strings.Contains(lower, "suggest") {
			currentSection = "recommendations"
			continue
		}

		// Add content to appropriate section
		switch currentSection {
		case "summary":
			if result.Summary == "AI analysis completed successfully" {
				result.Summary = line
			} else {
				result.Summary += " " + line
			}
		case "insights":
			if !strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "•") {
				line = "• " + line
			}
			result.KeyInsights = append(result.KeyInsights, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "•"))
		case "recommendations":
			if !strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "•") {
				line = "• " + line
			}
			result.Recommendations = append(result.Recommendations, strings.TrimPrefix(strings.TrimPrefix(line, "-"), "•"))
		}
	}

	// Add default trends and forecasts
	result.Trends = []entity.TrendAnalysis{
		{
			Metric:     "overall_performance",
			Direction:  "stable",
			Strength:   "moderate",
			Percentage: 5.0,
			Period:     "current",
			Context:    "Based on current data analysis",
		},
	}

	result.Performance = entity.PerformanceAnalysis{
		OverallScore:     75.0,
		CategoryScores:   map[string]float64{"efficiency": 75.0, "revenue": 80.0, "occupancy": 70.0},
		Benchmarks:       s.getBenchmarks(),
		ComparisonPeriod: "previous_period",
		Improvements:     result.Recommendations[:min(len(result.Recommendations), 3)],
	}

	return result, nil
}

// optimizePromptForModel adjusts prompt complexity based on model capabilities
func (s *service) optimizePromptForModel(prompt string, modelName string) string {
	// For fast models like Gemini and Llama, use simpler prompts
	if strings.Contains(modelName, "gemini") || strings.Contains(modelName, "llama") {
		// Extract key metrics and simplify
		if strings.Contains(prompt, "METRICS:") {
			return `Quickly analyze these housing metrics and provide 2 key insights:
` + prompt + `

Be brief and direct.`
		}
	}

	// For reasoning models, keep original detailed prompt
	return prompt
}

// assessDataQuality evaluates the quality of the analytics data
func (s *service) assessDataQuality(metrics *entity.AnalyticsMetrics) string {
	if metrics == nil {
		return "poor"
	}

	score := 0
	total := 0

	// Check if we have meaningful data
	if metrics.TotalRooms > 0 {
		score++
	}
	total++

	if metrics.TotalBookings > 0 {
		score++
	}
	total++

	if metrics.TotalRevenue > 0 {
		score++
	}
	total++

	if metrics.TotalBookings > 0 {
		score++
	}
	total++

	percentage := float64(score) / float64(total) * 100

	switch {
	case percentage >= 75:
		return "high"
	case percentage >= 50:
		return "good"
	case percentage >= 25:
		return "fair"
	default:
		return "poor"
	}
}

// calculateOverallScore calculates overall performance score from trends
func (s *service) calculateOverallScore(trends []entity.TrendAnalysis) float64 {
	if len(trends) == 0 {
		return 75.0 // Default score
	}

	totalScore := 0.0
	for _, trend := range trends {
		switch trend.Direction {
		case "increasing":
			switch trend.Strength {
			case "strong":
				totalScore += 90.0
			case "moderate":
				totalScore += 80.0
			default:
				totalScore += 70.0
			}
		case "stable":
			totalScore += 75.0
		case "decreasing":
			switch trend.Strength {
			case "strong":
				totalScore += 40.0
			case "moderate":
				totalScore += 60.0
			default:
				totalScore += 70.0
			}
		}
	}

	return totalScore / float64(len(trends))
}

// calculateCategoryScores calculates performance scores by category
func (s *service) calculateCategoryScores(trends []entity.TrendAnalysis) map[string]float64 {
	categories := map[string]float64{
		"revenue":      75.0,
		"occupancy":    80.0,
		"efficiency":   70.0,
		"satisfaction": 85.0,
	}

	// Update based on trends
	for _, trend := range trends {
		switch strings.ToLower(trend.Metric) {
		case "revenue", "payment":
			categories["revenue"] = s.getTrendScore(trend)
		case "occupancy", "booking":
			categories["occupancy"] = s.getTrendScore(trend)
		case "efficiency", "performance":
			categories["efficiency"] = s.getTrendScore(trend)
		}
	}

	return categories
}

// getTrendScore converts trend to numerical score
func (s *service) getTrendScore(trend entity.TrendAnalysis) float64 {
	baseScore := 75.0

	switch trend.Direction {
	case "increasing":
		switch trend.Strength {
		case "strong":
			return 90.0
		case "moderate":
			return 85.0
		default:
			return 80.0
		}
	case "decreasing":
		switch trend.Strength {
		case "strong":
			return 50.0
		case "moderate":
			return 65.0
		default:
			return 70.0
		}
	}

	return baseScore
}

// getBenchmarks returns industry benchmarks
func (s *service) getBenchmarks() map[string]float64 {
	return map[string]float64{
		"occupancy_rate":        85.0,
		"revenue_growth":        15.0,
		"customer_satisfaction": 4.2,
		"payment_success_rate":  95.0,
		"booking_conversion":    75.0,
	}
}

// extractImprovements extracts actionable improvements from recommendations
func (s *service) extractImprovements(recommendations []string) []string {
	improvements := make([]string, 0, min(len(recommendations), 5))

	for i, rec := range recommendations {
		if i >= 5 {
			break
		}
		improvements = append(improvements, rec)
	}

	return improvements
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
