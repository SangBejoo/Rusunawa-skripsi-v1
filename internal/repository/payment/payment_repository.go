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

	// Get method_id if only payment_method name is provided
	if payment.MethodID == 0 && payment.PaymentMethod != "" {
		var methodID int
		err := r.db.QueryRowContext(
			ctx,
			"SELECT method_id FROM payment_methods WHERE name = $1",
			payment.PaymentMethod,
		).Scan(&methodID)
		if err != nil {
			return fmt.Errorf("invalid payment method: %w", err)
		}
		payment.MethodID = methodID
	}

	// Insert the payment with method_id
	query := `
		INSERT INTO payments (
			invoice_id, amount, method_id, payment_method, payment_channel, 
			transaction_id, status, payment_url, virtual_account, qr_code_url, 
			expiry_time, provider, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING payment_id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		payment.InvoiceID,
		payment.Amount,
		payment.MethodID,
		payment.PaymentMethod,
		payment.PaymentChannel,
		payment.TransactionID,
		payment.Status,
		payment.PaymentURL,
		payment.VirtualAccount,
		payment.QRCodeURL,
		payment.ExpiryTime,
		payment.Provider,
		payment.Metadata,
		payment.CreatedAt,
		payment.UpdatedAt,
	).Scan(&payment.PaymentID)

	return err
}

// GetByID retrieves a payment by ID
func (r *PaymentRepository) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.invoice_id, p.amount, p.method_id, pm.name as payment_method, 
			p.payment_channel, p.transaction_id, p.status, p.payment_url, p.virtual_account, 
			p.qr_code_url, p.expiry_time, p.paid_at, p.payment_date, p.provider, 
			p.metadata, p.created_at, p.updated_at, p.receipt_id, p.receipt_file_type,
			COALESCE(p.notes, '') as notes
		FROM payments p
		JOIN payment_methods pm ON p.method_id = pm.method_id
		WHERE p.payment_id = $1
	`

	payment := &entity.Payment{}
	var expiryTimeNull sql.NullTime
	var paidAtNull sql.NullTime
	var paymentDateNull sql.NullTime
	var receiptIDNull sql.NullString
	var receiptFileTypeNull sql.NullString
	var providerNull sql.NullString
	var metadataNull sql.NullString
	var notesNull sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.PaymentID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.MethodID,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&payment.TransactionID,
		&payment.Status,
		&payment.PaymentURL,
		&payment.VirtualAccount,
		&payment.QRCodeURL,
		&expiryTimeNull,
		&paidAtNull,
		&paymentDateNull,
		&providerNull,
		&metadataNull,
		&payment.CreatedAt,
		&payment.UpdatedAt,
		&receiptIDNull,
		&receiptFileTypeNull,
		&notesNull,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	// Handle NULL values from database
	if expiryTimeNull.Valid {
		payment.ExpiryTime = expiryTimeNull.Time
	}
	if paidAtNull.Valid {
		payment.PaidAt = paidAtNull.Time
	}
	if paymentDateNull.Valid {
		payment.PaymentDate = paymentDateNull.Time
	}
	if receiptIDNull.Valid {
		payment.ReceiptID = receiptIDNull.String
	}
	if receiptFileTypeNull.Valid {
		payment.ReceiptFileType = receiptFileTypeNull.String
	}
	if providerNull.Valid {
		payment.Provider = providerNull.String
	}
	if metadataNull.Valid {
		payment.Metadata = metadataNull.String
	}
	if notesNull.Valid {
		payment.Notes = notesNull.String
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
			created_at, updated_at, receipt_id, receipt_file_type
		FROM payments
		WHERE transaction_id = $1
	`

	payment := &entity.Payment{}
	var expiryTimeNull sql.NullTime
	var paidAtNull sql.NullTime
	var receiptIDNull sql.NullString
	var receiptFileTypeNull sql.NullString

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.PaymentID,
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
		&receiptIDNull,
		&receiptFileTypeNull,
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

	if receiptIDNull.Valid {
		payment.ReceiptID = receiptIDNull.String
	}

	if receiptFileTypeNull.Valid {
		payment.ReceiptFileType = receiptFileTypeNull.String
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
		&payment.PaymentID,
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
func (r *PaymentRepository) GetByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]*entity.Payment, int, error) {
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
			p.payment_id, p.invoice_id, p.amount, p.method_id, p.payment_method, p.payment_channel, p.transaction_id,
			p.status, p.payment_url, p.virtual_account, p.qr_code_url, p.expiry_time, p.paid_at, 
			p.created_at, p.updated_at, p.receipt_id, p.receipt_file_type, p.provider,
			p.notes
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
		var receiptIDNull sql.NullString
		var receiptFileTypeNull sql.NullString
		var providerNull sql.NullString
		var notesNull sql.NullString

		err := rows.Scan(
			&payment.PaymentID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.MethodID,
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
			&receiptIDNull,
			&receiptFileTypeNull,
			&providerNull,
			&notesNull,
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
		if receiptIDNull.Valid {
			payment.ReceiptID = receiptIDNull.String
		}
		if receiptFileTypeNull.Valid {
			payment.ReceiptFileType = receiptFileTypeNull.String
		}
		if providerNull.Valid {
			payment.Provider = providerNull.String
		}
		if notesNull.Valid {
			payment.Notes = notesNull.String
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

// UpdateNotes updates the notes of a payment
func (r *PaymentRepository) UpdateNotes(ctx context.Context, id int, notes string) error {
	query := `
		UPDATE payments
		SET notes = $1, updated_at = $2
		WHERE payment_id = $3
	`
	_, err := r.db.ExecContext(ctx, query, notes, time.Now(), id)
	return err
}

// SaveReceipt saves the uploaded receipt for a payment
func (r *PaymentRepository) SaveReceipt(ctx context.Context, paymentID int, content []byte, receiptID, fileType string) error {
	// Start a transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
		err = tx.Commit()
	}()

	// Update payment with receipt information
	query := `
		UPDATE payments
		SET receipt_id = $1, receipt_file_type = $2, updated_at = $3
		WHERE payment_id = $4
	`

	now := time.Now()
	_, err = tx.ExecContext(ctx, query, receiptID, fileType, now, paymentID)
	if err != nil {
		return fmt.Errorf("failed to update payment with receipt info: %w", err)
	}

	// In a real implementation, you would store the file content in a storage service
	// For example, upload to AWS S3, Google Cloud Storage, etc.
	// This is a placeholder that assumes you have a separate storage service

	// For a simple file system storage:
	/*
		filePath := filepath.Join("uploads", "receipts", receiptID+"."+fileType)
		if err := ioutil.WriteFile(filePath, content, 0644); err != nil {
			return fmt.Errorf("failed to save file: %w", err)
		}
	*/

	return nil
}

// GetMethodIDByName gets the method_id from the payment_methods table by name
func (r *PaymentRepository) GetMethodIDByName(ctx context.Context, name string) (int, error) {
	var methodID int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT method_id FROM payment_methods WHERE name = $1",
		name,
	).Scan(&methodID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("payment method not found")
		}
		return 0, err
	}

	return methodID, nil
}

// FindByTransactionIDPattern finds a payment by transaction ID pattern
func (r *PaymentRepository) FindByTransactionIDPattern(ctx context.Context, transactionIDPattern string) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, invoice_id, amount, method_id, payment_method,
			payment_channel, transaction_id, status, payment_url, virtual_account,
			qr_code_url, expiry_time, paid_at, payment_date, provider,
			metadata, created_at, updated_at, receipt_id, receipt_file_type
		FROM payments
		WHERE transaction_id LIKE $1
		ORDER BY payment_id DESC
		LIMIT 1
	`

	pattern := "%" + transactionIDPattern + "%"
	payment := &entity.Payment{}

	row := r.db.QueryRowContext(ctx, query, pattern)
	err := row.Scan(
		&payment.PaymentID, &payment.InvoiceID, &payment.Amount, &payment.MethodID, &payment.PaymentMethod,
		&payment.PaymentChannel, &payment.TransactionID, &payment.Status, &payment.PaymentURL, &payment.VirtualAccount,
		&payment.QRCodeURL, &payment.ExpiryTime, &payment.PaidAt, &payment.PaymentDate, &payment.Provider,
		&payment.Metadata, &payment.CreatedAt, &payment.UpdatedAt, &payment.ReceiptID, &payment.ReceiptFileType,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment with transaction ID pattern %s not found", transactionIDPattern)
		}
		return nil, err
	}

	return payment, nil
}

