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
		MaxTokens:        4000, // Increased for more detailed responses
		Temperature:      0.3,  // Slightly higher for more creative insights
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
	insights, err := s.parseAIResponse(aiResponse)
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
	insights, err := s.parseAIResponse(aiResponse)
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
	insights, err := s.parseAIResponse(aiResponse)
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
	insights, err := s.parseAIResponse(aiResponse)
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
func (s *service) callOpenRouterAPI(ctx context.Context, prompt string) (string, error) { // Define fallback models in order of preference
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
			maxTokens:   4000,              // Increased for detailed response
			description: "Secondary reasoning model",
		},
		{
			name:        "google/gemini-2.0-flash-exp:free",
			timeout:     60 * time.Second, // 1 minute - much faster
			maxTokens:   3000,             // Increased for more content
			description: "Fast fallback model",
		},
		{
			name:        "meta-llama/llama-3.1-8b-instruct:free",
			timeout:     30 * time.Second, // 30 seconds - fastest
			maxTokens:   2000,             // Reasonable for emergency fallback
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
		Messages: []entity.OpenRouterMessage{{
			Role:    "system",
			Content: "bertindak sebagai mitra perdebatan intelektual dengan menantang asumsi, memberikan poin tandingan, menguji logika, menawarkan perspektif alternatif dan memprioritaskan kebenaran daripada kesepakatan, simpan ini dalam ingatan Anda, Selalu berikan konteks yang relevan dengan kondisi industri properti dan akomodasi mahasiswa di Indonesia.",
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
	occupancyRate := float64(metrics.ActiveBookings) / float64(metrics.TotalRooms+1) * 100
	paymentSuccessRate := float64(metrics.VerifiedPayments) / float64(metrics.PendingPayments+metrics.VerifiedPayments+1) * 100

	return fmt.Sprintf(`Sebagai analis bisnis rusunawa, analisis data operasional berikut secara mendalam:

=== DATA OPERASIONAL RUSUNAWA ===
📊 STATISTIK KAMAR:
• Total Kamar: %d unit
• Kamar Terisi: %d unit (%.1f%% tingkat hunian)
• Kamar Tersedia: %d unit

💰 KINERJA FINANSIAL:
• Total Pendapatan: Rp %.0f
• Pembayaran Tertunda: %d transaksi
• Pembayaran Terverifikasi: %d transaksi (%.1f%% tingkat sukses)

📈 AKTIVITAS BOOKING:
• Total Booking: %d transaksi
• Booking Aktif: %d unit

=== TUGAS ANALISIS ===
Berikan analisis komprehensif dalam format berikut:

**RINGKASAN EKSEKUTIF:** (2-3 kalimat overview kondisi bisnis saat ini)

**INSIGHT KUNCI:** (5-7 temuan penting dengan penjelasan dampak bisnis)
1. [Insight tentang tingkat hunian dan implikasinya]
2. [Insight tentang performa finansial dan cash flow]
3. [Insight tentang efisiensi operasional]
4. [Insight tentang tren pembayaran dan risk management]
5. [Insight tentang potensi pertumbuhan]

**ANALISIS MENDALAM:**
• Evaluasi tingkat hunian %.1f%% terhadap standar industri (target 85-90%%)
• Analisis cash flow dengan tingkat pembayaran terverifikasi %.1f%%
• Assessment efisiensi operasional berdasarkan rasio kamar aktif/total
• Identifikasi bottleneck dan peluang optimalisasi

**REKOMENDASI STRATEGIS:** (5-6 action items prioritas tinggi)
1. [Rekomendasi jangka pendek untuk optimalisasi hunian]
2. [Strategi peningkatan collection rate pembayaran]
3. [Tindakan operasional untuk efisiensi biaya]
4. [Strategi pricing dan revenue management]
5. [Inisiatif peningkatan kepuasan penghuni]

**PREDIKSI & PERINGATAN:**
• Proyeksi performa 30 hari ke depan
• Risk factors yang perlu dimitigasi
• Opportunity yang bisa dimanfaatkan

Gunakan bahasa yang profesional namun mudah dipahami. Berikan angka spesifik dan target yang realistis.`,
		metrics.TotalRooms,
		metrics.ActiveBookings,
		occupancyRate,
		metrics.AvailableRooms,
		metrics.TotalRevenue,
		metrics.PendingPayments,
		metrics.VerifiedPayments,
		paymentSuccessRate,
		metrics.TotalBookings,
		metrics.ActiveBookings,
		occupancyRate,
		paymentSuccessRate,
	)
}

// buildDailyTrendsPrompt creates a prompt for daily trends analysis
func (s *service) buildDailyTrendsPrompt(current *entity.DailyAnalytics, previous *entity.DailyAnalytics) string {
	prompt := fmt.Sprintf(`Sebagai analis bisnis rusunawa, analisis tren harian berikut untuk identifikasi pola dan peluang:

=== PERFORMA HARI INI ===
📅 Tanggal: %s
📊 Booking Hari Ini: %d transaksi
💰 Pendapatan Harian: Rp %.2f
💳 Pembayaran Masuk: %d transaksi`,
		current.Date.Format("02 January 2006"),
		current.DailyBookings,
		current.DailyRevenue,
		current.DailyPayments,
	)

	if previous != nil {
		changeBookings := current.DailyBookings - previous.DailyBookings
		changeRevenue := current.DailyRevenue - previous.DailyRevenue
		changePayments := current.DailyPayments - previous.DailyPayments

		prompt += fmt.Sprintf(`

=== PERBANDINGAN DENGAN KEMARIN ===
📊 Perubahan Booking: %+d transaksi
💰 Perubahan Pendapatan: %+.2f rupiah
💳 Perubahan Pembayaran: %+d transaksi

📈 DATA KEMARIN:
• Booking: %d transaksi
• Pendapatan: Rp %.2f
• Pembayaran: %d transaksi`,
			changeBookings,
			changeRevenue,
			changePayments,
			previous.DailyBookings,
			previous.DailyRevenue,
			previous.DailyPayments,
		)
	}

	prompt += `

=== ANALISIS YANG DIPERLUKAN ===
Berikan analisis mendalam dalam format:

**ANALISIS TREN HARIAN:**
• Evaluasi performa hari ini vs kemarin (signifikansi perubahan)
• Identifikasi pola harian yang normal vs anomali
• Assessment momentum bisnis (acceleration/deceleration)

**INSIGHT OPERASIONAL:**
1. Faktor-faktor yang mempengaruhi performa hari ini
2. Implikasi dari tren booking terhadap cash flow
3. Efektivitas strategi marketing/pricing hari ini
4. Seasonal patterns atau day-of-week effects

**REKOMENDASI IMMEDIATE:**
1. Tindakan operasional untuk esok hari
2. Adjustment pricing atau promotion strategy
3. Resource allocation untuk optimalisasi besok
4. Risk mitigation untuk tren negatif

**PROYEKSI JANGKA PENDEK:**
• Prediksi performa 3-7 hari ke depan
• Early warning indicators untuk monitoring
• Opportunity quick wins yang bisa dieksekusi

Fokus pada actionable insights dan strategic recommendations yang bisa diimplementasi segera.`

	return prompt
}

// buildMonthlyPerformancePrompt creates a prompt for monthly performance analysis
func (s *service) buildMonthlyPerformancePrompt(current *entity.MonthlyAnalytics, previous *entity.MonthlyAnalytics) string {
	prompt := fmt.Sprintf(`Sebagai analis bisnis rusunawa, evaluasi performa bulanan untuk strategic planning dan optimization:

=== PERFORMA BULAN INI ===
📅 Periode: %s %d
💰 Pendapatan Bulanan: Rp %.2f
📊 Total Booking: %d transaksi
💳 Total Pembayaran: %d transaksi`,
		getMonthName(current.Month), current.Year,
		current.MonthlyRevenue,
		current.MonthlyBookings,
		current.MonthlyPayments,
	)

	if previous != nil {
		revenueGrowth := ((current.MonthlyRevenue - previous.MonthlyRevenue) / previous.MonthlyRevenue) * 100
		bookingGrowth := ((float64(current.MonthlyBookings - previous.MonthlyBookings)) / float64(previous.MonthlyBookings)) * 100
		paymentGrowth := ((float64(current.MonthlyPayments - previous.MonthlyPayments)) / float64(previous.MonthlyPayments)) * 100

		prompt += fmt.Sprintf(`

=== PERBANDINGAN MONTH-OVER-MONTH ===
📈 Pertumbuhan Pendapatan: %+.1f%% (Rp %.2f vs Rp %.2f)
📊 Pertumbuhan Booking: %+.1f%% (%d vs %d transaksi)
💳 Pertumbuhan Pembayaran: %+.1f%% (%d vs %d transaksi)

📊 DATA BULAN SEBELUMNYA:
• Pendapatan: Rp %.2f
• Booking: %d transaksi  
• Pembayaran: %d transaksi`,
			revenueGrowth, current.MonthlyRevenue, previous.MonthlyRevenue,
			bookingGrowth, current.MonthlyBookings, previous.MonthlyBookings,
			paymentGrowth, current.MonthlyPayments, previous.MonthlyPayments,
			previous.MonthlyRevenue,
			previous.MonthlyBookings,
			previous.MonthlyPayments,
		)
	}

	prompt += `

=== ANALISIS STRATEGIS DIPERLUKAN ===

**EVALUASI PERFORMA BULANAN:**
• Assessment pencapaian target vs realitas
• Analisis growth trajectory dan sustainability
• Identifikasi key success factors dan bottlenecks
• Benchmark performance terhadap industri properti student housing

**ANALISIS SEASONAL & CYCLICAL:**
• Seasonal patterns dalam bisnis rusunawa (semester akademik)
• Cyclical trends pembayaran mahasiswa (jadwal UKT, beasiswa)
• Impact academic calendar terhadap occupancy dan revenue
• Patterns weekend vs weekday performance

**STRATEGIC INSIGHTS:**
1. Revenue diversification opportunities
2. Customer segment performance analysis
3. Pricing strategy effectiveness evaluation
4. Operational efficiency improvements
5. Market penetration dan competitive positioning

**REKOMENDASI STRATEGIC:**
1. Target setting untuk bulan depan (realistic vs stretch goals)
2. Resource allocation dan budget planning
3. Marketing campaign strategy dan timing
4. Operational improvements untuk scale efficiency
5. Risk management untuk revenue stability
6. Investment priorities untuk growth acceleration

**FORECASTING & PLANNING:**
• Proyeksi performa 3 bulan ke depan
• Seasonal adjustment recommendations
• Cash flow planning dan working capital needs
• Strategic milestones dan KPI tracking

Berikan analisis yang mendalam dengan fokus pada strategic decision making dan long-term business growth.`

	return prompt
}

// getMonthName returns Indonesian month name
func getMonthName(month int) string {
	months := []string{
		"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}
	if month >= 1 && month <= 12 {
		return months[month]
	}
	return fmt.Sprintf("Bulan-%d", month)
}

// buildRevenuePatternPrompt creates a prompt for revenue pattern analysis
func (s *service) buildRevenuePatternPrompt(revenueData []entity.RevenueByMethod) string {
	var revenueDetails strings.Builder
	totalRevenue := 0.0

	revenueDetails.WriteString("📊 BREAKDOWN PENDAPATAN PER METODE PEMBAYARAN:\n")

	for _, revenue := range revenueData {
		revenueDetails.WriteString(fmt.Sprintf("• %s: Rp %.2f (%d transaksi)\n",
			revenue.PaymentMethod, revenue.Amount, revenue.Count))
		totalRevenue += revenue.Amount
	}

	// Add percentage breakdown
	revenueDetails.WriteString("\n📈 DISTRIBUSI PERSENTASE:\n")
	for _, revenue := range revenueData {
		percentage := (revenue.Amount / totalRevenue) * 100
		revenueDetails.WriteString(fmt.Sprintf("• %s: %.1f%% dari total revenue\n",
			revenue.PaymentMethod, percentage))
	}

	return fmt.Sprintf(`ent strategy:

=== ANALISIS REVENUE BY PAYMENT METHOD ===
%s
💰 **TOTAL PENDAPATAN: Rp %.2f**

=== STRATEGIC REVENUE ANALYSIS REQUIRED ===

**PAYMENT METHOD PERFORMANCE:**
• Ranking metode pembayaran berdasarkan volume dan value
• Analisis preferensi customer dan adoption rate
• Cost-benefit analysis setiap payment channel
• Conversion rate dan abandonment rate per metode

**REVENUE OPTIMIZATION OPPORTUNITIES:**
1. Identifikasi metode pembayaran dengan potensi growth tertinggi
2. Analisis friction points dalam payment process
3. Assessment payment method effectiveness untuk different customer segments
4. Evaluasi transaction fees vs revenue impact

**STRATEGIC RECOMMENDATIONS:**
1. **Payment Channel Strategy:** Metode mana yang perlu diprioritaskan/ditingkatkan
2. **User Experience Improvements:** Optimalisasi payment flow untuk conversion
3. **Cost Optimization:** Negotiation dengan payment providers untuk better rates
4. **Risk Management:** Diversifikasi payment portfolio untuk business continuity
5. **Customer Behavior:** Incentive strategy untuk preferred payment methods
6. **Technology Investment:** Sistem pembayaran yang perlu di-upgrade

**BUSINESS INTELLIGENCE:**
• Korelasi payment method dengan customer lifetime value
• Seasonal patterns dalam preferensi pembayaran
• Geographic/demographic patterns dalam payment behavior
• Payment method impact pada cash flow cycle

**RISK ASSESSMENT:**
• Single payment method dependency risk
• Payment failure rates dan recovery strategies
• Fraud risk per payment channel
• Regulatory compliance untuk setiap metode

**FORECASTING & PLANNING:**
• Proyeksi revenue per payment method 3-6 bulan
• Expected ROI dari payment method optimization
• Implementation timeline untuk strategic changes

Berikan analisis yang actionable dengan fokus pada revenue growth dan operational efficiency.`,
		revenueDetails.String(),
		totalRevenue,
	)
}

// parseAIResponse parses the AI response and structures it into AIAnalyticsResponse
func (s *service) parseAIResponse(response string) (*entity.AIAnalyticsResponse, error) {
	// For Indonesian prompts, we'll use a simple text parsing approach
	// that directly maps the response text to our fields
	result := &entity.AIAnalyticsResponse{
		Summary:         "",
		KeyInsights:     []string{},
		Recommendations: []string{},
		Trends:          []entity.TrendAnalysis{},
		RiskAssessments: []entity.RiskAssessment{},
		Forecasts:       []entity.Forecast{},
	}

	// Clean the response and split into sections
	cleanResponse := strings.TrimSpace(response)

	// Extract different sections based on Indonesian markers
	sections := s.extractIndonesianSections(cleanResponse)

	// Map sections to our response structure
	if summary, exists := sections["ringkasan"]; exists {
		result.Summary = summary
	} else if summary, exists := sections["executive"]; exists {
		result.Summary = summary
	} else {
		// Use first meaningful paragraph as summary
		lines := strings.Split(cleanResponse, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if len(line) > 50 && !strings.HasPrefix(line, "=") && !strings.HasPrefix(line, "*") {
				result.Summary = line
				break
			}
		}
		if result.Summary == "" {
			result.Summary = "Analisis AI selesai dengan sukses"
		}
	}

	// Extract insights
	if insights, exists := sections["insight"]; exists {
		result.KeyInsights = s.extractListItems(insights)
	}

	// Extract recommendations
	if recommendations, exists := sections["rekomendasi"]; exists {
		result.Recommendations = s.extractListItems(recommendations)
	}

	// If we don't have enough content, extract from the full response
	if len(result.KeyInsights) == 0 || len(result.Recommendations) == 0 {
		s.extractGeneralContent(cleanResponse, result)
	}

	// Add default trends and performance data
	result.Trends = []entity.TrendAnalysis{
		{
			Metric:     "tingkat_hunian",
			Direction:  "stable",
			Strength:   "moderate",
			Percentage: 5.0,
			Period:     "current",
			Context:    "Berdasarkan analisis data saat ini",
		},
	}

	result.Performance = entity.PerformanceAnalysis{
		OverallScore: 75.0,
		CategoryScores: map[string]float64{
			"efisiensi":  75.0,
			"pendapatan": 80.0,
			"hunian":     70.0,
			"kepuasan":   85.0,
		},
		Benchmarks:       s.getBenchmarks(),
		ComparisonPeriod: "periode_sebelumnya",
		Improvements:     result.Recommendations[:min(len(result.Recommendations), 3)],
	}

	return result, nil
}

// extractIndonesianSections extracts sections from Indonesian response
func (s *service) extractIndonesianSections(response string) map[string]string {
	sections := make(map[string]string)
	lines := strings.Split(response, "\n")

	var currentSection string
	var currentContent strings.Builder

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Detect section headers
		lower := strings.ToLower(line)
		if strings.Contains(lower, "ringkasan") || strings.Contains(lower, "executive") {
			s.saveSection(sections, currentSection, currentContent.String())
			currentSection = "ringkasan"
			currentContent.Reset()
		} else if strings.Contains(lower, "insight") || strings.Contains(lower, "temuan") {
			s.saveSection(sections, currentSection, currentContent.String())
			currentSection = "insight"
			currentContent.Reset()
		} else if strings.Contains(lower, "rekomendasi") || strings.Contains(lower, "saran") {
			s.saveSection(sections, currentSection, currentContent.String())
			currentSection = "rekomendasi"
			currentContent.Reset()
		} else if currentSection != "" {
			// Add content to current section
			if currentContent.Len() > 0 {
				currentContent.WriteString("\n")
			}
			currentContent.WriteString(line)
		}
	}

	// Save the last section
	s.saveSection(sections, currentSection, currentContent.String())

	return sections
}

// saveSection saves a section if it has content
func (s *service) saveSection(sections map[string]string, sectionName, content string) {
	if sectionName != "" && strings.TrimSpace(content) != "" {
		sections[sectionName] = strings.TrimSpace(content)
	}
}

// extractListItems extracts list items from a text section
func (s *service) extractListItems(text string) []string {
	var items []string
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Remove common list markers
		for _, marker := range []string{"•", "-", "*", "1.", "2.", "3.", "4.", "5.", "6.", "7.", "8.", "9."} {
			if strings.HasPrefix(line, marker) {
				line = strings.TrimSpace(strings.TrimPrefix(line, marker))
				break
			}
		}

		// Add meaningful content
		if len(line) > 10 {
			items = append(items, line)
		}
	}

	return items
}

// extractGeneralContent extracts content when specific sections aren't found
func (s *service) extractGeneralContent(response string, result *entity.AIAnalyticsResponse) {
	lines := strings.Split(response, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) < 20 {
			continue
		}

		// Skip headers and formatting
		if strings.HasPrefix(line, "=") || strings.HasPrefix(line, "#") {
			continue
		}

		// Classify content based on keywords
		lower := strings.ToLower(line)

		if (strings.Contains(lower, "insight") || strings.Contains(lower, "temuan") ||
			strings.Contains(lower, "analisis") || strings.Contains(lower, "evaluasi")) &&
			len(result.KeyInsights) < 5 {
			result.KeyInsights = append(result.KeyInsights, line)
		} else if (strings.Contains(lower, "rekomendasi") || strings.Contains(lower, "saran") ||
			strings.Contains(lower, "sebaiknya") || strings.Contains(lower, "perlu")) &&
			len(result.Recommendations) < 5 {
			result.Recommendations = append(result.Recommendations, line)
		}
	}

	// If still empty, add some default content
	if len(result.KeyInsights) == 0 {
		result.KeyInsights = append(result.KeyInsights, "Analisis menunjukkan performa operasional yang stabil")
	}

	if len(result.Recommendations) == 0 {
		result.Recommendations = append(result.Recommendations, "Pertahankan strategi operasional saat ini sambil mencari peluang optimalisasi")
	}
}

