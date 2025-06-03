package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

type InvoiceRepository struct {
	db *sql.DB
}

func NewInvoiceRepository(db *sql.DB) *InvoiceRepository {
	return &InvoiceRepository{
		db: db,
	}
}

// Create inserts a new invoice record
func (r *InvoiceRepository) Create(ctx context.Context, invoice *entity.Invoice) error {
	query := `
		INSERT INTO invoices (
			booking_id, method_id, invoice_no, issued_at, 
			due_date, amount, status
		) VALUES (
			$1, (SELECT method_id FROM payment_methods WHERE name = $2), 
			$3, $4, $5, $6, $7
		) RETURNING invoice_id
	`

	now := time.Now()
	invoice.IssuedAt = now
	invoice.UpdatedAt = now

	err := r.db.QueryRowContext(
		ctx, query,
		invoice.BookingID, invoice.PaymentMethod, invoice.InvoiceNo,
		invoice.IssuedAt, invoice.DueDate, invoice.Amount, invoice.Status,
	).Scan(&invoice.ID)

	return err
}

// GetByID retrieves an invoice by ID
func (r *InvoiceRepository) GetByID(ctx context.Context, id int) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, pm.name, i.invoice_no, 
			i.issued_at, i.due_date, i.amount, i.status, 
			COALESCE(i.midtrans_payment_id, '') as midtrans_payment_id, 
			COALESCE(i.receipt_url, '') as receipt_url, 
			i.paid_at, i.updated_at
		FROM invoices i
		JOIN payment_methods pm ON i.method_id = pm.method_id
		WHERE i.invoice_id = $1
	`

	invoice := &entity.Invoice{}
	var midtransIDNull sql.NullString
	var receiptURLNull sql.NullString
	var paidAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&invoice.ID, &invoice.BookingID, &invoice.PaymentMethod,
		&invoice.InvoiceNo, &invoice.IssuedAt, &invoice.DueDate,
		&invoice.Amount, &invoice.Status, &midtransIDNull,
		&receiptURLNull, &paidAtNull, &invoice.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}

	if midtransIDNull.Valid {
		invoice.MidtransPaymentID = midtransIDNull.String
	}

	if receiptURLNull.Valid {
		invoice.ReceiptURL = receiptURLNull.String
	}

	if paidAtNull.Valid {
		invoice.PaidAt = paidAtNull.Time
	}

	return invoice, nil
}

// GetByBookingID retrieves an invoice by booking ID
func (r *InvoiceRepository) GetByBookingID(ctx context.Context, bookingID int) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, pm.name, i.invoice_no, 
			i.issued_at, i.due_date, i.amount, i.status, 
			COALESCE(i.midtrans_payment_id, '') as midtrans_payment_id, 
			COALESCE(i.receipt_url, '') as receipt_url, 
			i.paid_at, i.updated_at
		FROM invoices i
		JOIN payment_methods pm ON i.method_id = pm.method_id
		WHERE i.booking_id = $1
		ORDER BY i.issued_at DESC
		LIMIT 1
	`

	invoice := &entity.Invoice{}
	var midtransIDNull sql.NullString
	var receiptURLNull sql.NullString
	var paidAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, bookingID).Scan(
		&invoice.ID, &invoice.BookingID, &invoice.PaymentMethod,
		&invoice.InvoiceNo, &invoice.IssuedAt, &invoice.DueDate,
		&invoice.Amount, &invoice.Status, &midtransIDNull,
		&receiptURLNull, &paidAtNull, &invoice.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invoice not found for this booking")
		}
		return nil, err
	}

	if midtransIDNull.Valid {
		invoice.MidtransPaymentID = midtransIDNull.String
	}

	if receiptURLNull.Valid {
		invoice.ReceiptURL = receiptURLNull.String
	}

	if paidAtNull.Valid {
		invoice.PaidAt = paidAtNull.Time
	}

	return invoice, nil
}

