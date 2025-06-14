package entity

import "time"

// AnalyticsMetrics represents basic analytics metrics
type AnalyticsMetrics struct {
	TotalRevenue     float64 `json:"totalRevenue"`
	TotalBookings    int     `json:"totalBookings"`
	TotalRooms       int     `json:"totalRooms"`
	ActiveBookings   int     `json:"activeBookings"`
	AvailableRooms   int     `json:"availableRooms"`
	PendingPayments  int     `json:"pendingPayments"`
	VerifiedPayments int     `json:"verifiedPayments"`
}

// DailyAnalytics represents daily analytics data
type DailyAnalytics struct {
	Date          time.Time `json:"date"`
	DailyRevenue  float64   `json:"dailyRevenue"`
	DailyBookings int       `json:"dailyBookings"`
	DailyPayments int       `json:"dailyPayments"`
	CreatedAt     time.Time `json:"createdAt"`
}

// MonthlyAnalytics represents monthly analytics data
type MonthlyAnalytics struct {
	Year            int       `json:"year"`
	Month           int       `json:"month"`
	MonthlyRevenue  float64   `json:"monthlyRevenue"`
	MonthlyBookings int       `json:"monthlyBookings"`
	MonthlyPayments int       `json:"monthlyPayments"`
	CreatedAt       time.Time `json:"createdAt"`
}

// RevenueByMethod represents revenue breakdown by payment method
type RevenueByMethod struct {
	PaymentMethod string  `json:"paymentMethod"`
	Amount        float64 `json:"amount"`
	Count         int     `json:"count"`
}

// DateRange represents a date range filter
type DateRangeAnalytics struct {
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
}

// AnalyticsFilter represents filters for analytics queries
type AnalyticsFilter struct {
	DateRange     *DateRangeAnalytics `json:"dateRange,omitempty"`
	PaymentStatus string              `json:"paymentStatus,omitempty"`
	BookingStatus string              `json:"bookingStatus,omitempty"`
}
