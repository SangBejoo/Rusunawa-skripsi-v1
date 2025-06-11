package payment

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentRepository interface already defined in init.go

// SQLPaymentRepository implements PaymentRepository using SQL database
type SQLPaymentRepository struct {
	db *sql.DB
}

// NewSQLPaymentRepository creates a new SQLPaymentRepository
func NewSQLPaymentRepository(db *sql.DB) *SQLPaymentRepository {
	return &SQLPaymentRepository{db: db}
}

// Create saves a new payment to the database
func (r *SQLPaymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	query := `
		INSERT INTO payments (
			booking_id, tenant_id, invoice_id, amount, status, 
			payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, notes, created_at, updated_at, 
			midtrans_token, midtrans_redirect_url
		) VALUES (
			$1, $2, $3, $4, $5, 
			$6, $7, $8, $9, $10, 
			$11, $12, $13, $14, $15
		) RETURNING payment_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		payment.BookingID, payment.TenantID, payment.InvoiceID, payment.Amount, payment.Status,
		payment.PaymentMethod, payment.PaymentChannel, payment.TransactionID, payment.PaymentURL,
		payment.PaymentDate, payment.Notes, payment.CreatedAt, payment.UpdatedAt,
		payment.MidtransToken, payment.RedirectURL,
	).Scan(&payment.ID)

	return err
}

// GetByID retrieves a payment by its ID
func (r *SQLPaymentRepository) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE p.payment_id = $1
	`

	var payment entity.Payment
	var paymentDate, verifiedAt sql.NullTime
	var verifiedBy sql.NullInt32
	var midtransToken, redirectURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
		&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
		&midtransToken, &redirectURL,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment with ID %d not found", id)
		}
		return nil, err
	}

	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}

	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}

	if verifiedBy.Valid {
		payment.VerifiedBy = int(verifiedBy.Int32)
	}

	if midtransToken.Valid {
		payment.MidtransToken = midtransToken.String
	}

	if redirectURL.Valid {
		payment.RedirectURL = redirectURL.String
	}

	// Get payment proof if exists
	proof, err := r.GetPaymentProofByPaymentID(ctx, payment.ID)
	if err == nil {
		payment.Proof = proof
	}

	return &payment, nil
}

