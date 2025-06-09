package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

// Create inserts a new payment record into the database
func (r *PaymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now

	query := `
		INSERT INTO payments (
			booking_id, tenant_id, invoice_id, amount, status, 
			payment_method, payment_channel, transaction_id, payment_url, 
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		) RETURNING payment_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		payment.BookingID, payment.TenantID, payment.InvoiceID, payment.Amount, payment.Status,
		payment.PaymentMethod, payment.PaymentChannel, payment.TransactionID, payment.PaymentURL,
		payment.PaymentDate, payment.VerifiedAt, payment.VerifiedBy, payment.Notes,
		payment.CreatedAt, payment.UpdatedAt,
	).Scan(&payment.PaymentID)

	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}

	return nil
}

// GetByID retrieves a payment by its ID
func (r *PaymentRepository) GetByID(ctx context.Context, paymentID int) (*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url,
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments
		WHERE payment_id = $1
	`

	var payment entity.Payment
	var invoiceID sql.NullInt64
	var paymentDate, verifiedAt sql.NullTime
	var verifiedBy sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
		&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment not found")
		}
		return nil, fmt.Errorf("error fetching payment: %w", err)
	}

	// Handle nullable fields
	if invoiceID.Valid {
		intVal := int(invoiceID.Int64)
		payment.InvoiceID = &intVal
	}
	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}
	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}
	if verifiedBy.Valid {
		intVal := int(verifiedBy.Int64)
		payment.VerifiedBy = &intVal
	}

	return &payment, nil
}

// GetByBookingID retrieves all payments for a specific booking
func (r *PaymentRepository) GetByBookingID(ctx context.Context, bookingID int) ([]*entity.Payment, error) {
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
		return nil, fmt.Errorf("error fetching payments: %w", err)
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var invoiceID sql.NullInt64
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt64

		err := rows.Scan(
			&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if invoiceID.Valid {
			intVal := int(invoiceID.Int64)
			payment.InvoiceID = &intVal
		}
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}
		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}
		if verifiedBy.Valid {
			intVal := int(verifiedBy.Int64)
			payment.VerifiedBy = &intVal
		}

		payments = append(payments, &payment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating payment rows: %w", err)
	}

	return payments, nil
}

// GetByTenantID retrieves all payments for a specific tenant
func (r *PaymentRepository) GetByTenantID(ctx context.Context, tenantID int, limit, offset int) ([]*entity.Payment, int, error) {
	// First get total count
	countQuery := `SELECT COUNT(*) FROM payments WHERE tenant_id = $1`
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting payments: %w", err)
	}

	// Then get the actual data with pagination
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
		return nil, 0, fmt.Errorf("error fetching payments: %w", err)
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var invoiceID sql.NullInt64
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt64

		err := rows.Scan(
			&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if invoiceID.Valid {
			intVal := int(invoiceID.Int64)
			payment.InvoiceID = &intVal
		}
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}
		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}
		if verifiedBy.Valid {
			intVal := int(verifiedBy.Int64)
			payment.VerifiedBy = &intVal
		}

		payments = append(payments, &payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating payment rows: %w", err)
	}

	return payments, total, nil
}