// UpdateStatus updates the invoice status
func (r *InvoiceRepository) UpdateStatus(ctx context.Context, id int, status string, midtransPaymentID string, paidAt time.Time) error {
	query := `
		UPDATE invoices
		SET status = $1, updated_at = $2
	`
	args := []interface{}{status, time.Now()}
	argIndex := 3

	// Only include midtransPaymentID if it's not empty
	if midtransPaymentID != "" {
		query += fmt.Sprintf(", midtrans_payment_id = $%d", argIndex)
		args = append(args, midtransPaymentID)
		argIndex++
	} else {
		// Handle null case for midtrans_payment_id
		query += ", midtrans_payment_id = NULL"
	}

	// Only include paidAt if it's not zero
	if !paidAt.IsZero() {
		query += fmt.Sprintf(", paid_at = $%d", argIndex)
		args = append(args, paidAt)
		argIndex++
	} else {
		// Handle null case for paid_at
		query += ", paid_at = NULL"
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

// UploadPaymentReceipt updates an invoice with a receipt URL
func (r *InvoiceRepository) UploadPaymentReceipt(ctx context.Context, id int, receiptURL string) error {
	query := `
		UPDATE invoices
		SET receipt_url = $1, updated_at = $2
		WHERE invoice_id = $3
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, receiptURL, now, id)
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

// List retrieves invoices with pagination and optional status filter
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
		JOIN payment_methods pm ON i.method_id = pm.method_id
		WHERE 1=1
	`

	// Add status filter if provided
	args := []interface{}{}
	argIndex := 1
	filterQuery := ""

	if status != "" {
		filterQuery = ` AND i.status = $` + string(rune('0'+argIndex))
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
			i.invoice_id, i.booking_id, pm.name, i.invoice_no, 
			i.issued_at, i.due_date, i.amount, i.status, 
			COALESCE(i.midtrans_payment_id, '') as midtrans_payment_id, 
			COALESCE(i.receipt_url, '') as receipt_url, 
			i.paid_at, i.updated_at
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
		var midtransIDNull sql.NullString
		var receiptURLNull sql.NullString
		var paidAtNull sql.NullTime

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.PaymentMethod,
			&invoice.InvoiceNo, &invoice.IssuedAt, &invoice.DueDate,
			&invoice.Amount, &invoice.Status, &midtransIDNull,
			&receiptURLNull, &paidAtNull, &invoice.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if midtransIDNull.Valid {
			invoice.MidtransPaymentID = midtransIDNull.String
		}

		if receiptURLNull.Valid {
			invoice.ReceiptURL = receiptURLNull.String
		}

		if paidAtNull.Valid {
			invoice.PaidAt = paidAtNull.Time
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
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

	// Base query joins invoices to bookings to get to tenant
	baseQuery := `
		FROM invoices i
		JOIN payment_methods pm ON i.method_id = pm.method_id
		JOIN bookings b ON i.booking_id = b.booking_id
		WHERE b.tenant_id = $1
	`

	// Add status filter if provided
	args := []interface{}{tenantID}
	argIndex := 2
	filterQuery := ""

	if status != "" {
		filterQuery = ` AND i.status = $` + string(rune('0'+argIndex))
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
			i.invoice_id, i.booking_id, pm.name, i.invoice_no, 
			i.issued_at, i.due_date, i.amount, i.status, 
			COALESCE(i.midtrans_payment_id, '') as midtrans_payment_id, 
			COALESCE(i.receipt_url, '') as receipt_url, 
			i.paid_at, i.updated_at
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
		var midtransIDNull sql.NullString
		var receiptURLNull sql.NullString
		var paidAtNull sql.NullTime

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.PaymentMethod,
			&invoice.InvoiceNo, &invoice.IssuedAt, &invoice.DueDate,
			&invoice.Amount, &invoice.Status, &midtransIDNull,
			&receiptURLNull, &paidAtNull, &invoice.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if midtransIDNull.Valid {
			invoice.MidtransPaymentID = midtransIDNull.String
		}

		if receiptURLNull.Valid {
			invoice.ReceiptURL = receiptURLNull.String
		}

		if paidAtNull.Valid {
			invoice.PaidAt = paidAtNull.Time
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return invoices, total, nil
}