// GetAll retrieves payments with filtering
func (r *SQLPaymentRepository) GetAll(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Payment, int, error) {
	// Build base query
	baseQuery := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE 1=1
	`
	countQuery := "SELECT COUNT(*) FROM payments p WHERE 1=1"

	// Add filters
	var params []interface{}
	paramIndex := 1

	if status, ok := filter["status"]; ok {
		baseQuery += fmt.Sprintf(" AND p.status = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND p.status = $%d", paramIndex)
		params = append(params, status)
		paramIndex++
	}

	if startDate, ok := filter["start_date"]; ok {
		baseQuery += fmt.Sprintf(" AND p.created_at >= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND p.created_at >= $%d", paramIndex)
		params = append(params, startDate)
		paramIndex++
	}

	if endDate, ok := filter["end_date"]; ok {
		baseQuery += fmt.Sprintf(" AND p.created_at <= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND p.created_at <= $%d", paramIndex)
		params = append(params, endDate)
		paramIndex++
	}

	// Add pagination
	baseQuery += " ORDER BY p.created_at DESC"
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
		params = append(params, limit, (page-1)*limit)
	}

	// Get total count
	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, params...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Execute main query
	rows, err := r.db.QueryContext(ctx, baseQuery, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt32
		var midtransToken, redirectURL sql.NullString

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
			&midtransToken, &redirectURL,
		)
		if err != nil {
			return nil, 0, err
		}

		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			payment.VerifiedBy = int(verifiedBy.Int32)
		}

		if midtransToken.Valid {
			payment.MidtransToken = midtransToken.String
		}

		if redirectURL.Valid {
			payment.RedirectURL = redirectURL.String
		}

		payments = append(payments, payment)
	}

	// Get payment proofs for all payments
	for i, payment := range payments {
		proof, err := r.GetPaymentProofByPaymentID(ctx, payment.ID)
		if err == nil {
			payments[i].Proof = proof
		}
	}

	return payments, totalCount, nil
}

// GetByTenantID retrieves payments for a specific tenant
func (r *SQLPaymentRepository) GetByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Payment, int, error) {
	filter := map[string]interface{}{
		"tenant_id": tenantID,
	}

	if status != "" {
		filter["status"] = status
	}

	// Build query
	baseQuery := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE p.tenant_id = $1
	`
	countQuery := "SELECT COUNT(*) FROM payments p WHERE p.tenant_id = $1"

	var params []interface{}
	params = append(params, tenantID)
	paramIndex := 2

	if status != "" {
		baseQuery += fmt.Sprintf(" AND p.status = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND p.status = $%d", paramIndex)
		params = append(params, status)
		paramIndex++
	}

	// Add pagination
	baseQuery += " ORDER BY p.created_at DESC"
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
		params = append(params, limit, (page-1)*limit)
	}

	// Get total count
	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, params...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Execute main query
	rows, err := r.db.QueryContext(ctx, baseQuery, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt32
		var midtransToken, redirectURL sql.NullString

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
			&midtransToken, &redirectURL,
		)
		if err != nil {
			return nil, 0, err
		}

		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			payment.VerifiedBy = int(verifiedBy.Int32)
		}

		if midtransToken.Valid {
			payment.MidtransToken = midtransToken.String
		}

		if redirectURL.Valid {
			payment.RedirectURL = redirectURL.String
		}

		payments = append(payments, payment)
	}

	// Get payment proofs for all payments
	for i, payment := range payments {
		proof, err := r.GetPaymentProofByPaymentID(ctx, payment.ID)
		if err == nil {
			payments[i].Proof = proof
		}
	}

	return payments, totalCount, nil
}

// GetByTransactionID retrieves a payment by its transaction ID
func (r *SQLPaymentRepository) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE p.transaction_id = $1
	`

	var payment entity.Payment
	var paymentDate, verifiedAt sql.NullTime
	var verifiedBy sql.NullInt32
	var midtransToken, redirectURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
		&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
		&midtransToken, &redirectURL,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment with transaction ID %s not found", transactionID)
		}
		return nil, err
	}

	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}

	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}

	if verifiedBy.Valid {
		payment.VerifiedBy = int(verifiedBy.Int32)
	}

	if midtransToken.Valid {
		payment.MidtransToken = midtransToken.String
	}

	if redirectURL.Valid {
		payment.RedirectURL = redirectURL.String
	}

	return &payment, nil
}

// GetTotalVerifiedPayments calculates the sum of verified payments for an invoice
func (r *SQLPaymentRepository) GetTotalVerifiedPayments(ctx context.Context, invoiceID int) (float64, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0)
		FROM payments
		WHERE invoice_id = $1 AND status = 'verified'
	`

	var total float64
	err := r.db.QueryRowContext(ctx, query, invoiceID).Scan(&total)
	return total, err
}

// Update updates an existing payment
func (r *SQLPaymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	query := `
		UPDATE payments
		SET 
			status = $1,
			payment_date = $2,
			verified_at = $3,
			verified_by = $4,
			notes = $5,
			updated_at = $6,
			payment_url = $7,
			payment_channel = $8,
			midtrans_token = $9,
			midtrans_redirect_url = $10
		WHERE payment_id = $11
	`

	_, err := r.db.ExecContext(
		ctx, query,
		payment.Status, payment.PaymentDate, payment.VerifiedAt, payment.VerifiedBy,
		payment.Notes, payment.UpdatedAt, payment.PaymentURL, payment.PaymentChannel,
		payment.MidtransToken, payment.RedirectURL, payment.ID,
	)

	return err
}

