package payment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentRepositoryImpl handles database operations for payments
type PaymentRepositoryImpl struct {
	db *sql.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *sql.DB) *PaymentRepositoryImpl {
	return &PaymentRepositoryImpl{
		db: db,
	}
}

// Create inserts a new payment into the database
func (r *PaymentRepositoryImpl) Create(ctx context.Context, payment *entity.Payment) error {
	query := `
		INSERT INTO payments (
			booking_id, tenant_id, invoice_id, amount, status, 
			payment_method, payment_channel, transaction_id, payment_url,
			payment_date, notes, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING payment_id
	`

	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now

	return r.db.QueryRowContext(
		ctx,
		query,
		payment.BookingID,
		payment.TenantID,
		payment.InvoiceID,
		payment.Amount,
		payment.Status,
		payment.PaymentMethod,
		payment.PaymentChannel,
		payment.TransactionID,
		payment.PaymentURL,
		payment.PaymentDate,
		payment.Notes,
		payment.CreatedAt,
		payment.UpdatedAt,
	).Scan(&payment.ID)
}

// GetByID retrieves a payment by ID
func (r *PaymentRepositoryImpl) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE payment_id = $1
	`
	payment := &entity.Payment{}
	var verifiedBy sql.NullInt32
	var verifiedAt, paymentDate sql.NullTime
	var transactionID sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.TenantID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.Status,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&transactionID,
		&payment.PaymentURL,
		&paymentDate,
		&verifiedAt,
		&verifiedBy,
		&payment.Notes,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment with ID %d not found", id)
		}
		return nil, fmt.Errorf("error retrieving payment: %w", err)
	}

	// Handle nullable fields
	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}

	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}

	if verifiedBy.Valid {
		verifiedByInt := int(verifiedBy.Int32)
		payment.VerifiedBy = verifiedByInt
	}

	// Get payment proof if exists
	proof, _ := r.GetProofByPaymentID(ctx, payment.ID)
	if proof != nil {
		payment.Proof = proof
	}

	return payment, nil
}

// GetAll retrieves all payments with pagination
func (r *PaymentRepositoryImpl) GetAll(ctx context.Context, page, limit int) ([]entity.Payment, int, error) {
	// Default pagination values
	if page < 1 {
		page = 1
	}

	// Allow unlimited fetch when limit = 0 (for dashboard stats)
	// If limit is negative, use default of 10
	// If limit is positive, use it for pagination
	applyLimit := limit > 0
	if limit < 0 {
		limit = 10 // Default limit for negative values
	}

	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRow("SELECT COUNT(*) FROM payments").Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting payments: %w", countErr)
	}

	// Get payments with conditional pagination
	var query string
	var rows *sql.Rows
	var err error

	if applyLimit {
		// Apply pagination
		query = `
			SELECT 
				payment_id, booking_id, tenant_id, invoice_id, amount, 
				status, payment_method, payment_channel, transaction_id, payment_url, 
				payment_date, verified_at, verified_by, notes, created_at, updated_at
			FROM payments 
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`
		rows, err = r.db.QueryContext(ctx, query, limit, offset)
	} else {
		// No pagination - return all payments
		query = `
			SELECT 
				payment_id, booking_id, tenant_id, invoice_id, amount, 
				status, payment_method, payment_channel, transaction_id, payment_url, 
				payment_date, verified_at, verified_by, notes, created_at, updated_at
			FROM payments 
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("error querying payments: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, totalCount, nil
}

// GetByStatus retrieves payments by status with pagination
func (r *PaymentRepositoryImpl) GetByStatus(ctx context.Context, status entity.PaymentStatus, page, limit int) ([]entity.Payment, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRow("SELECT COUNT(*) FROM payments WHERE status = $1", status).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting payments by status: %w", countErr)
	}

	// Get payments
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying payments by status: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, totalCount, nil
}

// GetByTenantID retrieves payments for a specific tenant with pagination
func (r *PaymentRepositoryImpl) GetByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Payment, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRow("SELECT COUNT(*) FROM payments WHERE tenant_id = $1", tenantID).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting tenant payments: %w", countErr)
	}

	// Get payments
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying tenant payments: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, totalCount, nil
}

