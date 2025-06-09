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
	invoice.CreatedAt = now
	invoice.UpdatedAt = now

	query := `
		INSERT INTO invoices (
			booking_id, tenant_id, invoice_number, invoice_no, total_amount, amount, 
			status, issue_date, issued_at, due_date, paid_date, paid_at, notes, 
			created_at, updated_at, payment_method, midtrans_payment_id, receipt_url
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
		) RETURNING invoice_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		invoice.BookingID, invoice.TenantID, invoice.InvoiceNumber, invoice.InvoiceNo,
		invoice.TotalAmount, invoice.Amount, invoice.Status, invoice.IssueDate, invoice.IssuedAt,
		invoice.DueDate, invoice.PaidDate, invoice.PaidAt, invoice.Notes, invoice.CreatedAt,
		invoice.UpdatedAt, invoice.PaymentMethod, invoice.MidtransPaymentID, invoice.ReceiptURL,
	).Scan(&invoice.InvoiceID)

	if err != nil {
		return fmt.Errorf("failed to create invoice: %w", err)
	}

	return nil
}

// GetByID retrieves an invoice by its ID
func (r *InvoiceRepository) GetByID(ctx context.Context, invoiceID int) (*entity.Invoice, error) {
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, invoice_no, total_amount, 
			amount, status, issue_date, issued_at, due_date, paid_date, paid_at, notes, 
			created_at, updated_at, payment_method, midtrans_payment_id, receipt_url
		FROM invoices
		WHERE invoice_id = $1
	`

	var invoice entity.Invoice
	var paidDate, paidAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, invoiceID).Scan(
		&invoice.InvoiceID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber,
		&invoice.InvoiceNo, &invoice.TotalAmount, &invoice.Amount, &invoice.Status,
		&invoice.IssueDate, &invoice.IssuedAt, &invoice.DueDate, &paidDate, &paidAt,
		&invoice.Notes, &invoice.CreatedAt, &invoice.UpdatedAt, &invoice.PaymentMethod,
		&invoice.MidtransPaymentID, &invoice.ReceiptURL,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("invoice not found")
		}
		return nil, fmt.Errorf("error fetching invoice: %w", err)
	}

	// Handle nullable fields
	if paidDate.Valid {
		invoice.PaidDate = &paidDate.Time
	}
	if paidAt.Valid {
		invoice.PaidAt = &paidAt.Time
	}

	return &invoice, nil
}

// GetByBookingID retrieves invoices for a specific booking
func (r *InvoiceRepository) GetByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error) {
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, invoice_no, total_amount, 
			amount, status, issue_date, issued_at, due_date, paid_date, paid_at, notes, 
			created_at, updated_at, payment_method, midtrans_payment_id, receipt_url
		FROM invoices
		WHERE booking_id = $1
		ORDER BY issue_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, fmt.Errorf("error fetching invoices: %w", err)
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate, paidAt sql.NullTime

		err := rows.Scan(
			&invoice.InvoiceID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber,
			&invoice.InvoiceNo, &invoice.TotalAmount, &invoice.Amount, &invoice.Status,
			&invoice.IssueDate, &invoice.IssuedAt, &invoice.DueDate, &paidDate, &paidAt,
			&invoice.Notes, &invoice.CreatedAt, &invoice.UpdatedAt, &invoice.PaymentMethod,
			&invoice.MidtransPaymentID, &invoice.ReceiptURL,
		)

		if err != nil {
			return nil, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}
		if paidAt.Valid {
			invoice.PaidAt = &paidAt.Time
		}

		invoices = append(invoices, &invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating invoice rows: %w", err)
	}

	return invoices, nil
}

// GetByTenantID retrieves invoices for a specific tenant with pagination
func (r *InvoiceRepository) GetByTenantID(ctx context.Context, tenantID int, limit, offset int) ([]*entity.Invoice, int, error) {
	// First get total count
	countQuery := `SELECT COUNT(*) FROM invoices WHERE tenant_id = $1`
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting invoices: %w", err)
	}

	// Then get the actual data with pagination
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, invoice_no, total_amount, 
			amount, status, issue_date, issued_at, due_date, paid_date, paid_at, notes, 
			created_at, updated_at, payment_method, midtrans_payment_id, receipt_url
		FROM invoices
		WHERE tenant_id = $1
		ORDER BY issue_date DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching invoices: %w", err)
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate, paidAt sql.NullTime

		err := rows.Scan(
			&invoice.InvoiceID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber,
			&invoice.InvoiceNo, &invoice.TotalAmount, &invoice.Amount, &invoice.Status,
			&invoice.IssueDate, &invoice.IssuedAt, &invoice.DueDate, &paidDate, &paidAt,
			&invoice.Notes, &invoice.CreatedAt, &invoice.UpdatedAt, &invoice.PaymentMethod,
			&invoice.MidtransPaymentID, &invoice.ReceiptURL,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}
		if paidAt.Valid {
			invoice.PaidAt = &paidAt.Time
		}

		invoices = append(invoices, &invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating invoice rows: %w", err)
	}

	return invoices, total, nil
}

// UpdateStatus updates the status of an invoice
func (r *InvoiceRepository) UpdateStatus(ctx context.Context, invoiceID int, status entity.InvoiceStatus, notes string) error {
	query := `
		UPDATE invoices
		SET status = $1, notes = $2, updated_at = $3
		WHERE invoice_id = $4
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, status, notes, now, invoiceID)
	if err != nil {
		return fmt.Errorf("failed to update invoice status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invoice not found")
	}

	return nil
}

// MarkAsPaid marks an invoice as paid
func (r *InvoiceRepository) MarkAsPaid(ctx context.Context, invoiceID int, paymentMethod string, midtransPaymentID string) error {
	query := `
		UPDATE invoices
		SET status = $1, paid_date = $2, paid_at = $3, payment_method = $4, 
		    midtrans_payment_id = $5, updated_at = $6
		WHERE invoice_id = $7
	`

	now := time.Now()
	result, err := r.db.ExecContext(
		ctx, query,
		entity.InvoiceStatusPaid, now, now, paymentMethod, midtransPaymentID, now, invoiceID,
	)
	if err != nil {
		return fmt.Errorf("failed to mark invoice as paid: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invoice not found")
	}

	return nil
}

// UpdateReceiptURL updates the receipt URL for an invoice
func (r *InvoiceRepository) UpdateReceiptURL(ctx context.Context, invoiceID int, receiptURL string) error {
	query := `
		UPDATE invoices
		SET receipt_url = $1, updated_at = $2
		WHERE invoice_id = $3
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, receiptURL, now, invoiceID)
	if err != nil {
		return fmt.Errorf("failed to update invoice receipt URL: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("invoice not found")
	}

	return nil
}
