package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentRepository handles database operations for payments
type PaymentRepository struct {
	db *sql.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

// Create inserts a new payment into the database
func (r *PaymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now

	// Insert the payment
	query := `
		INSERT INTO payments (
			invoice_id, amount, payment_method, payment_channel, transaction_id, 
			status, payment_url, virtual_account, qr_code_url, expiry_time,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING payment_id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		payment.InvoiceID,
		payment.Amount,
		payment.PaymentMethod,
		payment.PaymentChannel,
		payment.TransactionID,
		payment.Status,
		payment.PaymentURL,
		payment.VirtualAccount,
		payment.QRCodeURL,
		payment.ExpiryTime,
		payment.CreatedAt,
		payment.UpdatedAt,
	).Scan(&payment.ID)

	return err
}

// GetByID retrieves a payment by ID
func (r *PaymentRepository) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, invoice_id, amount, payment_method, payment_channel, transaction_id,
			status, payment_url, virtual_account, qr_code_url, expiry_time, paid_at, 
			created_at, updated_at
		FROM payments
		WHERE payment_id = $1
	`

	payment := &entity.Payment{}
	var expiryTimeNull sql.NullTime
	var paidAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&payment.TransactionID,
		&payment.Status,
		&payment.PaymentURL,
		&payment.VirtualAccount,
		&payment.QRCodeURL,
		&expiryTimeNull,
		&paidAtNull,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if expiryTimeNull.Valid {
		payment.ExpiryTime = expiryTimeNull.Time
	}

	if paidAtNull.Valid {
		payment.PaidAt = paidAtNull.Time
	}

	// Load invoice details
	invoice, err := r.getInvoiceByID(ctx, payment.InvoiceID)
	if err == nil {
		payment.Invoice = invoice
	}

	return payment, nil
}

// GetByTransactionID retrieves a payment by transaction ID
func (r *PaymentRepository) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, invoice_id, amount, payment_method, payment_channel, transaction_id,
			status, payment_url, virtual_account, qr_code_url, expiry_time, paid_at, 
			created_at, updated_at
		FROM payments
		WHERE transaction_id = $1
	`

	payment := &entity.Payment{}
	var expiryTimeNull sql.NullTime
	var paidAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.ID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&payment.TransactionID,
		&payment.Status,
		&payment.PaymentURL,
		&payment.VirtualAccount,
		&payment.QRCodeURL,
		&expiryTimeNull,
		&paidAtNull,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if expiryTimeNull.Valid {
		payment.ExpiryTime = expiryTimeNull.Time
	}

	if paidAtNull.Valid {
		payment.PaidAt = paidAtNull.Time
	}

	return payment, nil
}

// GetByInvoiceID retrieves a payment by invoice ID
func (r *PaymentRepository) GetByInvoiceID(ctx context.Context, invoiceID int) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, invoice_id, amount, payment_method, payment_channel, transaction_id,
			status, payment_url, virtual_account, qr_code_url, expiry_time, paid_at, 
			created_at, updated_at
		FROM payments
		WHERE invoice_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`

	payment := &entity.Payment{}
	var expiryTimeNull sql.NullTime
	var paidAtNull sql.NullTime

	err := r.db.QueryRowContext(ctx, query, invoiceID).Scan(
		&payment.ID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&payment.TransactionID,
		&payment.Status,
		&payment.PaymentURL,
		&payment.VirtualAccount,
		&payment.QRCodeURL,
		&expiryTimeNull,
		&paidAtNull,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if expiryTimeNull.Valid {
		payment.ExpiryTime = expiryTimeNull.Time
	}

	if paidAtNull.Valid {
		payment.PaidAt = paidAtNull.Time
	}

	return payment, nil
}

// UpdateStatus updates the status of a payment
func (r *PaymentRepository) UpdateStatus(ctx context.Context, id int, status string, paidAt *time.Time) error {
	query := `
		UPDATE payments 
		SET status = $1, updated_at = $2
	`
	args := []interface{}{status, time.Now()}
	argIndex := 3

	if paidAt != nil {
		query += fmt.Sprintf(", paid_at = $%d", argIndex)
		args = append(args, *paidAt)
		argIndex++
	}

	query += fmt.Sprintf(" WHERE payment_id = $%d", argIndex)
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
		return errors.New("payment not found")
	}

	return nil
}

// GetByTenantID retrieves payments by tenant ID
func (r *PaymentRepository) GetByTenantID(ctx context.Context, tenantID string, status string, page, limit int) ([]*entity.Payment, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Base query
	baseQuery := `
		FROM payments p
		JOIN invoices i ON p.invoice_id = i.invoice_id
		JOIN bookings b ON i.booking_id = b.booking_id
		WHERE b.tenant_id = $1
	`

	// Add filters if provided
	args := []interface{}{tenantID}
	argIndex := 2
	filterQuery := ""

	if status != "" {
		filterQuery += fmt.Sprintf(" AND p.status = $%d", argIndex)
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

	// Get payments with pagination
	query := `
		SELECT 
			p.payment_id, p.invoice_id, p.amount, p.payment_method, p.payment_channel, p.transaction_id,
			p.status, p.payment_url, p.virtual_account, p.qr_code_url, p.expiry_time, p.paid_at, 
			p.created_at, p.updated_at
	` + baseQuery + filterQuery + `
		ORDER BY p.created_at DESC 
		LIMIT $` + fmt.Sprint(argIndex) + ` OFFSET $` + fmt.Sprint(argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		payment := &entity.Payment{}
		var expiryTimeNull sql.NullTime
		var paidAtNull sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.Status,
			&payment.PaymentURL,
			&payment.VirtualAccount,
			&payment.QRCodeURL,
			&expiryTimeNull,
			&paidAtNull,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if expiryTimeNull.Valid {
			payment.ExpiryTime = expiryTimeNull.Time
		}

		if paidAtNull.Valid {
			payment.PaidAt = paidAtNull.Time
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	// Load related invoices
	for _, payment := range payments {
		invoice, err := r.getInvoiceByID(ctx, payment.InvoiceID)
		if err == nil {
			payment.Invoice = invoice
		}
	}

	return payments, total, nil
}

// SavePaymentReceipt stores a payment receipt in the database
func (r *PaymentRepository) SavePaymentReceipt(ctx context.Context, paymentID int, content []byte, receiptID string, fileType string) error {
	// Update the payment with receipt information
	query := `
		UPDATE payments 
		SET 
			receipt_content = $1,
			receipt_id = $2, 
			receipt_file_type = $3,
			updated_at = $4
		WHERE payment_id = $5
	`

	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		query,
		content,
		receiptID,
		fileType,
		now,
		paymentID,
	)

	if err != nil {
		return fmt.Errorf("failed to save payment receipt: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("payment not found")
	}

	return nil
}

// Helper methods
func (r *PaymentRepository) getInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	query := `
		SELECT i.invoice_id, i.booking_id, i.payment_method, i.invoice_no, 
		       i.issued_at, i.due_date, i.amount, i.status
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
	)

	if err != nil {
		return nil, err
	}

	return invoice, nil
}