// UpdateStatusWithNotes updates payment status with additional notes
func (r *PaymentRepository) UpdateStatusWithNotes(ctx context.Context, paymentID int, status string, paidAt *time.Time, notes string) error {
	query := `
		UPDATE payments
		SET status = $1, paid_at = $2, updated_at = NOW(), notes = $3
		WHERE payment_id = $4
	`

	_, err := r.db.ExecContext(ctx, query, status, paidAt, notes, paymentID)
	if err != nil {
		return err
	}

	return nil
}

// GetPaymentAnalytics retrieves analytics data for payments
func (r *PaymentRepository) GetPaymentAnalytics(ctx context.Context, startDate, endDate time.Time, groupBy string) ([]*entity.PaymentAnalytics, error) {
	var query string

	switch groupBy {
	case "daily":
		query = `
			SELECT 
				TO_CHAR(p.created_at, 'YYYY-MM-DD') as period,
				SUM(p.amount) as total_amount,
				SUM(CASE WHEN p.status = 'success' THEN p.amount ELSE 0 END) as paid_amount,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_amount,
				COUNT(p.payment_id) as transaction_count,
				'' as category
			FROM payments p
			WHERE p.created_at BETWEEN $1 AND $2
			GROUP BY period
			ORDER BY period
		`
	case "monthly":
		query = `
			SELECT 
				TO_CHAR(p.created_at, 'YYYY-MM') as period,
				SUM(p.amount) as total_amount,
				SUM(CASE WHEN p.status = 'success' THEN p.amount ELSE 0 END) as paid_amount,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_amount,
				COUNT(p.payment_id) as transaction_count,
				'' as category
			FROM payments p
			WHERE p.created_at BETWEEN $1 AND $2
			GROUP BY period
			ORDER BY period
		`
	case "classification":
		query = `
			SELECT 
				rc.name as period,
				SUM(p.amount) as total_amount,
				SUM(CASE WHEN p.status = 'success' THEN p.amount ELSE 0 END) as paid_amount,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_amount,
				COUNT(p.payment_id) as transaction_count,
				'room_classification' as category
			FROM payments p
			JOIN invoices i ON p.invoice_id = i.invoice_id
			JOIN bookings b ON i.booking_id = b.booking_id
			JOIN rooms r ON b.room_id = r.room_id
			JOIN room_classifications rc ON r.classification_id = rc.classification_id
			WHERE p.created_at BETWEEN $1 AND $2
			GROUP BY rc.name
			ORDER BY rc.name
		`
	case "tenant_type":
		query = `
			SELECT 
				tt.name as period,
				SUM(p.amount) as total_amount,
				SUM(CASE WHEN p.status = 'success' THEN p.amount ELSE 0 END) as paid_amount,
				SUM(CASE WHEN p.status = 'pending' THEN p.amount ELSE 0 END) as pending_amount,
				COUNT(p.payment_id) as transaction_count,
				'tenant_type' as category
			FROM payments p
			JOIN invoices i ON p.invoice_id = i.invoice_id
			JOIN bookings b ON i.booking_id = b.booking_id
			JOIN tenants t ON b.tenant_id = t.tenant_id
			JOIN tenant_types tt ON t.type_id = tt.type_id
			WHERE p.created_at BETWEEN $1 AND $2
			GROUP BY tt.name
			ORDER BY tt.name
		`
	default:
		return nil, fmt.Errorf("unsupported groupBy parameter: %s", groupBy)
	}

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analytics []*entity.PaymentAnalytics
	for rows.Next() {
		pa := &entity.PaymentAnalytics{}
		err := rows.Scan(&pa.Period, &pa.TotalAmount, &pa.PaidAmount, &pa.PendingAmount, &pa.TransactionCount, &pa.Category)
		if err != nil {
			return nil, err
		}
		analytics = append(analytics, pa)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return analytics, nil
}

// GetReceiptImage retrieves the receipt image for a payment
func (r *PaymentRepository) GetReceiptImage(ctx context.Context, paymentID int) ([]byte, string, error) {
	query := `
		SELECT receipt_image, receipt_file_type 
		FROM payments 
		WHERE payment_id = $1
	`

	var receiptImage []byte
	var fileType string

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(&receiptImage, &fileType)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get receipt image: %w", err)
	}

	return receiptImage, fileType, nil
}

// GetReceiptThumbnail retrieves the receipt thumbnail for a payment
func (r *PaymentRepository) GetReceiptThumbnail(ctx context.Context, paymentID int) ([]byte, string, error) {
	query := `
		SELECT thumbnail, receipt_file_type 
		FROM payments 
		WHERE payment_id = $1
	`

	var thumbnail []byte
	var fileType string

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(&thumbnail, &fileType)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get receipt thumbnail: %w", err)
	}

	return thumbnail, fileType, nil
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
		&invoice.InvoiceID,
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