// Delete deletes a payment record
func (r *SQLPaymentRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM payments WHERE payment_id = $1"

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting payment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment with ID %d not found", id)
	}

	return nil
}

// SavePaymentProof saves a payment proof to the database
func (r *SQLPaymentRepository) SavePaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	query := `
		INSERT INTO payment_proofs (
			payment_id, file_url, file_name, file_type,
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at, content_encoding
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		) RETURNING proof_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		proof.PaymentID, proof.FileURL, proof.FileName, proof.FileType,
		proof.ThumbnailURL, proof.BankName, proof.AccountNumber, proof.AccountHolderName,
		proof.TransferDate, proof.Notes, proof.UploadedAt, proof.ContentEncoding,
	).Scan(&proof.ID)

	return err
}

// UpdatePaymentProof updates a payment proof record
func (r *SQLPaymentRepository) UpdatePaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	query := `
		UPDATE payment_proofs 
		SET 
			file_url = $1,
			file_name = $2,
			file_type = $3,
			thumbnail_url = $4,
			bank_name = $5,
			account_number = $6,
			account_holder_name = $7,
			transfer_date = $8,
			notes = $9,
			image_format = $10,
			image_size_bytes = $11,
			base64_thumbnail = $12
		WHERE proof_id = $13
	`

	var transferDate sql.NullTime
	if proof.TransferDate != nil {
		transferDate.Time = *proof.TransferDate
		transferDate.Valid = true
	}

	_, err := r.db.ExecContext(
		ctx, query,
		proof.FileURL, proof.FileName, proof.FileType, proof.ThumbnailURL,
		proof.BankName, proof.AccountNumber, proof.AccountHolderName, transferDate,
		proof.Notes, proof.ImageFormat, proof.ImageSizeBytes, proof.Base64Thumbnail,
		proof.ID,
	)

	return err
}

// GetPaymentProofByPaymentID retrieves a payment proof by payment ID
func (r *SQLPaymentRepository) GetPaymentProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	query := `
		SELECT 
			proof_id, payment_id, file_url, file_name, file_type,
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at, content_encoding
		FROM payment_proofs
		WHERE payment_id = $1
	`

	var proof entity.PaymentProof
	var transferDate sql.NullTime
	var contentEncoding sql.NullString

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&proof.ID, &proof.PaymentID, &proof.FileURL, &proof.FileName, &proof.FileType,
		&proof.ThumbnailURL, &proof.BankName, &proof.AccountNumber, &proof.AccountHolderName,
		&transferDate, &proof.Notes, &proof.UploadedAt, &contentEncoding,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment proof for payment ID %d not found", paymentID)
		}
		return nil, err
	}

	if transferDate.Valid {
		proof.TransferDate = &transferDate.Time
	}

	if contentEncoding.Valid {
		proof.ContentEncoding = contentEncoding.String
	}

	return &proof, nil
}

// SQLInvoiceRepository implements InvoiceRepository using SQL database
type SQLInvoiceRepository struct {
	db *sql.DB
}

// NewSQLInvoiceRepository creates a new SQLInvoiceRepository
func NewSQLInvoiceRepository(db *sql.DB) *SQLInvoiceRepository {
	return &SQLInvoiceRepository{db: db}
}

// Create saves a new invoice to the database
func (r *SQLInvoiceRepository) Create(ctx context.Context, invoice *entity.Invoice) error {
	query := `
		INSERT INTO invoices (
			booking_id, tenant_id, invoice_number, total_amount, status,
			issue_date, due_date, notes, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		) RETURNING invoice_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		invoice.BookingID, invoice.TenantID, invoice.InvoiceNumber, invoice.TotalAmount, invoice.Status,
		invoice.IssueDate, invoice.DueDate, invoice.Notes, invoice.CreatedAt, invoice.UpdatedAt,
	).Scan(&invoice.ID)

	return err
}

