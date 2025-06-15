package entity

import "time"

// AIAnalyticsRequest represents a request for AI analysis
type AIAnalyticsRequest struct {
	AnalyticsType string                 `json:"analytics_type"` // "overall", "daily", "monthly", "revenue"
	DateRange     *DateRangeAnalytics    `json:"date_range,omitempty"`
	Filters       map[string]interface{} `json:"filters,omitempty"`
}

// AIAnalyticsResponse represents AI-generated insights
type AIAnalyticsResponse struct {
	Summary         string              `json:"summary"`
	KeyInsights     []string            `json:"key_insights"`
	Recommendations []string            `json:"recommendations"`
	Trends          []TrendAnalysis     `json:"trends"`
	RiskAssessments []RiskAssessment    `json:"risk_assessments"`
	Forecasts       []Forecast          `json:"forecasts"`
	Performance     PerformanceAnalysis `json:"performance"`
	Metadata        AIAnalyticsMetadata `json:"metadata"`
}

// TrendAnalysis represents trend insights
type TrendAnalysis struct {
	Metric     string  `json:"metric"`
	Direction  string  `json:"direction"` // "increasing", "decreasing", "stable"
	Strength   string  `json:"strength"`  // "strong", "moderate", "weak"
	Percentage float64 `json:"percentage"`
	Period     string  `json:"period"`
	Context    string  `json:"context"`
}

// RiskAssessment represents risk analysis
type RiskAssessment struct {
	RiskType    string  `json:"risk_type"`
	Level       string  `json:"level"` // "high", "medium", "low"
	Probability float64 `json:"probability"`
	Impact      string  `json:"impact"`
	Mitigation  string  `json:"mitigation"`
}

// Forecast represents future predictions
type Forecast struct {
	Metric      string    `json:"metric"`
	Period      string    `json:"period"`
	Prediction  float64   `json:"prediction"`
	Confidence  float64   `json:"confidence"`
	ValidUntil  time.Time `json:"valid_until"`
	Assumptions []string  `json:"assumptions"`
}

// PerformanceAnalysis represents performance insights
type PerformanceAnalysis struct {
	OverallScore     float64            `json:"overall_score"`
	CategoryScores   map[string]float64 `json:"category_scores"`
	Benchmarks       map[string]float64 `json:"benchmarks"`
	ComparisonPeriod string             `json:"comparison_period"`
	Improvements     []string           `json:"improvements"`
}

// AIAnalyticsMetadata contains metadata about the AI analysis
type AIAnalyticsMetadata struct {
	GeneratedAt     time.Time `json:"generated_at"`
	DataPeriod      string    `json:"data_period"`
	ModelUsed       string    `json:"model_used"`
	Confidence      float64   `json:"confidence"`
	ProcessingTime  int64     `json:"processing_time_ms"`
	DataQuality     string    `json:"data_quality"`
	LimitationsNote string    `json:"limitations_note"`
}

// OpenRouterRequest represents the request structure for OpenRouter API
type OpenRouterRequest struct {
	Model       string              `json:"model"`
	Messages    []OpenRouterMessage `json:"messages"`
	MaxTokens   int                 `json:"max_tokens,omitempty"`
	Temperature float64             `json:"temperature,omitempty"`
	TopP        float64             `json:"top_p,omitempty"`
	Stream      bool                `json:"stream,omitempty"`
}

// OpenRouterMessage represents a message in the conversation
type OpenRouterMessage struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// OpenRouterResponse represents the response from OpenRouter API
type OpenRouterResponse struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"`
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []OpenRouterChoice `json:"choices"`
	Usage   OpenRouterUsage    `json:"usage"`
}

// OpenRouterChoice represents a choice in the response
type OpenRouterChoice struct {
	Index        int               `json:"index"`
	Message      OpenRouterMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

// OpenRouterUsage represents token usage information
type OpenRouterUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// OverallMetrics represents comprehensive business metrics for AI analysis
type OverallMetrics struct {
	TotalRevenue     float64   `json:"total_revenue"`
	TotalBookings    int       `json:"total_bookings"`
	TotalRooms       int       `json:"total_rooms"`
	ActiveBookings   int       `json:"active_bookings"`
	AvailableRooms   int       `json:"available_rooms"`
	PendingPayments  int       `json:"pending_payments"`
	VerifiedPayments int       `json:"verified_payments"`
	OccupancyRate    float64   `json:"occupancy_rate"`
	AverageRevenue   float64   `json:"average_revenue"`
	GrowthRate       float64   `json:"growth_rate"`
	CustomerSat      float64   `json:"customer_satisfaction"`
	PaymentSuccess   float64   `json:"payment_success_rate"`
	PeriodStart      time.Time `json:"period_start"`
	PeriodEnd        time.Time `json:"period_end"`
}

// AIAnalyticsConfig represents configuration for AI analytics using Google Gemini
type AIAnalyticsConfig struct {
	GeminiAPIKey   string  `json:"gemini_api_key"`
	ModelName      string  `json:"model_name"`
	MaxTokens      int     `json:"max_tokens"`
	Temperature    float64 `json:"temperature"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	RetryAttempts  int     `json:"retry_attempts"`
	CacheEnabled   bool    `json:"cache_enabled"`
	CacheDuration  int     `json:"cache_duration_minutes"`
}

// GeminiRequest represents the request structure for Google Gemini API
type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
}

// GeminiContent represents content in the Gemini request
type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart represents a part of the content
type GeminiPart struct {
	Text string `json:"text"`
}

// GeminiResponse represents the response from Google Gemini API
type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
}

// GeminiCandidate represents a candidate response
type GeminiCandidate struct {
	Content      GeminiContent `json:"content"`
	FinishReason string        `json:"finishReason,omitempty"`
	Index        int           `json:"index,omitempty"`
}
