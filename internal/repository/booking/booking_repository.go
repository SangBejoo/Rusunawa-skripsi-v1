package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// BookingRepository handles database operations for bookings
type BookingRepository struct {
	db *sql.DB
}

// NewBookingRepository creates a new booking repository
func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{
		db: db,
	}
}

// Create inserts a new booking into the database
func (r *BookingRepository) Create(ctx context.Context, booking *entity.Booking) error {
	now := time.Now()
	booking.CreatedAt = now
	booking.UpdatedAt = now
	booking.Status = entity.BookingStatusPending // Default status is pending

	// Insert the booking
	query := `
		INSERT INTO bookings (tenant_id, room_id, check_in, check_out, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING booking_id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		booking.TenantID,
		booking.RoomID,
		booking.StartDate,
		booking.EndDate,
		booking.Status,
		booking.CreatedAt,
		booking.UpdatedAt,
	).Scan(&booking.ID)

	return err
}

// GetByID retrieves a booking by ID with full details
func (r *BookingRepository) GetByID(ctx context.Context, id int) (*entity.Booking, error) {
	// Query booking details
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.booking_id = $1
	`

	booking := &entity.Booking{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.ID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.StartDate,
		&booking.EndDate,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("booking not found")
		}
		return nil, err
	}

	// Ensure the dates are in the proper format
	if !booking.StartDate.IsZero() && !booking.EndDate.IsZero() {
		fmt.Printf("Booking %d dates: %v to %v\n", id, booking.StartDate, booking.EndDate)
	}

	// Load related room
	roomQuery := `
		SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
		WHERE r.room_id = $1
	`
	room := &entity.Room{}
	err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
		&room.ID,
		&room.Name,
		&room.Classification,
		&room.RentalType,
		&room.Rate,
		&room.Capacity,
		&room.Description,
		&room.CreatedAt,
		&room.UpdatedAt,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	booking.Room = room

	// Load related tenant
	tenantQuery := `
		SELECT t.tenant_id, t.user_id, u.email, u.full_name as name, tt.name as tenant_type, 
			t.gender, t.phone, t.address, t.created_at, t.updated_at
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.tenant_id = $1
	`
	tenant := &entity.Tenant{}
	err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Email,
		&tenant.Name,
		&tenant.TenantType,
		&tenant.Gender,
		&tenant.Phone,
		&tenant.Address,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	booking.Tenant = tenant

	// Load approvals
	approvalsQuery := `
		SELECT ba.approval_id, ba.booking_id, ba.approver_id, ba.approved, ba.comments, ba.acted_at
		FROM booking_approvals ba
		WHERE ba.booking_id = $1
		ORDER BY ba.acted_at DESC
	`
	rows, err := r.db.QueryContext(ctx, approvalsQuery, booking.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var approvals []*entity.BookingApproval
	for rows.Next() {
		approval := &entity.BookingApproval{}
		err := rows.Scan(
			&approval.ID,
			&approval.BookingID,
			&approval.ApproverID,
			&approval.Approved,
			&approval.Comments,
			&approval.ActedAt,
		)
		if err != nil {
			return nil, err
		}
		approvals = append(approvals, approval)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	booking.Approvals = approvals // This line should work now that we've fixed the type

	// Load invoice if exists
	invoiceQuery := `
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, i.issued_at, 
		       i.due_date, i.amount, i.status, i.midtrans_payment_id, i.receipt_url, i.paid_at, i.updated_at
		FROM invoices i
		WHERE i.booking_id = $1
		LIMIT 1
	`
	invoice := &entity.Invoice{}
	err = r.db.QueryRowContext(ctx, invoiceQuery, booking.ID).Scan(
		&invoice.ID,
		&invoice.BookingID,
		&invoice.PaymentMethod,
		&invoice.InvoiceNo,
		&invoice.IssuedAt,
		&invoice.DueDate,
		&invoice.Amount,
		&invoice.Status,
		&invoice.MidtransPaymentID,
		&invoice.ReceiptURL,
		&invoice.PaidAt,
		&invoice.UpdatedAt,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		booking.Invoice = invoice
	}

	return booking, nil
}

// List retrieves bookings with pagination and optional filters
func (r *BookingRepository) List(ctx context.Context, status string, startDate, endDate time.Time, page, limit int) ([]*entity.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM bookings b
		WHERE 1=1
	`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND b.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	if !startDate.IsZero() {
		filterQuery += fmt.Sprintf(" AND b.check_in >= $%d", argIndex)
		args = append(args, startDate)
		argIndex++
	}

	if !endDate.IsZero() {
		filterQuery += fmt.Sprintf(" AND b.check_out <= $%d", argIndex)
		args = append(args, endDate)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get bookings with pagination
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
		       b.status, b.created_at, b.updated_at
	` + baseQuery + filterQuery + `
		ORDER BY b.created_at DESC 
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.ID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.StartDate,
			&booking.EndDate,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		// Validate dates - this is crucial
		if booking.StartDate.IsZero() {
			booking.StartDate = time.Now() // Provide a default value for debugging
			fmt.Printf("Warning: Booking %d has zero start_date\n", booking.ID)
		}

		if booking.EndDate.IsZero() {
			booking.EndDate = time.Now().AddDate(0, 0, 1) // Provide a default value for debugging
			fmt.Printf("Warning: Booking %d has zero end_date\n", booking.ID)
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load related data for each booking
	for _, booking := range bookings {
		// Load room details
		roomQuery := `
			SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.Classification,
			&room.RentalType,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, 0, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			booking.Room = room
		}

		// Load tenant details
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, u.email, u.full_name as name, tt.name as tenant_type, 
				t.gender, t.phone, t.address, t.created_at, t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE t.tenant_id = $1
		`
		tenant := &entity.Tenant{}
		err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
			&tenant.ID,
			&tenant.UserID,
			&tenant.Email,
			&tenant.Name,
			&tenant.TenantType,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, 0, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			booking.Tenant = tenant
		}
	}

	return bookings, total, nil
}

// GetTenantBookings retrieves bookings for a specific tenant
func (r *BookingRepository) GetTenantBookings(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM bookings b
		WHERE b.tenant_id = $1
	`

	// Add filters if provided
	args := []interface{}{tenantID}
	filterQuery := ""

	if status != "" {
		filterQuery += " AND b.status = $2"
		args = append(args, status)
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get bookings with pagination
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
		       b.status, b.created_at, b.updated_at
	` + baseQuery + filterQuery + `
		ORDER BY b.created_at DESC 
		LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.ID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.StartDate,
			&booking.EndDate,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load room details for each booking
	for _, booking := range bookings {
		roomQuery := `
			SELECT r.room_id, r.name, rc.name, rt.name, r.rate, r.capacity, r.description, r.created_at, r.updated_at
			FROM rooms r
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
			WHERE r.room_id = $1
		`
		room := &entity.Room{}
		err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
			&room.ID,
			&room.Name,
			&room.Classification,
			&room.RentalType,
			&room.Rate,
			&room.Capacity,
			&room.Description,
			&room.CreatedAt,
			&room.UpdatedAt,
		)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, 0, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			booking.Room = room
		}
	}

	return bookings, total, nil
}