// UpdateStatus updates the status of a payment
func (r *PaymentRepository) UpdateStatus(ctx context.Context, paymentID int, status entity.PaymentStatus, notes string) error {
	query := `
		UPDATE payments
		SET status = $1, notes = $2, updated_at = $3
		WHERE payment_id = $4
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, status, notes, now, paymentID)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found")
	}

	return nil
}

// VerifyPayment marks a payment as verified
func (r *PaymentRepository) VerifyPayment(ctx context.Context, paymentID, verifierID int) error {
	query := `
		UPDATE payments
		SET status = $1, verified_at = $2, verified_by = $3, updated_at = $4
		WHERE payment_id = $5
	`

	now := time.Now()
	result, err := r.db.ExecContext(
		ctx, query,
		entity.PaymentStatusVerified, now, verifierID, now, paymentID,
	)
	if err != nil {
		return fmt.Errorf("failed to verify payment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found")
	}

	return nil
}

// GetPendingPayments retrieves all pending payments (for admin dashboard)
func (r *PaymentRepository) GetPendingPayments(ctx context.Context, limit, offset int) ([]*entity.Payment, int, error) {
	// First get total count
	countQuery := `SELECT COUNT(*) FROM payments WHERE status = $1`
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, entity.PaymentStatusPending).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting pending payments: %w", err)
	}

	// Then get the actual data with pagination
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount, 
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			t.name as tenant_name, u.full_name as tenant_full_name
		FROM payments p
		LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
		LEFT JOIN users u ON t.user_id = u.user_id
		WHERE p.status = $1
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, entity.PaymentStatusPending, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error fetching pending payments: %w", err)
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var tenant entity.Tenant
		var invoiceID sql.NullInt64
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt64
		var tenantName, tenantFullName sql.NullString

		err := rows.Scan(
			&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
			&tenantName, &tenantFullName,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if invoiceID.Valid {
			intVal := int(invoiceID.Int64)
			payment.InvoiceID = &intVal
		}
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}
		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}
		if verifiedBy.Valid {
			intVal := int(verifiedBy.Int64)
			payment.VerifiedBy = &intVal
		}

		// Set tenant info
		tenant.ID = payment.TenantID
		if tenantName.Valid {
			tenant.Name = tenantName.String
		}
		if tenantFullName.Valid {
			tenant.Name = tenantFullName.String
		}
		payment.Tenant = &tenant

		payments = append(payments, &payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating payment rows: %w", err)
	}

	return payments, total, nil
}

// SavePaymentProof saves payment proof information
func (r *PaymentRepository) SavePaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	query := `
		INSERT INTO payment_proofs (
			payment_id, file_url, file_name, file_type, 
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
		) RETURNING proof_id
	`

	now := time.Now()
	proof.UploadedAt = now

	err := r.db.QueryRowContext(
		ctx, query,
		proof.PaymentID, proof.FileURL, proof.FileName, proof.FileType,
		proof.ThumbnailURL, proof.BankName, proof.AccountNumber, proof.AccountHolderName,
		proof.TransferDate, proof.Notes, proof.UploadedAt,
	).Scan(&proof.ProofID)

	if err != nil {
		return fmt.Errorf("failed to save payment proof: %w", err)
	}

	return nil
}

// GetPaymentProof retrieves payment proof for a payment
func (r *PaymentRepository) GetPaymentProof(ctx context.Context, paymentID int) (*entity.PaymentProof, error) {
	query := `
		SELECT 
			proof_id, payment_id, file_url, file_name, file_type, 
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at
		FROM payment_proofs
		WHERE payment_id = $1
	`

	var proof entity.PaymentProof
	var transferDate sql.NullTime

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&proof.ProofID, &proof.PaymentID, &proof.FileURL, &proof.FileName, &proof.FileType,
		&proof.ThumbnailURL, &proof.BankName, &proof.AccountNumber, &proof.AccountHolderName,
		&transferDate, &proof.Notes, &proof.UploadedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment proof not found")
		}
		return nil, fmt.Errorf("error fetching payment proof: %w", err)
	}

	// Handle nullable fields
	if transferDate.Valid {
		proof.TransferDate = &transferDate.Time
	}

	return &proof, nil
}

// GetPaymentByTransactionID retrieves a payment by its transaction ID
func (r *PaymentRepository) GetPaymentByTransactionID(ctx context.Context, transactionID string) (*entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount, 
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at
		FROM payments p
		WHERE p.transaction_id = $1
	`

	var payment entity.Payment
	var invoiceID sql.NullInt64
	var paymentDate, verifiedAt sql.NullTime
	var verifiedBy sql.NullInt64

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
		&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment not found for transaction ID %s", transactionID)
		}
		return nil, fmt.Errorf("error fetching payment by transaction ID %s: %w", transactionID, err)
	}

	// Handle nullable fields
	if invoiceID.Valid {
		intVal := int(invoiceID.Int64)
		payment.InvoiceID = &intVal
	}
	if paymentDate.Valid {
		payment.PaymentDate = &paymentDate.Time
	}
	if verifiedAt.Valid {
		payment.VerifiedAt = &verifiedAt.Time
	}
	if verifiedBy.Valid {
		intVal := int(verifiedBy.Int64)
		payment.VerifiedBy = &intVal
	}

	// Attempt to get related PaymentProof
	// This is a separate query as it's a one-to-one relation and not always present
	proof, proofErr := r.GetPaymentProof(ctx, payment.PaymentID)
	if proofErr == nil && proof != nil {
		payment.Proof = proof
	} else if proofErr != nil && !strings.Contains(proofErr.Error(), "payment proof not found") {
		// Log or handle error if it's not a "not found" error
		fmt.Printf("Warning: error fetching payment proof for payment %d: %v\\n", payment.PaymentID, proofErr)
	}

	return &payment, nil
}

