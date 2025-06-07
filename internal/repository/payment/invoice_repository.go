package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// InvoiceRepository handles database operations for invoices
type InvoiceRepository struct {
	db *sql.DB
}

// NewInvoiceRepository creates a new invoice repository
func NewInvoiceRepository(db *sql.DB) *InvoiceRepository {
	return &InvoiceRepository{
		db: db,
	}
}

// Create inserts a new invoice into the database
func (r *InvoiceRepository) Create(ctx context.Context, invoice *entity.Invoice) error {
	now := time.Now()

	if invoice.IssuedAt.IsZero() {
		invoice.IssuedAt = now
	}

	// Set defaults to empty string to avoid NULL values causing protocol errors
	receiptURL := invoice.ReceiptURL
	midtransPaymentID := invoice.MidtransPaymentID
	paymentLinkURL := invoice.PaymentLinkURL

	// Get method_id if needed
	if invoice.MethodID == 0 && invoice.PaymentMethod != "" {
		var methodID int
		err := r.db.QueryRowContext(
			ctx,
			"SELECT method_id FROM payment_methods WHERE name = $1",
			invoice.PaymentMethod,
		).Scan(&methodID)
		if err != nil {
			return fmt.Errorf("invalid payment method: %w", err)
		}
		invoice.MethodID = methodID
	}

	query := `
		INSERT INTO invoices (
			booking_id, method_id, payment_method, invoice_no,
			issued_at, due_date, amount, status, receipt_url,
			midtrans_payment_id, updated_at, payment_link_url,
			paid_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING invoice_id
	`

	// Use minimum time if paid_at is zero
	paidAt := invoice.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		invoice.BookingID,
		invoice.MethodID,
		invoice.PaymentMethod,
		invoice.InvoiceNo,
		invoice.IssuedAt,
		invoice.DueDate,
		invoice.Amount,
		invoice.Status,
		receiptURL,
		midtransPaymentID,
		now,
		paymentLinkURL,
		paidAt,
	).Scan(&invoice.InvoiceID)

	if err != nil {
		return err
	}

	return nil
}

// GetByID retrieves an invoice by ID
func (r *InvoiceRepository) GetByID(ctx context.Context, id int) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.method_id, i.payment_method, i.invoice_no,
			i.issued_at, i.due_date, i.amount, i.status, i.receipt_url,
			i.midtrans_payment_id, i.paid_at, i.updated_at, i.payment_link_url,
			i.last_payment_id
		FROM invoices i
		WHERE i.invoice_id = $1
	`

	invoice := &entity.Invoice{}
	var paidAtNull sql.NullTime
	var paymentLinkURLNull sql.NullString
	var lastPaymentIDNull sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&invoice.InvoiceID,
		&invoice.BookingID,
		&invoice.MethodID,
		&invoice.PaymentMethod,
		&invoice.InvoiceNo,
		&invoice.IssuedAt,
		&invoice.DueDate,
		&invoice.Amount,
		&invoice.Status,
		&invoice.ReceiptURL,
		&invoice.MidtransPaymentID,
		&paidAtNull,
		&invoice.UpdatedAt,
		&paymentLinkURLNull,
		&lastPaymentIDNull,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}

	if paidAtNull.Valid {
		invoice.PaidAt = paidAtNull.Time
	}

	if paymentLinkURLNull.Valid {
		invoice.PaymentLinkURL = paymentLinkURLNull.String
	}

	if lastPaymentIDNull.Valid {
		invoice.LastPaymentID = int(lastPaymentIDNull.Int32)
	}

	// Load associated booking
	booking, err := r.getBookingByID(ctx, int(invoice.BookingID))
	if err == nil {
		invoice.Booking = booking
	}

	return invoice, nil
}

// GetByInvoiceNo retrieves an invoice by invoice number
func (r *InvoiceRepository) GetByInvoiceNo(ctx context.Context, invoiceNo string) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.method_id, i.payment_method, i.invoice_no,
			i.issued_at, i.due_date, i.amount, i.status, i.receipt_url,
			i.midtrans_payment_id, i.paid_at, i.updated_at, i.payment_link_url
		FROM invoices i
		WHERE i.invoice_no = $1
	`

	invoice := &entity.Invoice{}
	var paidAtNull sql.NullTime
	var paymentLinkURLNull sql.NullString

	err := r.db.QueryRowContext(ctx, query, invoiceNo).Scan(
		&invoice.InvoiceID,
		&invoice.BookingID,
		&invoice.MethodID,
		&invoice.PaymentMethod,
		&invoice.InvoiceNo,
		&invoice.IssuedAt,
		&invoice.DueDate,
		&invoice.Amount,
		&invoice.Status,
		&invoice.ReceiptURL,
		&invoice.MidtransPaymentID,
		&paidAtNull,
		&invoice.UpdatedAt,
		&paymentLinkURLNull,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}

	if paidAtNull.Valid {
		invoice.PaidAt = paidAtNull.Time
	}

	if paymentLinkURLNull.Valid {
		invoice.PaymentLinkURL = paymentLinkURLNull.String
	}

	// Load associated booking
	booking, err := r.getBookingByID(ctx, int(invoice.BookingID))
	if err == nil {
		invoice.Booking = booking
	}

	return invoice, nil
}