// GetByBookingID retrieves payments for a specific booking
func (r *PaymentRepositoryImpl) GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) {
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
		return nil, fmt.Errorf("error querying booking payments: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, nil
}

// GetByInvoiceID retrieves payments for a specific invoice
func (r *PaymentRepositoryImpl) GetByInvoiceID(ctx context.Context, invoiceID int) ([]entity.Payment, error) {
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE invoice_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("error querying invoice payments: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, nil
}

// Update updates a payment record
func (r *PaymentRepositoryImpl) Update(ctx context.Context, payment *entity.Payment) error {
	query := `
		UPDATE payments 
		SET 
			status = $1, 
			payment_method = $2, 
			payment_channel = $3,
			transaction_id = $4,
			payment_url = $5,
			payment_date = $6,
			verified_at = $7,
			verified_by = $8,
			notes = $9,
			updated_at = $10
		WHERE payment_id = $11
		RETURNING payment_id
	`

	payment.UpdatedAt = time.Now()
	var verifiedBy sql.NullInt32
	var verifiedAt, paymentDate sql.NullTime

	// Convert pointers to SQL nullables
	if payment.VerifiedBy != 0 {
		verifiedBy.Int32 = int32(payment.VerifiedBy)
		verifiedBy.Valid = true
	}

	if payment.VerifiedAt != nil {
		verifiedAt.Time = *payment.VerifiedAt
		verifiedAt.Valid = true
	}

	if payment.PaymentDate != nil {
		paymentDate.Time = *payment.PaymentDate
		paymentDate.Valid = true
	}

	var id int
	err := r.db.QueryRowContext(
		ctx,
		query,
		payment.Status,
		payment.PaymentMethod,
		payment.PaymentChannel,
		payment.TransactionID,
		payment.PaymentURL,
		paymentDate,
		verifiedAt,
		verifiedBy,
		payment.Notes,
		payment.UpdatedAt,
		payment.ID,
	).Scan(&id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("payment with ID %d not found", payment.ID)
		}
		return fmt.Errorf("error updating payment: %w", err)
	}

	return nil
}

// Delete deletes a payment record
func (r *PaymentRepositoryImpl) Delete(ctx context.Context, id int) error {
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

// CreateProof creates a payment proof record
func (r *PaymentRepositoryImpl) CreateProof(ctx context.Context, proof *entity.PaymentProof) error {
	query := `
		INSERT INTO payment_proofs (
			payment_id, file_url, file_name, file_type, thumbnail_url, 
			bank_name, account_number, account_holder_name, transfer_date, 
			notes, uploaded_at, image_format, image_size_bytes, base64_thumbnail
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING proof_id
	`

	proof.UploadedAt = time.Now()

	var transferDate sql.NullTime
	if proof.TransferDate != nil {
		transferDate.Time = *proof.TransferDate
		transferDate.Valid = true
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		proof.PaymentID,
		proof.FileURL,
		proof.FileName,
		proof.FileType,
		proof.ThumbnailURL,
		proof.BankName,
		proof.AccountNumber,
		proof.AccountHolderName,
		transferDate,
		proof.Notes,
		proof.UploadedAt,
		proof.ImageFormat,
		proof.ImageSizeBytes,
		proof.Base64Thumbnail,
	).Scan(&proof.ID)

	if err != nil {
		return fmt.Errorf("error creating payment proof: %w", err)
	}

	return nil
}

// GetProofByPaymentID retrieves a payment proof by payment ID
func (r *PaymentRepositoryImpl) GetProofByPaymentID(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	query := `
		SELECT 
			proof_id, payment_id, file_url, file_name, file_type,
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at, 
			image_format, image_size_bytes, base64_thumbnail
		FROM payment_proofs
		WHERE payment_id = $1
	`

	proof := &entity.PaymentProof{}
	var transferDate sql.NullTime

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&proof.ID,
		&proof.PaymentID,
		&proof.FileURL,
		&proof.FileName,
		&proof.FileType,
		&proof.ThumbnailURL,
		&proof.BankName,
		&proof.AccountNumber,
		&proof.AccountHolderName,
		&transferDate,
		&proof.Notes,
		&proof.UploadedAt,
		&proof.ImageFormat,
		&proof.ImageSizeBytes,
		&proof.Base64Thumbnail,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // No proof found, not considering it an error
		}
		return nil, fmt.Errorf("error retrieving payment proof: %w", err)
	}

	// Handle nullable fields
	if transferDate.Valid {
		proof.TransferDate = &transferDate.Time
	}

	return proof, nil
}