// Update updates an existing payment record in the database
func (r *PaymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	payment.UpdatedAt = time.Now()

	query := `
		UPDATE payments SET
			booking_id = $1, 
			tenant_id = $2, 
			invoice_id = $3, 
			amount = $4, 
			status = $5, 
			payment_method = $6, 
			payment_channel = $7, 
			transaction_id = $8, 
			payment_url = $9, 
			payment_date = $10, 
			verified_at = $11, 
			verified_by = $12, 
			notes = $13, 
			updated_at = $14
		WHERE payment_id = $15
	`

	result, err := r.db.ExecContext(ctx, query,
		payment.BookingID, payment.TenantID, payment.InvoiceID, payment.Amount, payment.Status,
		payment.PaymentMethod, payment.PaymentChannel, payment.TransactionID, payment.PaymentURL,
		payment.PaymentDate, payment.VerifiedAt, payment.VerifiedBy, payment.Notes,
		payment.UpdatedAt, payment.PaymentID,
	)

	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found for update")
	}

	return nil
}

// DeleteByID deletes a payment by its ID
func (r *PaymentRepository) DeleteByID(ctx context.Context, paymentID int) error {
	query := "DELETE FROM payments WHERE payment_id = $1"
	result, err := r.db.ExecContext(ctx, query, paymentID)
	if err != nil {
		return fmt.Errorf("failed to delete payment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment not found for deletion")
	}
	return nil
}

// GetPaymentsByDateRange retrieves all payments between two dates
func (r *PaymentRepository) GetPaymentsByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*entity.Payment, error) {
	query := `
		SELECT 
			payment_id, booking_id, tenant_id, invoice_id, amount, 
			status, payment_method, payment_channel, transaction_id, payment_url,
			payment_date, verified_at, verified_by, notes, created_at, updated_at
		FROM payments
		WHERE created_at >= $1 AND created_at <= $2
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("error fetching payments: %w", err)
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var invoiceID sql.NullInt64
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt64

		err := rows.Scan(
			&payment.PaymentID, &payment.BookingID, &payment.TenantID, &invoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &payment.TransactionID, &payment.PaymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("error scanning payment row: %w", err)
		}

		// Handle nullable fields
		if invoiceID.Valid {
			intVal := int(invoiceID.Int64)
			payment.InvoiceID = &intVal
		}
		if paymentDate.Valid {
			payment.PaymentDate = &paymentDate.Time
		}
		if verifiedAt.Valid {
			payment.VerifiedAt = &verifiedAt.Time
		}
		if verifiedBy.Valid {
			intVal := int(verifiedBy.Int64)
			payment.VerifiedBy = &intVal
		}

		payments = append(payments, &payment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating payment rows: %w", err)
	}

	return payments, nil
}
