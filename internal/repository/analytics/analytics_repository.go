package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// AnalyticsRepository handles database operations for analytics
type AnalyticsRepository struct {
	db *sql.DB
}

// NewAnalyticsRepository creates a new analytics repository
func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepository {
	return &AnalyticsRepository{
		db: db,
	}
}

// GetRevenueData retrieves revenue data for analytics
func (r *AnalyticsRepository) GetRevenueData(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.RevenueData, error) {
	var query string
	var args []interface{}
	args = append(args, startDate, endDate)
	// Build query based on grouping type - FIXED: Use payments table with 'verified' status
	switch groupBy {
	case "daily":
		query = `
			SELECT 
				DATE(p.payment_date) as period,
				SUM(p.amount) as total_revenue,
				SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) as paid_revenue,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_revenue,
				COUNT(*) as transaction_count
			FROM payments p
			WHERE p.payment_date IS NOT NULL 
				AND p.payment_date BETWEEN $1 AND $2
			GROUP BY DATE(p.payment_date)
			ORDER BY period
		`
	case "weekly":
		query = `
			SELECT 
				DATE_TRUNC('week', p.payment_date) as period,
				SUM(p.amount) as total_revenue,
				SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) as paid_revenue,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_revenue,
				COUNT(*) as transaction_count
			FROM payments p
			WHERE p.payment_date IS NOT NULL 
				AND p.payment_date BETWEEN $1 AND $2
			GROUP BY DATE_TRUNC('week', p.payment_date)
			ORDER BY period
		`
	case "monthly":
		query = `
			SELECT 
				DATE_TRUNC('month', p.payment_date) as period,
				SUM(p.amount) as total_revenue,
				SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) as paid_revenue,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_revenue,
				COUNT(*) as transaction_count
			FROM payments p
			WHERE p.payment_date IS NOT NULL 
				AND p.payment_date BETWEEN $1 AND $2
			GROUP BY DATE_TRUNC('month', p.payment_date)
			ORDER BY period
		`
	case "classification":
		query = `
			SELECT 
				CASE 
					WHEN p.payment_method = 'midtrans' THEN 'Digital Payment'
					WHEN p.payment_method = 'manual' THEN 'Manual Transfer'
					ELSE 'Other'
				END as category,
				SUM(p.amount) as total_revenue,
				SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) as paid_revenue,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_revenue,
				COUNT(*) as transaction_count
			FROM payments p
			WHERE p.payment_date IS NOT NULL 
				AND p.payment_date BETWEEN $1 AND $2
			GROUP BY 
				CASE 
					WHEN p.payment_method = 'midtrans' THEN 'Digital Payment'
					WHEN p.payment_method = 'manual' THEN 'Manual Transfer'
					ELSE 'Other'
				END
			ORDER BY total_revenue DESC
		`
	case "tenant_type":
		query = `
			SELECT 
				tt.name as category,
				SUM(p.amount) as total_revenue,
				SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END) as paid_revenue,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_revenue,
				COUNT(*) as transaction_count
			FROM payments p
			JOIN tenants t ON p.tenant_id = t.tenant_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE p.payment_date IS NOT NULL 
				AND p.payment_date BETWEEN $1 AND $2
			GROUP BY tt.name
			ORDER BY total_revenue DESC
		`
	default:
		return nil, fmt.Errorf("unsupported grouping type: %s", groupBy)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.RevenueData
	for rows.Next() {
		data := &entity.RevenueData{}

		if groupBy == "classification" || groupBy == "tenant_type" {
			err = rows.Scan(
				&data.Category,
				&data.TotalRevenue,
				&data.PaidRevenue,
				&data.PendingRevenue,
				&data.TransactionCount,
			)
		} else {
			var periodTime time.Time
			err = rows.Scan(
				&periodTime,
				&data.TotalRevenue,
				&data.PaidRevenue,
				&data.PendingRevenue,
				&data.TransactionCount,
			)
			if err == nil {
				data.Period = periodTime.Format("2006-01-02")
			}
		}

		if err != nil {
			return nil, err
		}

		results = append(results, data)
	}

	return results, nil
}

// GetOccupancyData retrieves occupancy data for analytics
func (r *AnalyticsRepository) GetOccupancyData(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.OccupancyData, error) {
	var query string
	var args []interface{}
	args = append(args, startDate, endDate)

	switch groupBy {
	case "daily":
		query = `
			WITH all_rooms AS (
				SELECT r.room_id, rc.name as category, d.date
				FROM rooms r
				CROSS JOIN generate_series($1::date, $2::date, '1 day'::interval) d(date)
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
			),
			occupied_rooms AS (
				SELECT r.room_id, rc.name as category, b.check_in::date as date
				FROM bookings b
				JOIN rooms r ON b.room_id = r.room_id
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
				WHERE b.status = 'approved' AND b.check_in::date BETWEEN $1 AND $2
				GROUP BY r.room_id, rc.name, b.check_in::date
			)
			SELECT 
				ar.date::date as period,
				COUNT(DISTINCT ar.room_id) as total_rooms,
				COUNT(DISTINCT orr.room_id) as occupied_rooms,
				COALESCE(COUNT(DISTINCT orr.room_id) * 100.0 / NULLIF(COUNT(DISTINCT ar.room_id), 0), 0) as occupancy_rate
			FROM all_rooms ar
			LEFT JOIN occupied_rooms orr ON ar.room_id = orr.room_id AND ar.date = orr.date
			GROUP BY ar.date
			ORDER BY ar.date
		`
	case "weekly":
		query = `
			WITH weeks AS (
				SELECT generate_series(
					date_trunc('week', $1::date),
					date_trunc('week', $2::date),
					'1 week'::interval
				)::date as week_start
			),
			all_rooms AS (
				SELECT r.room_id, rc.name as category, w.week_start
				FROM rooms r
				CROSS JOIN weeks w
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
			),
			occupied_rooms AS (
				SELECT r.room_id, rc.name as category, date_trunc('week', b.check_in)::date as week_start
				FROM bookings b
				JOIN rooms r ON b.room_id = r.room_id
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
				WHERE b.status = 'approved' AND b.check_in BETWEEN $1 AND $2
				GROUP BY r.room_id, rc.name, date_trunc('week', b.check_in)::date
			)
			SELECT 
				ar.week_start as period,
				COUNT(DISTINCT ar.room_id) as total_rooms,
				COUNT(DISTINCT orr.room_id) as occupied_rooms,
				COALESCE(COUNT(DISTINCT orr.room_id) * 100.0 / NULLIF(COUNT(DISTINCT ar.room_id), 0), 0) as occupancy_rate
			FROM all_rooms ar
			LEFT JOIN occupied_rooms orr ON ar.room_id = orr.room_id AND ar.week_start = orr.week_start
			GROUP BY ar.week_start
			ORDER BY ar.week_start
		`
	case "monthly":
		query = `
			WITH months AS (
				SELECT generate_series(
					date_trunc('month', $1::date),
					date_trunc('month', $2::date),
					'1 month'::interval
				)::date as month_start
			),
			all_rooms AS (
				SELECT r.room_id, rc.name as category, m.month_start
				FROM rooms r
				CROSS JOIN months m
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
			),
			occupied_rooms AS (
				SELECT r.room_id, rc.name as category, date_trunc('month', b.check_in)::date as month_start
				FROM bookings b
				JOIN rooms r ON b.room_id = r.room_id
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
				WHERE b.status = 'approved' AND b.check_in BETWEEN $1 AND $2
				GROUP BY r.room_id, rc.name, date_trunc('month', b.check_in)::date
			)
			SELECT 
				ar.month_start as period,
				COUNT(DISTINCT ar.room_id) as total_rooms,
				COUNT(DISTINCT orr.room_id) as occupied_rooms,
				COALESCE(COUNT(DISTINCT orr.room_id) * 100.0 / NULLIF(COUNT(DISTINCT ar.room_id), 0), 0) as occupancy_rate
			FROM all_rooms ar
			LEFT JOIN occupied_rooms orr ON ar.room_id = orr.room_id AND ar.month_start = orr.month_start
			GROUP BY ar.month_start
			ORDER BY ar.month_start
		`
	case "classification":
		query = `
			WITH all_rooms AS (
				SELECT r.room_id, rc.name as category
				FROM rooms r
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
			),
			occupied_rooms AS (
				SELECT r.room_id, rc.name as category
				FROM bookings b
				JOIN rooms r ON b.room_id = r.room_id
				JOIN room_classifications rc ON r.classification_id = rc.classification_id
				WHERE b.status = 'approved' AND b.check_in BETWEEN $1 AND $2
				GROUP BY r.room_id, rc.name
			)
			SELECT 
				ar.category,
				COUNT(DISTINCT ar.room_id) as total_rooms,
				COUNT(DISTINCT orr.room_id) as occupied_rooms,
				COALESCE(COUNT(DISTINCT orr.room_id) * 100.0 / NULLIF(COUNT(DISTINCT ar.room_id), 0), 0) as occupancy_rate
			FROM all_rooms ar
			LEFT JOIN occupied_rooms orr ON ar.room_id = orr.room_id AND ar.category = orr.category
			GROUP BY ar.category
			ORDER BY occupancy_rate DESC
		`
	default:
		return nil, fmt.Errorf("unsupported grouping type: %s", groupBy)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.OccupancyData
	for rows.Next() {
		data := &entity.OccupancyData{}

		if groupBy == "classification" {
			err = rows.Scan(
				&data.Category,
				&data.TotalRooms,
				&data.OccupiedRooms,
				&data.OccupancyRate,
			)
		} else {
			var periodTime time.Time
			err = rows.Scan(
				&periodTime,
				&data.TotalRooms,
				&data.OccupiedRooms,
				&data.OccupancyRate,
			)
			if err == nil {
				data.Period = periodTime.Format("2006-01-02")
			}
		}

		if err != nil {
			return nil, err
		}

		results = append(results, data)
	}

	return results, nil
}

// GetBookingTrendsData retrieves booking trends for analytics
func (r *AnalyticsRepository) GetBookingTrendsData(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.BookingTrendData, error) {
	var query string
	var args []interface{}
	args = append(args, startDate, endDate)

	switch groupBy {
	case "daily":
		query = `
			WITH dates AS (
				SELECT generate_series($1::date, $2::date, '1 day'::interval)::date as day
			)			SELECT 
				d.day as period,
				COUNT(CASE WHEN b.created_at::date = d.day THEN 1 END) as new_bookings,
				COUNT(CASE WHEN b.status = 'completed' AND b.updated_at::date = d.day THEN 1 END) as completed_bookings,
				COUNT(CASE WHEN b.status = 'cancelled' AND b.updated_at::date = d.day THEN 1 END) as cancelled_bookings,
				COALESCE(AVG(CASE WHEN b.check_out IS NOT NULL AND b.check_in IS NOT NULL 
					THEN (b.check_out::date - b.check_in::date) 
					ELSE 0 END), 0) as average_stay_duration
			FROM dates d
			LEFT JOIN bookings b ON b.created_at::date <= d.day AND 
								 (b.check_out::date >= d.day OR b.check_out IS NULL)
			GROUP BY d.day
			ORDER BY d.day
		`
	case "weekly":
		query = `
			WITH weeks AS (
				SELECT generate_series(
					date_trunc('week', $1::date),
					date_trunc('week', $2::date),
					'1 week'::interval
				)::date as week_start
			)			SELECT 
				w.week_start as period,
				COUNT(CASE WHEN date_trunc('week', b.created_at)::date = w.week_start THEN 1 END) as new_bookings,
				COUNT(CASE WHEN b.status = 'completed' AND date_trunc('week', b.updated_at)::date = w.week_start THEN 1 END) as completed_bookings,
				COUNT(CASE WHEN b.status = 'cancelled' AND date_trunc('week', b.updated_at)::date = w.week_start THEN 1 END) as cancelled_bookings,
				COALESCE(AVG(CASE WHEN b.check_out IS NOT NULL AND b.check_in IS NOT NULL 
					THEN (b.check_out::date - b.check_in::date) 
					ELSE 0 END), 0) as average_stay_duration
			FROM weeks w
			LEFT JOIN bookings b ON date_trunc('week', b.created_at)::date <= w.week_start AND 
								 (date_trunc('week', b.check_out)::date >= w.week_start OR b.check_out IS NULL)
			GROUP BY w.week_start
			ORDER BY w.week_start
		`
	case "monthly":
		query = `
			WITH months AS (
				SELECT generate_series(
					date_trunc('month', $1::date),
					date_trunc('month', $2::date),
					'1 month'::interval
				)::date as month_start
			)			SELECT 
				m.month_start as period,
				COUNT(CASE WHEN date_trunc('month', b.created_at)::date = m.month_start THEN 1 END) as new_bookings,
				COUNT(CASE WHEN b.status = 'completed' AND date_trunc('month', b.updated_at)::date = m.month_start THEN 1 END) as completed_bookings,
				COUNT(CASE WHEN b.status = 'cancelled' AND date_trunc('month', b.updated_at)::date = m.month_start THEN 1 END) as cancelled_bookings,
				COALESCE(AVG(CASE WHEN b.check_out IS NOT NULL AND b.check_in IS NOT NULL 
					THEN (b.check_out::date - b.check_in::date) 
					ELSE 0 END), 0) as average_stay_duration
			FROM months m
			LEFT JOIN bookings b ON date_trunc('month', b.created_at)::date <= m.month_start AND 
								 (date_trunc('month', b.check_out)::date >= m.month_start OR b.check_out IS NULL)
			GROUP BY m.month_start
			ORDER BY m.month_start
		`
	case "tenant_type":
		query = `			SELECT 
				tt.name as category,
				COUNT(b.booking_id) as new_bookings,
				COUNT(CASE WHEN b.status = 'completed' THEN 1 END) as completed_bookings,
				COUNT(CASE WHEN b.status = 'cancelled' THEN 1 END) as cancelled_bookings,
				COALESCE(AVG(CASE WHEN b.check_out IS NOT NULL AND b.check_in IS NOT NULL 
					THEN (b.check_out::date - b.check_in::date) 
					ELSE 0 END), 0) as average_stay_duration
			FROM bookings b
			JOIN tenants t ON b.tenant_id = t.tenant_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE b.created_at BETWEEN $1 AND $2
			GROUP BY tt.name
		`
	default:
		return nil, fmt.Errorf("unsupported grouping type: %s", groupBy)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.BookingTrendData
	for rows.Next() {
		data := &entity.BookingTrendData{}

		if groupBy == "tenant_type" {
			err = rows.Scan(
				&data.Category,
				&data.NewBookings,
				&data.CompletedBookings,
				&data.CancelledBookings,
				&data.AverageStayDuration,
			)
		} else {
			var periodTime time.Time
			err = rows.Scan(
				&periodTime,
				&data.NewBookings,
				&data.CompletedBookings,
				&data.CancelledBookings,
				&data.AverageStayDuration,
			)
			if err == nil {
				data.Period = periodTime.Format("2006-01-02")
			}
		}

		if err != nil {
			return nil, err
		}

		results = append(results, data)
	}

	return results, nil
}

// GetPopularRoomsData retrieves data about the most popular rooms
func (r *AnalyticsRepository) GetPopularRoomsData(ctx context.Context, startDate, endDate time.Time, limit int) ([]*entity.RoomPopularityData, error) {
	query := `
		SELECT 
			r.room_id,
			r.name as room_name,
			rc.name as classification,
			COUNT(b.booking_id) as booking_count,
			COALESCE(SUM(i.amount), 0) as revenue,
			COUNT(b.booking_id) * 100.0 / (
				SELECT COUNT(*) FROM bookings 
				WHERE created_at BETWEEN $1 AND $2
			) as occupancy_rate
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		LEFT JOIN bookings b ON r.room_id = b.room_id AND b.created_at BETWEEN $1 AND $2
		LEFT JOIN invoices i ON b.booking_id = i.booking_id
		GROUP BY r.room_id, r.name, rc.name
		ORDER BY booking_count DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.RoomPopularityData
	for rows.Next() {
		data := &entity.RoomPopularityData{}
		err := rows.Scan(
			&data.RoomID,
			&data.RoomName,
			&data.Classification,
			&data.BookingCount,
			&data.Revenue,
			&data.OccupancyRate,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, data)
	}

	return results, nil
}

// GetTenantDemographicsData retrieves demographic data about tenants
func (r *AnalyticsRepository) GetTenantDemographicsData(ctx context.Context, startDate, endDate time.Time) ([]*entity.DemographicData, error) {
	// Get total tenant count
	var totalTenants int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM tenants
		WHERE created_at BETWEEN $1 AND $2
	`, startDate, endDate).Scan(&totalTenants)
	if err != nil {
		return nil, err
	}

	// Query for tenant types
	tenantTypeQuery := `
		SELECT 
			tt.name as category,
			'tenant_type' as group_name,
			COUNT(*) as count
		FROM tenants t
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.created_at BETWEEN $1 AND $2
		GROUP BY tt.name
	`
	// Query for gender distribution
	genderQuery := `
		SELECT 
			CASE 
				WHEN t.gender = 'L' THEN 'Laki-laki'
				WHEN t.gender = 'P' THEN 'Perempuan'
				ELSE 'Tidak Diketahui'
			END as category,
			'gender' as group_name,
			COUNT(*) as count
		FROM tenants t
		WHERE t.created_at BETWEEN $1 AND $2
		GROUP BY t.gender
	`

	// Combine queries
	query := tenantTypeQuery + " UNION ALL " + genderQuery

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.DemographicData
	for rows.Next() {
		var data entity.DemographicData
		var groupName string
		var count int

		err := rows.Scan(&data.Label, &groupName, &count)
		if err != nil {
			return nil, err
		}

		data.Category = groupName
		data.Count = count
		data.Percentage = float64(count) * 100.0 / float64(totalTenants)

		results = append(results, &data)
	}

	return results, nil
}

// GetDashboardSummary retrieves summary data for the dashboard
func (r *AnalyticsRepository) GetDashboardSummary(ctx context.Context, timeRange string) (*entity.DashboardSummary, error) {
	// Calculate date range based on timeRange
	now := time.Now()
	var startDate time.Time

	switch timeRange {
	case "today":
		startDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	case "this_week":
		startDate = now.AddDate(0, 0, -int(now.Weekday()))
	case "this_month":
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	case "this_year":
		startDate = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	default:
		startDate = now.AddDate(0, -1, 0) // Default to last month
	}

	// Previous period for comparison
	var prevStartDate time.Time
	var prevEndDate time.Time

	switch timeRange {
	case "today":
		prevStartDate = startDate.AddDate(0, 0, -1)
		prevEndDate = startDate
	case "this_week":
		prevStartDate = startDate.AddDate(0, 0, -7)
		prevEndDate = startDate
	case "this_month":
		prevMonth := startDate.AddDate(0, -1, 0)
		prevStartDate = time.Date(prevMonth.Year(), prevMonth.Month(), 1, 0, 0, 0, 0, prevMonth.Location())
		prevEndDate = startDate
	case "this_year":
		prevStartDate = time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, now.Location())
		prevEndDate = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	default:
		prevStartDate = now.AddDate(0, -2, 0)
		prevEndDate = startDate
	}

	summary := &entity.DashboardSummary{}

	// Get total revenue for current period
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM invoices
		WHERE status = 'paid' AND paid_at BETWEEN $1 AND $2
	`, startDate, now).Scan(&summary.TotalRevenue)
	if err != nil {
		return nil, err
	}

	// Get total revenue for previous period
	var prevRevenue float64
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM invoices
		WHERE status = 'paid' AND paid_at BETWEEN $1 AND $2
	`, prevStartDate, prevEndDate).Scan(&prevRevenue)
	if err != nil {
		return nil, err
	}

	// Calculate revenue change percentage
	if prevRevenue > 0 {
		summary.RevenueChange = (summary.TotalRevenue - prevRevenue) * 100.0 / prevRevenue
	}

	// Get total bookings
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM bookings
		WHERE created_at BETWEEN $1 AND $2
	`, startDate, now).Scan(&summary.TotalBookings)
	if err != nil {
		return nil, err
	}

	// Get previous period bookings
	var prevBookings int
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM bookings
		WHERE created_at BETWEEN $1 AND $2
	`, prevStartDate, prevEndDate).Scan(&prevBookings)
	if err != nil {
		return nil, err
	}

	// Calculate bookings change
	if prevBookings > 0 {
		summary.BookingsChange = (summary.TotalBookings - prevBookings) * 100 / prevBookings
	}

	// Get active tenants
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT tenant_id)
		FROM bookings
		WHERE status = 'approved' AND check_out > $1
	`, now).Scan(&summary.ActiveTenants)
	if err != nil {
		return nil, err
	}

	// Get occupancy rate
	err = r.db.QueryRowContext(ctx, `
		WITH occupied_rooms AS (
			SELECT COUNT(DISTINCT room_id) as count
			FROM bookings
			WHERE status = 'approved' AND check_in <= $1 AND check_out >= $1
		),
		total_rooms AS (
			SELECT COUNT(*) as count FROM rooms
		)
		SELECT COALESCE((o.count * 100.0 / NULLIF(t.count, 0)), 0)
		FROM occupied_rooms o, total_rooms t
	`, now).Scan(&summary.OccupancyRate)
	if err != nil {
		return nil, err
	}

	// Get previous period occupancy rate
	var prevOccupancyRate float64
	err = r.db.QueryRowContext(ctx, `
		WITH occupied_rooms AS (
			SELECT COUNT(DISTINCT room_id) as count
			FROM bookings
			WHERE status = 'approved' AND check_in <= $1 AND check_out >= $1
		),
		total_rooms AS (
			SELECT COUNT(*) as count FROM rooms
		)
		SELECT COALESCE((o.count * 100.0 / NULLIF(t.count, 0)), 0)
		FROM occupied_rooms o, total_rooms t
	`, prevEndDate).Scan(&prevOccupancyRate)
	if err != nil {
		return nil, err
	}

	// Calculate occupancy change
	if prevOccupancyRate > 0 {
		summary.OccupancyChange = summary.OccupancyRate - prevOccupancyRate
	}

	// Get pending approvals
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM bookings
		WHERE status = 'pending'
	`).Scan(&summary.PendingApprovals)
	if err != nil {
		return nil, err
	}

	return summary, nil
}