// UpdateStatus updates the status of a booking
func (r *BookingRepository) UpdateStatus(ctx context.Context, bookingID int, status string) error {
	query := `
		UPDATE bookings 
		SET status = $1, updated_at = $2
		WHERE booking_id = $3
	`
	result, err := r.db.ExecContext(ctx, query, status, time.Now(), bookingID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("booking not found")
	}

	return nil
}

// Delete removes a booking by ID
func (r *BookingRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM bookings WHERE booking_id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("booking not found")
	}

	return nil
}

// GetRoomBookings retrieves bookings for a specific room
func (r *BookingRepository) GetRoomBookings(ctx context.Context, roomID int) ([]*entity.Booking, error) {
	query := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
		       b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.room_id = $1
		ORDER BY b.check_in DESC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*entity.Booking
	for rows.Next() {
		booking := &entity.Booking{}
		err := rows.Scan(
			&booking.ID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.StartDate,
			&booking.EndDate,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Load tenant details - fix the query to use tenant_id instead of id
		tenantQuery := `
			SELECT t.tenant_id, t.user_id, u.email, u.full_name as name, tt.name as tenant_type,
				t.gender, t.phone, t.address, t.created_at, t.updated_at
			FROM tenants t
			JOIN users u ON t.user_id = u.user_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE t.tenant_id = $1
		`
		tenant := &entity.Tenant{}
		err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
			&tenant.ID,
			&tenant.UserID,
			&tenant.Email,
			&tenant.Name,
			&tenant.TenantType,
			&tenant.Gender,
			&tenant.Phone,
			&tenant.Address,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		)
		if err == nil {
			booking.Tenant = tenant
		}

		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}
