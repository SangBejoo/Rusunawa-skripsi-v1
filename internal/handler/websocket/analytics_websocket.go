package websocket

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	aiAnalyticsService "github.com/SangBejoo/Rusunawa/internal/service/ai_analytics"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"github.com/gorilla/websocket"
)

// requireStaffAuth validates a Bearer JWT for websocket upgrades.
// Staff identity (admin) OR a verified tenant token is required; analytics
// streams are staff-only in practice. Query-string tokens are rejected to
// avoid logging/leakage — header only.
func requireStaffAuth(r *http.Request) error {
	tokens := []string{r.Header.Get("Authorization")}
	if len(tokens) == 0 || tokens[0] == "" {
		return fmt.Errorf("unauthenticated")
	}
	tok := strings.TrimSpace(tokens[0])
	if len(tok) < 7 || !strings.EqualFold(tok[:7], "Bearer ") {
		return fmt.Errorf("invalid authorization format")
	}
	tok = strings.TrimSpace(tok[7:])
	m := jwt.NewManager()
	if _, err := m.VerifyUserToken(tok); err == nil {
		return nil
	}
	if _, err := m.VerifyTenantToken(tok); err == nil {
		return nil
	}
	return fmt.Errorf("invalid token")
}

func guard(w http.ResponseWriter, r *http.Request) bool {
	if err := requireStaffAuth(r); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return false
	}
	_ = context.Background()
	_ = strconv.Itoa
	return true
}

// StreamingMessage represents a message sent over WebSocket
type StreamingMessage struct {
	Type      string      `json:"type"`               // "chunk", "complete", "error"
	Content   string      `json:"content"`            // The actual content chunk
	Timestamp time.Time   `json:"timestamp"`          // When this chunk was generated
	Metadata  interface{} `json:"metadata,omitempty"` // Optional metadata
}

// AnalyticsWebSocketHandler handles WebSocket connections for streaming analytics
type AnalyticsWebSocketHandler struct {
	aiService aiAnalyticsService.Service
	upgrader  websocket.Upgrader
}

// NewAnalyticsWebSocketHandler creates a new WebSocket handler
func NewAnalyticsWebSocketHandler(aiService aiAnalyticsService.Service) *AnalyticsWebSocketHandler {
	return &AnalyticsWebSocketHandler{
		aiService: aiService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}
}

