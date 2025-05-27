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
	// Set creation time
	now := time.Now()
	invoice.IssuedAt = now
	invoice.UpdatedAt = now

	if invoice.Status == "" {
		invoice.Status = entity.InvoiceStatusPending
	}

	// Insert the invoice
	query := `
		INSERT INTO invoices (
			booking_id, payment_method, invoice_no, issued_at, 
			due_date, amount, status, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING invoice_id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		invoice.BookingID,
		invoice.PaymentMethod,
		invoice.InvoiceNo,
		invoice.IssuedAt,
		invoice.DueDate,
		invoice.Amount,
		invoice.Status,
		invoice.UpdatedAt,
	).Scan(&invoice.ID)

	return err
}

// GetByID retrieves an invoice by ID with full details
func (r *InvoiceRepository) GetByID(ctx context.Context, id int) (*entity.Invoice, error) {
	// Query invoice details
	query := `
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, 
		       i.issued_at, i.due_date, i.amount, i.status, 
		       i.midtrans_payment_id, i.receipt_url, i.paid_at, i.updated_at
		FROM invoices i
		WHERE i.invoice_id = $1
	`
	invoice := &entity.Invoice{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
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
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}

	// Load related booking
	bookingQuery := `
		SELECT b.booking_id, b.tenant_id, b.room_id, b.start_date, b.end_date, 
		       b.status, b.created_at, b.updated_at
		FROM bookings b
		WHERE b.booking_id = $1
	`
	booking := &entity.Booking{}
	err = r.db.QueryRowContext(ctx, bookingQuery, invoice.BookingID).Scan(
		&booking.ID,
		&booking.TenantID,
		&booking.RoomID,
		&booking.StartDate,
		&booking.EndDate,
		&booking.Status,
		&booking.CreatedAt,
		&booking.UpdatedAt,
	)
	if err == nil {
		invoice.Booking = booking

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
		if err == nil {
			booking.Room = room
		}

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
		if err == nil {
			booking.Tenant = tenant
		}
	}

	return invoice, nil
}

// GetByBookingID retrieves an invoice by booking ID
func (r *InvoiceRepository) GetByBookingID(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	query := `
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, 
		       i.issued_at, i.due_date, i.amount, i.status, 
		       i.midtrans_payment_id, i.receipt_url, i.paid_at, i.updated_at
		FROM invoices i
		WHERE i.booking_id = $1
	`
	invoice := &entity.Invoice{}
	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(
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
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}
	return invoice, nil
}

// List retrieves invoices with pagination and optional filters
func (r *InvoiceRepository) List(ctx context.Context, status string, page, limit int) ([]*entity.Invoice, int, error) {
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
		WHERE 1=1
	`

	// Add filters if provided
	args := []interface{}{}
	argIndex := 1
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
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, 
		       i.issued_at, i.due_date, i.amount, i.status,
		       i.midtrans_payment_id, i.receipt_url, i.paid_at, i.updated_at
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
		err := rows.Scan(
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
		if err != nil {
			return nil, 0, err
		}
		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load related bookings and tenants for list view
	for _, invoice := range invoices {
		bookingQuery := `
			SELECT b.booking_id, b.tenant_id, b.room_id, b.start_date, b.end_date, 
				   b.status, b.created_at, b.updated_at
			FROM bookings b
			WHERE b.booking_id = $1
		`
		booking := &entity.Booking{}
		err = r.db.QueryRowContext(ctx, bookingQuery, invoice.BookingID).Scan(
			&booking.ID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.StartDate,
			&booking.EndDate,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err == nil {
			invoice.Booking = booking

			// Load tenant info
			tenantQuery := `
				SELECT t.id, t.email, t.name
				FROM tenants t
				WHERE t.id = $1
			`
			tenant := &entity.Tenant{}
			err = r.db.QueryRowContext(ctx, tenantQuery, booking.TenantID).Scan(
				&tenant.ID,
				&tenant.Email,
				&tenant.Name,
			)
			if err == nil {
				booking.Tenant = tenant
			}

			// Load room info
			roomQuery := `
				SELECT r.room_id, r.name
				FROM rooms r
				WHERE r.room_id = $1
			`
			room := &entity.Room{}
			err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
				&room.ID,
				&room.Name,
			)
			if err == nil {
				booking.Room = room
			}
		}
	}

	return invoices, total, nil
}

// GetTenantInvoices retrieves invoices for a specific tenant
func (r *InvoiceRepository) GetTenantInvoices(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Invoice, int, error) {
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
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, 
		       i.issued_at, i.due_date, i.amount, i.status,
		       i.midtrans_payment_id, i.receipt_url, i.paid_at, i.updated_at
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
		err := rows.Scan(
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
		if err != nil {
			return nil, 0, err
		}
		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load related bookings
	for _, invoice := range invoices {
		bookingQuery := `
			SELECT b.booking_id, b.tenant_id, b.room_id, b.start_date, b.end_date, 
				   b.status, b.created_at, b.updated_at
			FROM bookings b
			WHERE b.booking_id = $1
		`
		booking := &entity.Booking{}
		err = r.db.QueryRowContext(ctx, bookingQuery, invoice.BookingID).Scan(
			&booking.ID,
			&booking.TenantID,
			&booking.RoomID,
			&booking.StartDate,
			&booking.EndDate,
			&booking.Status,
			&booking.CreatedAt,
			&booking.UpdatedAt,
		)
		if err == nil {
			invoice.Booking = booking

			// Load room info
			roomQuery := `
				SELECT r.room_id, r.name
				FROM rooms r
				WHERE r.room_id = $1
			`
			room := &entity.Room{}
			err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
				&room.ID,
				&room.Name,
			)
			if err == nil {
				booking.Room = room
			}
		}
	}

	return invoices, total, nil
}

// UpdateStatus updates the status and payment details of an invoice
func (r *InvoiceRepository) UpdateStatus(ctx context.Context, id int, status string, midtransPaymentID *string, paidAt *time.Time) error {
	// Base update query
	query := `
		UPDATE invoices 
		SET status = $1, updated_at = $2
	`

	args := []interface{}{status, time.Now()}
	argIndex := 3

	// Add optional fields if provided
	if midtransPaymentID != nil {
		query += fmt.Sprintf(", midtrans_payment_id = $%d", argIndex)
		args = append(args, *midtransPaymentID)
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

// SaveReceipt stores a payment receipt in the database
func (r *InvoiceRepository) SaveReceipt(ctx context.Context, invoiceID int32, content []byte, receiptID string, fileType string) error {
	// Update the invoice with receipt information
	query := `
		UPDATE invoices 
		SET 
			receipt_content = $1,
			receipt_id = $2, 
			receipt_file_type = $3,
			updated_at = $4
		WHERE invoice_id = $5
	`

	now := time.Now()
	_, err := r.db.ExecContext(
		ctx,
		query,
		content,
		receiptID,
		fileType,
		now,
		invoiceID,
	)

	if err != nil {
		return fmt.Errorf("failed to save receipt: %w", err)
	}

	return nil
}