// GetInvoiceByID retrieves an invoice by its ID
func (r *SQLInvoiceRepository) GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.tenant_id, i.invoice_number, i.total_amount,
			i.status, i.issue_date, i.due_date, i.paid_date, i.notes,
			i.created_at, i.updated_at, i.payment_method, i.midtrans_payment_id, i.receipt_url
		FROM invoices i
		WHERE i.invoice_id = $1
	`

	var invoice entity.Invoice
	var paidDate sql.NullTime
	var paymentMethod, midtransPaymentID, receiptURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber, &invoice.TotalAmount,
		&invoice.Status, &invoice.IssueDate, &invoice.DueDate, &paidDate, &invoice.Notes,
		&invoice.CreatedAt, &invoice.UpdatedAt, &paymentMethod, &midtransPaymentID, &receiptURL,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("invoice with ID %d not found", id)
		}
		return nil, err
	}

	if paidDate.Valid {
		invoice.PaidDate = &paidDate.Time
	}

	if paymentMethod.Valid {
		invoice.PaymentMethod = paymentMethod.String
	}

	if midtransPaymentID.Valid {
		invoice.MidtransPaymentID = midtransPaymentID.String
	}

	if receiptURL.Valid {
		invoice.ReceiptURL = receiptURL.String
	}

	// Get invoice items
	items, err := r.GetInvoiceItems(ctx, invoice.ID)
	if err == nil {
		invoice.Items = items
	}

	return &invoice, nil
}

// GetAllInvoices retrieves invoices with filtering
func (r *SQLInvoiceRepository) GetAllInvoices(ctx context.Context, filter map[string]interface{}, page, limit int) ([]entity.Invoice, int, error) {
	baseQuery := `
		SELECT 
			i.invoice_id, i.booking_id, i.tenant_id, i.invoice_number, i.total_amount,
			i.status, i.issue_date, i.due_date, i.paid_date, i.notes,
			i.created_at, i.updated_at, i.payment_method, i.midtrans_payment_id, i.receipt_url
		FROM invoices i
		WHERE 1=1
	`
	countQuery := "SELECT COUNT(*) FROM invoices i WHERE 1=1"

	var params []interface{}
	paramIndex := 1

	if status, ok := filter["status"]; ok {
		baseQuery += fmt.Sprintf(" AND i.status = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND i.status = $%d", paramIndex)
		params = append(params, status)
		paramIndex++
	}

	if startDate, ok := filter["start_date"]; ok {
		baseQuery += fmt.Sprintf(" AND i.issue_date >= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND i.issue_date >= $%d", paramIndex)
		params = append(params, startDate)
		paramIndex++
	}

	if endDate, ok := filter["end_date"]; ok {
		baseQuery += fmt.Sprintf(" AND i.issue_date <= $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND i.issue_date <= $%d", paramIndex)
		params = append(params, endDate)
		paramIndex++
	}

	baseQuery += " ORDER BY i.issue_date DESC"
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
		params = append(params, limit, (page-1)*limit)
	}

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, params...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, baseQuery, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []entity.Invoice
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var paymentMethod, midtransPaymentID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber, &invoice.TotalAmount,
			&invoice.Status, &invoice.IssueDate, &invoice.DueDate, &paidDate, &invoice.Notes,
			&invoice.CreatedAt, &invoice.UpdatedAt, &paymentMethod, &midtransPaymentID, &receiptURL,
		)
		if err != nil {
			return nil, 0, err
		}

		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if paymentMethod.Valid {
			invoice.PaymentMethod = paymentMethod.String
		}

		if midtransPaymentID.Valid {
			invoice.MidtransPaymentID = midtransPaymentID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	// Get invoice items for all invoices
	for i, invoice := range invoices {
		items, err := r.GetInvoiceItems(ctx, invoice.ID)
		if err == nil {
			invoices[i].Items = items
		}
	}

	return invoices, totalCount, nil
}

// GetInvoicesByTenantID retrieves invoices for a specific tenant
func (r *SQLInvoiceRepository) GetInvoicesByTenantID(ctx context.Context, tenantID int, status string, page, limit int) ([]entity.Invoice, int, error) {
	baseQuery := `
		SELECT 
			i.invoice_id, i.booking_id, i.tenant_id, i.invoice_number, i.total_amount,
			i.status, i.issue_date, i.due_date, i.paid_date, i.notes,
			i.created_at, i.updated_at, i.payment_method, i.midtrans_payment_id, i.receipt_url
		FROM invoices i
		WHERE i.tenant_id = $1
	`
	countQuery := "SELECT COUNT(*) FROM invoices i WHERE i.tenant_id = $1"

	var params []interface{}
	params = append(params, tenantID)
	paramIndex := 2

	if status != "" {
		baseQuery += fmt.Sprintf(" AND i.status = $%d", paramIndex)
		countQuery += fmt.Sprintf(" AND i.status = $%d", paramIndex)
		params = append(params, status)
		paramIndex++
	}

	baseQuery += " ORDER BY i.issue_date DESC"
	if limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", paramIndex, paramIndex+1)
		params = append(params, limit, (page-1)*limit)
	}

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, params...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, baseQuery, params...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var invoices []entity.Invoice
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var paymentMethod, midtransPaymentID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber, &invoice.TotalAmount,
			&invoice.Status, &invoice.IssueDate, &invoice.DueDate, &paidDate, &invoice.Notes,
			&invoice.CreatedAt, &invoice.UpdatedAt, &paymentMethod, &midtransPaymentID, &receiptURL,
		)
		if err != nil {
			return nil, 0, err
		}

		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if paymentMethod.Valid {
			invoice.PaymentMethod = paymentMethod.String
		}

		if midtransPaymentID.Valid {
			invoice.MidtransPaymentID = midtransPaymentID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	// Get invoice items for all invoices
	for i, invoice := range invoices {
		items, err := r.GetInvoiceItems(ctx, invoice.ID)
		if err == nil {
			invoices[i].Items = items
		}
	}

	return invoices, totalCount, nil
}

// Update updates an existing invoice
func (r *SQLInvoiceRepository) Update(ctx context.Context, invoice *entity.Invoice) error {
	query := `
		UPDATE invoices
		SET 
			status = $1,
			payment_method = $2,
			paid_date = $3,
			updated_at = $4,
			midtrans_payment_id = $5,
			receipt_url = $6,
			notes = $7
		WHERE invoice_id = $8
	`

	_, err := r.db.ExecContext(
		ctx, query,
		invoice.Status, invoice.PaymentMethod, invoice.PaidDate,
		invoice.UpdatedAt, invoice.MidtransPaymentID, invoice.ReceiptURL,
		invoice.Notes, invoice.ID,
	)

	return err
}

// AddInvoiceItem adds an item to an invoice
func (r *SQLInvoiceRepository) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	query := `
		INSERT INTO invoice_items (
			invoice_id, description, quantity, unit_price, total, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6
		) RETURNING item_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		item.InvoiceID, item.Description, item.Quantity, item.UnitPrice,
		item.Total, time.Now(),
	).Scan(&item.ID)

	return err
}