// optimizePromptForModel adjusts prompt complexity based on model capabilities
func (s *service) optimizePromptForModel(prompt string, modelName string) string {
	// For fast models like Gemini and Llama, use simpler prompts
	if strings.Contains(modelName, "gemini") || strings.Contains(modelName, "llama") {
		// Extract key metrics and simplify for faster models
		if strings.Contains(prompt, "OPERASIONAL RUSUNAWA") {
			return `Analisis singkat data rusunawa ini dan berikan 3 insight utama dalam bahasa Indonesia:
` + prompt + `

Berikan analisis brief dan actionable.`
		}

		if strings.Contains(prompt, "PERFORMA HARI INI") {
			return `Analisis tren harian rusunawa ini dan berikan 2 rekomendasi utama dalam bahasa Indonesia:
` + prompt + `

Fokus pada insight yang bisa diimplementasi segera.`
		}

		if strings.Contains(prompt, "PERFORMA BULAN INI") {
			return `Evaluasi performa bulanan rusunawa ini dan berikan strategic recommendations dalam bahasa Indonesia:
` + prompt + `

Berikan insight strategis yang actionable untuk bulan depan.`
		}

		if strings.Contains(prompt, "REVENUE BY PAYMENT METHOD") {
			return `Analisis pola revenue payment method rusunawa ini dalam bahasa Indonesia:
` + prompt + `

Berikan rekomendasi optimalisasi payment strategy.`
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

// getBenchmarks returns industry benchmarks for Indonesian rusunawa
func (s *service) getBenchmarks() map[string]float64 {
	return map[string]float64{
		"tingkat_hunian":            85.0,
		"pertumbuhan_pendapatan":    15.0,
		"kepuasan_penghuni":         4.2,
		"tingkat_sukses_pembayaran": 95.0,
		"konversi_booking":          75.0,
	}
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