// GetByBookingID retrieves an invoice by booking ID
func (r *InvoiceRepository) GetByBookingID(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.method_id, i.payment_method, i.invoice_no,
			i.issued_at, i.due_date, i.amount, i.status, i.receipt_url,
			i.midtrans_payment_id, i.paid_at, i.updated_at, i.payment_link_url
		FROM invoices i
		WHERE i.booking_id = $1
		ORDER BY i.issued_at DESC
		LIMIT 1
	`

	invoice := &entity.Invoice{}
	var paidAtNull sql.NullTime
	var paymentLinkURLNull sql.NullString

	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(
		&invoice.InvoiceID,
		&invoice.BookingID,
		&invoice.MethodID,
		&invoice.PaymentMethod,
		&invoice.InvoiceNo,
		&invoice.IssuedAt,
		&invoice.DueDate,
		&invoice.Amount,
		&invoice.Status,
		&invoice.ReceiptURL,
		&invoice.MidtransPaymentID,
		&paidAtNull,
		&invoice.UpdatedAt,
		&paymentLinkURLNull,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}

	if paidAtNull.Valid {
		invoice.PaidAt = paidAtNull.Time
	}

	if paymentLinkURLNull.Valid {
		invoice.PaymentLinkURL = paymentLinkURLNull.String
	}

	// Load associated booking
	booking, err := r.getBookingByID(ctx, int(invoice.BookingID))
	if err == nil {
		invoice.Booking = booking
	}

	return invoice, nil
}

// UpdateStatus updates the status of an invoice
func (r *InvoiceRepository) UpdateStatus(ctx context.Context, id int, status, midtransPaymentID string, paidAt *time.Time) error {
	query := `
		UPDATE invoices 
		SET status = $1, updated_at = $2
	`
	args := []interface{}{status, time.Now()}
	argIndex := 3

	if midtransPaymentID != "" {
		query += fmt.Sprintf(", midtrans_payment_id = $%d", argIndex)
		args = append(args, midtransPaymentID)
		argIndex++
	}

	if paidAt != nil {
		query += fmt.Sprintf(", paid_at = $%d", argIndex)
		args = append(args, *paidAt)
		argIndex++
	}

	query += fmt.Sprintf(" WHERE invoice_id = $%d", argIndex)
	args = append(args, id)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("invoice not found")
	}

	return nil
}

// UpdatePaymentLink updates the payment_link_url for an invoice
func (r *InvoiceRepository) UpdatePaymentLink(ctx context.Context, id int, paymentLinkURL string) error {
	query := `
		UPDATE invoices
		SET payment_link_url = $1, updated_at = $2
		WHERE invoice_id = $3
	`
	result, err := r.db.ExecContext(ctx, query, paymentLinkURL, time.Now(), id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("invoice not found")
	}

	return nil
}

// UpdateReceiptURL updates the receipt URL for an invoice
func (r *InvoiceRepository) UpdateReceiptURL(ctx context.Context, id int, receiptURL string) error {
	query := `
		UPDATE invoices
		SET receipt_url = $1, updated_at = $2
		WHERE invoice_id = $3
	`
	result, err := r.db.ExecContext(ctx, query, receiptURL, time.Now(), id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("invoice not found")
	}

	return nil
}

// GetByTenantID retrieves invoices by tenant ID
func (r *InvoiceRepository) GetByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Invoice, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM invoices i
		JOIN bookings b ON i.booking_id = b.booking_id
		WHERE b.tenant_id = $1
	`

	// Add filters if provided
	args := []interface{}{tenantID}
	argIndex := 2
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND i.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get invoices with pagination
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.method_id, i.payment_method, i.invoice_no,
			i.issued_at, i.due_date, i.amount, i.status, i.receipt_url,
			i.midtrans_payment_id, i.paid_at, i.updated_at, i.payment_link_url
	` + baseQuery + filterQuery + `
		ORDER BY i.issued_at DESC 
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		invoice := &entity.Invoice{}
		var paidAtNull sql.NullTime
		var paymentLinkURLNull sql.NullString

		err := rows.Scan(
			&invoice.InvoiceID,
			&invoice.BookingID,
			&invoice.MethodID,
			&invoice.PaymentMethod,
			&invoice.InvoiceNo,
			&invoice.IssuedAt,
			&invoice.DueDate,
			&invoice.Amount,
			&invoice.Status,
			&invoice.ReceiptURL,
			&invoice.MidtransPaymentID,
			&paidAtNull,
			&invoice.UpdatedAt,
			&paymentLinkURLNull,
		)
		if err != nil {
			return nil, 0, err
		}

		if paidAtNull.Valid {
			invoice.PaidAt = paidAtNull.Time
		}

		if paymentLinkURLNull.Valid {
			invoice.PaymentLinkURL = paymentLinkURLNull.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load associated bookings
	for _, invoice := range invoices {
		booking, err := r.getBookingByID(ctx, int(invoice.BookingID))
		if err == nil {
			invoice.Booking = booking
		}
	}

	return invoices, total, nil
}

// GetAll retrieves all invoices with pagination and optional status filter
func (r *InvoiceRepository) GetAll(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `FROM invoices i`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery += " WHERE i.status = $" + fmt.Sprint(argIndex)
		args = append(args, status)
		argIndex++
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) " + baseQuery + filterQuery
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get invoices with pagination
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.method_id, i.payment_method, i.invoice_no,
			i.issued_at, i.due_date, i.amount, i.status, i.receipt_url,
			i.midtrans_payment_id, i.paid_at, i.updated_at, i.payment_link_url
	` + baseQuery + filterQuery + `
		ORDER BY i.issued_at DESC 
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		invoice := &entity.Invoice{}
		var paidAtNull sql.NullTime
		var paymentLinkURLNull sql.NullString

		err := rows.Scan(
			&invoice.InvoiceID,
			&invoice.BookingID,
			&invoice.MethodID,
			&invoice.PaymentMethod,
			&invoice.InvoiceNo,
			&invoice.IssuedAt,
			&invoice.DueDate,
			&invoice.Amount,
			&invoice.Status,
			&invoice.ReceiptURL,
			&invoice.MidtransPaymentID,
			&paidAtNull,
			&invoice.UpdatedAt,
			&paymentLinkURLNull,
		)
		if err != nil {
			return nil, 0, err
		}

		if paidAtNull.Valid {
			invoice.PaidAt = paidAtNull.Time
		}

		if paymentLinkURLNull.Valid {
			invoice.PaymentLinkURL = paymentLinkURLNull.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load associated bookings
	for _, invoice := range invoices {
		booking, err := r.getBookingByID(ctx, int(invoice.BookingID))
		if err == nil {
			invoice.Booking = booking
		}
	}

	return invoices, total, nil
}

// UpdateLastPaymentID updates the last payment ID for an invoice
func (r *InvoiceRepository) UpdateLastPaymentID(ctx context.Context, invoiceID, paymentID int) error {
	query := `
		UPDATE invoices
		SET last_payment_id = $1, updated_at = $2
		WHERE invoice_id = $3
	`
	result, err := r.db.ExecContext(ctx, query, paymentID, time.Now(), invoiceID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("invoice not found")
	}

	return nil
}

// Helper methods
func (r *InvoiceRepository) getBookingByID(ctx context.Context, id int) (*entity.Booking, error) {
	query := `
		SELECT 
			b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out, 
			b.total_amount, b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.booking_id = $1
	`
	booking := &entity.Booking{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&booking.BookingID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.CheckIn,
		&booking.CheckOut,
		&booking.TotalAmount,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	// Load tenant and room details if needed
	tenant, err := r.getTenantByID(ctx, booking.TenantID)
	if err == nil {
		booking.Tenant = tenant
	}

	room, err := r.getRoomByID(ctx, booking.RoomID)
	if err == nil {
		booking.Room = room
	}

	return booking, nil
}

func (r *InvoiceRepository) getTenantByID(ctx context.Context, id int) (*entity.Tenant, error) {
	query := `
		SELECT 
			t.tenant_id, t.user_id, u.email, u.full_name as name, 
			tt.name as tenant_type, t.gender
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.tenant_id = $1
	`

	tenant := &entity.Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.UserID,
		&tenant.Email,
		&tenant.Name,
		&tenant.TenantType,
		&tenant.Gender,
	)

	if err != nil {
		return nil, err
	}

	return tenant, nil
}

func (r *InvoiceRepository) getRoomByID(ctx context.Context, id int) (*entity.Room, error) {
	query := `
		SELECT 
			r.room_id, r.name, r.capacity, r.rate,
			rc.name as classification
		FROM rooms r
		JOIN room_classifications rc ON r.classification_id = rc.classification_id
		WHERE r.room_id = $1
	`

	room := &entity.Room{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.Capacity,
		&room.Rate,
		&room.Classification,
	)

	if err != nil {
		return nil, err
	}

	return room, nil
}
