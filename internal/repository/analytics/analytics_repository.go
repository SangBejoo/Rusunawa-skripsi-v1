package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type Repository interface {
	GetOverallMetrics(ctx context.Context) (*entity.AnalyticsMetrics, error)
	GetDailyAnalytics(ctx context.Context, date time.Time) (*entity.DailyAnalytics, error)
	GetMonthlyAnalytics(ctx context.Context, year, month int) (*entity.MonthlyAnalytics, error)
	GetRevenueByMethod(ctx context.Context, filter *entity.AnalyticsFilter) ([]entity.RevenueByMethod, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetOverallMetrics(ctx context.Context) (*entity.AnalyticsMetrics, error) {
	metrics := &entity.AnalyticsMetrics{}

	// Get total revenue from verified payments
	revenueQuery := `
		SELECT COALESCE(SUM(amount), 0) as total_revenue
		FROM payments 
		WHERE status = 'verified'
	`
	err := r.db.QueryRowContext(ctx, revenueQuery).Scan(&metrics.TotalRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get total revenue: %w", err)
	}

	// Get total bookings
	bookingsQuery := `SELECT COUNT(*) as total_bookings FROM bookings`
	err = r.db.QueryRowContext(ctx, bookingsQuery).Scan(&metrics.TotalBookings)
	if err != nil {
		return nil, fmt.Errorf("failed to get total bookings: %w", err)
	}
	// Get active bookings
	activeBookingsQuery := `
		SELECT COUNT(*) as active_bookings 
		FROM bookings 
		WHERE status IN ('approved', 'completed')
	`
	err = r.db.QueryRowContext(ctx, activeBookingsQuery).Scan(&metrics.ActiveBookings)
	if err != nil {
		return nil, fmt.Errorf("failed to get active bookings: %w", err)
	}

	// Get total rooms
	roomsQuery := `SELECT COUNT(*) as total_rooms FROM rooms`
	err = r.db.QueryRowContext(ctx, roomsQuery).Scan(&metrics.TotalRooms)
	if err != nil {
		return nil, fmt.Errorf("failed to get total rooms: %w", err)
	}

	// Get available rooms (simplified count)
	availableRoomsQuery := `SELECT COUNT(*) as available_rooms FROM rooms`
	err = r.db.QueryRowContext(ctx, availableRoomsQuery).Scan(&metrics.AvailableRooms)
	if err != nil {
		return nil, fmt.Errorf("failed to get available rooms: %w", err)
	}

	// Get payment counts
	verifiedPaymentsQuery := `SELECT COUNT(*) FROM payments WHERE status = 'verified'`
	err = r.db.QueryRowContext(ctx, verifiedPaymentsQuery).Scan(&metrics.VerifiedPayments)
	if err != nil {
		return nil, fmt.Errorf("failed to get verified payments: %w", err)
	}

	pendingPaymentsQuery := `SELECT COUNT(*) FROM payments WHERE status = 'pending'`
	err = r.db.QueryRowContext(ctx, pendingPaymentsQuery).Scan(&metrics.PendingPayments)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}

	return metrics, nil
}

func (r *repository) GetDailyAnalytics(ctx context.Context, date time.Time) (*entity.DailyAnalytics, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	analytics := &entity.DailyAnalytics{
		Date:      startOfDay,
		CreatedAt: time.Now(),
	}
	// Get daily revenue
	revenueQuery := `
		SELECT COALESCE(SUM(amount), 0) as daily_revenue
		FROM payments 
		WHERE status = 'verified' 
		AND verified_at >= $1 AND verified_at < $2
	`
	err := r.db.QueryRowContext(ctx, revenueQuery, startOfDay, endOfDay).Scan(&analytics.DailyRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily revenue: %w", err)
	}

	// Get daily bookings
	bookingsQuery := `
		SELECT COUNT(*) as daily_bookings
		FROM bookings 
		WHERE created_at >= $1 AND created_at < $2
	`
	err = r.db.QueryRowContext(ctx, bookingsQuery, startOfDay, endOfDay).Scan(&analytics.DailyBookings)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily bookings: %w", err)
	}

	// Get daily payments
	paymentsQuery := `
		SELECT COUNT(*) as daily_payments
		FROM payments 
		WHERE created_at >= $1 AND created_at < $2
	`
	err = r.db.QueryRowContext(ctx, paymentsQuery, startOfDay, endOfDay).Scan(&analytics.DailyPayments)
	if err != nil {
		return nil, fmt.Errorf("failed to get daily payments: %w", err)
	}

	return analytics, nil
}

func (r *repository) GetMonthlyAnalytics(ctx context.Context, year, month int) (*entity.MonthlyAnalytics, error) {
	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	analytics := &entity.MonthlyAnalytics{
		Year:      year,
		Month:     month,
		CreatedAt: time.Now(),
	}
	// Get monthly revenue
	revenueQuery := `
		SELECT COALESCE(SUM(amount), 0) as monthly_revenue
		FROM payments 
		WHERE status = 'verified' 
		AND verified_at >= $1 AND verified_at < $2
	`
	err := r.db.QueryRowContext(ctx, revenueQuery, startOfMonth, endOfMonth).Scan(&analytics.MonthlyRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly revenue: %w", err)
	}

	// Get monthly bookings
	bookingsQuery := `
		SELECT COUNT(*) as monthly_bookings
		FROM bookings 
		WHERE created_at >= $1 AND created_at < $2
	`
	err = r.db.QueryRowContext(ctx, bookingsQuery, startOfMonth, endOfMonth).Scan(&analytics.MonthlyBookings)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly bookings: %w", err)
	}

	// Get monthly payments
	paymentsQuery := `
		SELECT COUNT(*) as monthly_payments
		FROM payments 
		WHERE created_at >= $1 AND created_at < $2
	`
	err = r.db.QueryRowContext(ctx, paymentsQuery, startOfMonth, endOfMonth).Scan(&analytics.MonthlyPayments)
	if err != nil {
		return nil, fmt.Errorf("failed to get monthly payments: %w", err)
	}

	return analytics, nil
}

func (r *repository) GetRevenueByMethod(ctx context.Context, filter *entity.AnalyticsFilter) ([]entity.RevenueByMethod, error) {
	var results []entity.RevenueByMethod
	query := `
		SELECT 
			payment_method,
			COALESCE(SUM(amount), 0) as amount,
			COUNT(*) as count
		FROM payments 
		WHERE status = 'verified'
	`

	args := []interface{}{}
	argIndex := 1

	if filter != nil && filter.DateRange != nil {
		query += fmt.Sprintf(" AND verified_at >= $%d AND verified_at <= $%d", argIndex, argIndex+1)
		args = append(args, filter.DateRange.StartDate, filter.DateRange.EndDate)
		argIndex += 2
	}

	if filter != nil && filter.PaymentStatus != "" {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, filter.PaymentStatus)
		argIndex++
	}

	query += " GROUP BY payment_method ORDER BY amount DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by method: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var result entity.RevenueByMethod
		err := rows.Scan(&result.PaymentMethod, &result.Amount, &result.Count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan revenue by method: %w", err)
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return results, nil
}