// GetInvoiceItems retrieves all items for an invoice
func (r *SQLInvoiceRepository) GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error) {
	query := `
		SELECT 
			item_id, invoice_id, description, quantity, unit_price, total, created_at
		FROM invoice_items
		WHERE invoice_id = $1
		ORDER BY item_id
	`

	rows, err := r.db.QueryContext(ctx, query, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.InvoiceItem
	for rows.Next() {
		var item entity.InvoiceItem
		err := rows.Scan(
			&item.ID, &item.InvoiceID, &item.Description, &item.Quantity,
			&item.UnitPrice, &item.Total, &item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

// SQLMidtransRepository implements MidtransRepository using SQL database
type SQLMidtransRepository struct {
	db *sql.DB
}

// NewSQLMidtransRepository creates a new SQLMidtransRepository
func NewSQLMidtransRepository(db *sql.DB) *SQLMidtransRepository {
	return &SQLMidtransRepository{db: db}
}

// SaveMidtransToken saves a Midtrans token to the database
func (r *SQLMidtransRepository) SaveMidtransToken(ctx context.Context, token *entity.MidtransToken) error {
	query := `
		INSERT INTO midtrans_snap_tokens (
			booking_id, invoice_id, token, redirect_url, expiry_time, is_used, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		) RETURNING token_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		token.BookingID, token.InvoiceID, token.Token, token.RedirectURL,
		token.ExpiryTime, token.IsUsed, token.CreatedAt,
	).Scan(&token.ID)

	return err
}

// LogMidtransTransaction logs a Midtrans transaction
func (r *SQLMidtransRepository) LogMidtransTransaction(ctx context.Context, orderID, transactionID, statusCode, status, paymentType string, amount float64, rawData string) error {
	query := `
		INSERT INTO midtrans_transactions (
			order_id, transaction_id, status_code, transaction_status, 
			payment_type, gross_amount, raw_response, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) ON CONFLICT (order_id) DO UPDATE SET
			transaction_id = EXCLUDED.transaction_id,
			status_code = EXCLUDED.status_code,
			transaction_status = EXCLUDED.transaction_status,
			payment_type = EXCLUDED.payment_type,
			gross_amount = EXCLUDED.gross_amount,
			raw_response = EXCLUDED.raw_response,
			updated_at = EXCLUDED.updated_at
	`

	now := time.Now()
	_, err := r.db.ExecContext(
		ctx, query,
		orderID, transactionID, statusCode, status,
		paymentType, amount, rawData, now, now,
	)

	return err
}

// GetByBookingID retrieves payments for a specific booking
func (r *SQLPaymentRepository) GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) {
	query := `
        SELECT 
            payment_id, booking_id, tenant_id, invoice_id, amount,
            status, payment_method, payment_channel, transaction_id, payment_url,
            payment_date, verified_at, verified_by, notes, created_at, updated_at
        FROM payments 
        WHERE booking_id = $1
        ORDER BY created_at DESC
    `

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []entity.Payment
	for rows.Next() {
		var p entity.Payment
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt32

		err := rows.Scan(
			&p.ID, &p.BookingID, &p.TenantID, &p.InvoiceID, &p.Amount,
			&p.Status, &p.PaymentMethod, &p.PaymentChannel, &p.TransactionID, &p.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &p.Notes, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if paymentDate.Valid {
			p.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			p.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			p.VerifiedBy = int(verifiedBy.Int32)
		}

		payments = append(payments, p)
	}

	return payments, nil
}

// GetInvoicesByBookingID retrieves all invoices for a specific booking
func (r *SQLInvoiceRepository) GetInvoicesByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.tenant_id, i.invoice_number, i.total_amount,
			i.status, i.issue_date, i.due_date, i.paid_date, i.notes,
			i.created_at, i.updated_at, i.payment_method, i.midtrans_payment_id, i.receipt_url
		FROM invoices i
		WHERE i.booking_id = $1
		ORDER BY i.issue_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var paymentMethod, midtransPaymentID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber, &invoice.TotalAmount,
			&invoice.Status, &invoice.IssueDate, &invoice.DueDate, &paidDate, &invoice.Notes,
			&invoice.CreatedAt, &invoice.UpdatedAt, &paymentMethod, &midtransPaymentID, &receiptURL,
		)
		if err != nil {
			return nil, err
		}

		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if paymentMethod.Valid {
			invoice.PaymentMethod = paymentMethod.String
		}

		if midtransPaymentID.Valid {
			invoice.MidtransPaymentID = midtransPaymentID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = receiptURL.String
		}

		invoices = append(invoices, &invoice)
	}

	// Get invoice items for all invoices
	for _, invoice := range invoices {
		items, err := r.GetInvoiceItems(ctx, invoice.ID)
		if err == nil {
			invoice.Items = items
		}
	}

	return invoices, nil
}