// GetByTransactionID retrieves a payment by transaction ID (Midtrans order ID)
func (r *PaymentRepositoryImpl) GetByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE transaction_id = $1
	`

	payment := &entity.Payment{}
	var verifiedBy sql.NullInt32
	var verifiedAt, paymentDate sql.NullTime

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.ID,
		&payment.BookingID,
		&payment.TenantID,
		&payment.InvoiceID,
		&payment.Amount,
		&payment.Status,
		&payment.PaymentMethod,
		&payment.PaymentChannel,
		&payment.TransactionID,
		&payment.PaymentURL,
		&paymentDate,
		&verifiedAt,
		&verifiedBy,
		&payment.Notes,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment with transaction ID %s not found", transactionID)
		}
		return nil, fmt.Errorf("error retrieving payment by transaction ID: %w", err)
	}

	// Handle nullable fields
	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}

	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}

	if verifiedBy.Valid {
		verifiedByInt := int(verifiedBy.Int32)
		payment.VerifiedBy = verifiedByInt
	}

	// Get payment proof if exists
	proof, _ := r.GetProofByPaymentID(ctx, payment.ID)
	if proof != nil {
		payment.Proof = proof
	}

	return payment, nil
}

// GetByTenantIDAndStatus retrieves payments for a specific tenant filtered by status
func (r *PaymentRepositoryImpl) GetByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.PaymentStatus, page, limit int) ([]entity.Payment, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM payments WHERE tenant_id = $1 AND status = $2",
		tenantID, status).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting tenant payments with status: %w", countErr)
	}

	// Get payments
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments 
		WHERE tenant_id = $1 AND status = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying tenant payments with status: %w", err)
	}
	defer rows.Close()

	payments := []entity.Payment{}
	for rows.Next() {
		var payment entity.Payment
		var verifiedBy sql.NullInt32
		var verifiedAt, paymentDate sql.NullTime

		err := rows.Scan(
			&payment.ID,
			&payment.BookingID,
			&payment.TenantID,
			&payment.InvoiceID,
			&payment.Amount,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.PaymentChannel,
			&payment.TransactionID,
			&payment.PaymentURL,
			&paymentDate,
			&verifiedAt,
			&verifiedBy,
			&payment.Notes,
			&payment.CreatedAt,
			&payment.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}

		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}

		if verifiedBy.Valid {
			verifiedByInt := int(verifiedBy.Int32)
			payment.VerifiedBy = verifiedByInt
		}

		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over payment rows: %w", err)
	}

	return payments, totalCount, nil
}

// GetInvoiceByID is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	return nil, nil
}

// GetInvoices is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoices(ctx context.Context, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}

// GetInvoicesByTenantID is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}

// GetInvoicesByTenantIDAndStatus is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}

// GetInvoicesByStatus is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoicesByStatus(ctx context.Context, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	return nil, 0, nil
}

// UpdateInvoice is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) UpdateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	return nil
}

// AddInvoiceItem is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// CreateInvoice is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) CreateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// GetInvoiceItems is a stub to satisfy the PaymentRepository interface
func (r *PaymentRepositoryImpl) GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// Add the missing SavePaymentProof method
func (r *PaymentRepositoryImpl) SavePaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	query := `
		INSERT INTO payment_proofs (
			payment_id, file_url, file_name, file_type, thumbnail_url,
			bank_name, account_number, account_holder_name, transfer_date,
			notes, uploaded_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING proof_id`

	err := r.db.QueryRowContext(ctx, query,
		proof.PaymentID,
		proof.FileURL,
		proof.FileName,
		proof.FileType,
		proof.ThumbnailURL,
		proof.BankName,
		proof.AccountNumber,
		proof.AccountHolderName,
		proof.TransferDate,
		proof.Notes,
		proof.UploadedAt,
	).Scan(&proof.ID)

	if err != nil {
		return fmt.Errorf("failed to save payment proof: %w", err)
	}

	return nil
}