// HandleOverallMetricsStream handles streaming overall metrics analysis
func (h *AnalyticsWebSocketHandler) HandleOverallMetricsStream(w http.ResponseWriter, r *http.Request) {
	if !guard(w, r) {
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	ctx := r.Context()

	// Send initial message
	h.sendMessage(conn, StreamingMessage{
		Type:      "status",
		Content:   "🚀 Memulai analisis metrik keseluruhan...",
		Timestamp: time.Now(),
	})

	// Create callback function for streaming
	callback := func(chunk string, isComplete bool) error {
		messageType := "chunk"
		if isComplete {
			messageType = "complete"
		}

		return h.sendMessage(conn, StreamingMessage{
			Type:      messageType,
			Content:   chunk,
			Timestamp: time.Now(),
		})
	}

	// Start streaming analysis
	if err := h.aiService.AnalyzeOverallMetricsStream(ctx, callback); err != nil {
		h.sendMessage(conn, StreamingMessage{
			Type:      "error",
			Content:   fmt.Sprintf("❌ Error: %v", err),
			Timestamp: time.Now(),
		})
	}
}

// HandleDailyTrendsStream handles streaming daily trends analysis
func (h *AnalyticsWebSocketHandler) HandleDailyTrendsStream(w http.ResponseWriter, r *http.Request) {
	if !guard(w, r) {
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	ctx := r.Context()

	// Parse date parameter
	dateStr := r.URL.Query().Get("date")
	var date time.Time
	if dateStr != "" {
		if parsedDate, err := time.Parse("2006-01-02", dateStr); err == nil {
			date = parsedDate
		} else {
			date = time.Now()
		}
	} else {
		date = time.Now()
	}

	// Send initial message
	h.sendMessage(conn, StreamingMessage{
		Type:      "status",
		Content:   fmt.Sprintf("📊 Menganalisis tren harian untuk %s...", date.Format("02 January 2006")),
		Timestamp: time.Now(),
	})

	// Create callback function for streaming
	callback := func(chunk string, isComplete bool) error {
		messageType := "chunk"
		if isComplete {
			messageType = "complete"
		}

		return h.sendMessage(conn, StreamingMessage{
			Type:      messageType,
			Content:   chunk,
			Timestamp: time.Now(),
		})
	}

	// Start streaming analysis
	if err := h.aiService.AnalyzeDailyTrendsStream(ctx, date, callback); err != nil {
		h.sendMessage(conn, StreamingMessage{
			Type:      "error",
			Content:   fmt.Sprintf("❌ Error: %v", err),
			Timestamp: time.Now(),
		})
	}
}

// HandleMonthlyPerformanceStream handles streaming monthly performance analysis
func (h *AnalyticsWebSocketHandler) HandleMonthlyPerformanceStream(w http.ResponseWriter, r *http.Request) {
	if !guard(w, r) {
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	ctx := r.Context()

	// Parse year and month parameters
	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")

	year := time.Now().Year()
	month := int(time.Now().Month())

	if yearStr != "" {
		if parsedYear, err := strconv.Atoi(yearStr); err == nil {
			year = parsedYear
		}
	}

	if monthStr != "" {
		if parsedMonth, err := strconv.Atoi(monthStr); err == nil {
			month = parsedMonth
		}
	}

	// Send initial message
	monthNames := []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	h.sendMessage(conn, StreamingMessage{
		Type:      "status",
		Content:   fmt.Sprintf("📈 Menganalisis performa bulanan %s %d...", monthNames[month], year),
		Timestamp: time.Now(),
	})

	// Create callback function for streaming
	callback := func(chunk string, isComplete bool) error {
		messageType := "chunk"
		if isComplete {
			messageType = "complete"
		}

		return h.sendMessage(conn, StreamingMessage{
			Type:      messageType,
			Content:   chunk,
			Timestamp: time.Now(),
		})
	}

	// Start streaming analysis
	if err := h.aiService.AnalyzeMonthlyPerformanceStream(ctx, year, month, callback); err != nil {
		h.sendMessage(conn, StreamingMessage{
			Type:      "error",
			Content:   fmt.Sprintf("❌ Error: %v", err),
			Timestamp: time.Now(),
		})
	}
}

// HandleRevenuePatternsStream handles streaming revenue patterns analysis
func (h *AnalyticsWebSocketHandler) HandleRevenuePatternsStream(w http.ResponseWriter, r *http.Request) {
	if !guard(w, r) {
		return
	}
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	ctx := r.Context()

	// Parse filter parameters (you can extend this based on your filter structure)
	var filter *entity.AnalyticsFilter
	// For now, using nil filter - you can implement parameter parsing here

	// Send initial message
	h.sendMessage(conn, StreamingMessage{
		Type:      "status",
		Content:   "💰 Menganalisis pola pendapatan...",
		Timestamp: time.Now(),
	})

	// Create callback function for streaming
	callback := func(chunk string, isComplete bool) error {
		messageType := "chunk"
		if isComplete {
			messageType = "complete"
		}

		return h.sendMessage(conn, StreamingMessage{
			Type:      messageType,
			Content:   chunk,
			Timestamp: time.Now(),
		})
	}

	// Start streaming analysis
	if err := h.aiService.AnalyzeRevenuePatternsStream(ctx, filter, callback); err != nil {
		h.sendMessage(conn, StreamingMessage{
			Type:      "error",
			Content:   fmt.Sprintf("❌ Error: %v", err),
			Timestamp: time.Now(),
		})
	}
}

// sendMessage sends a message over WebSocket connection
func (h *AnalyticsWebSocketHandler) sendMessage(conn *websocket.Conn, msg StreamingMessage) error {
	return conn.WriteJSON(msg)
}

// RegisterRoutes registers WebSocket routes (to be called from your main router)
func (h *AnalyticsWebSocketHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ws/analytics/overall-metrics", h.HandleOverallMetricsStream)
	mux.HandleFunc("/ws/analytics/daily-trends", h.HandleDailyTrendsStream)
	mux.HandleFunc("/ws/analytics/monthly-performance", h.HandleMonthlyPerformanceStream)
	mux.HandleFunc("/ws/analytics/revenue-patterns", h.HandleRevenuePatternsStream)
}
