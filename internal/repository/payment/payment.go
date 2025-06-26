package payment

import (
	"context"
	"database/sql"
	"errors"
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
	// Handle nullable string fields
	var transactionID, paymentURL, midtransToken, redirectURL interface{}

	if payment.TransactionID != "" {
		transactionID = payment.TransactionID
	}
	if payment.PaymentURL != "" {
		paymentURL = payment.PaymentURL
	}
	if payment.MidtransToken != "" {
		midtransToken = payment.MidtransToken
	}
	if payment.RedirectURL != "" {
		redirectURL = payment.RedirectURL
	}

	err := r.db.QueryRowContext(
		ctx, query,
		payment.BookingID, payment.TenantID, payment.InvoiceID, payment.Amount, payment.Status,
		payment.PaymentMethod, payment.PaymentChannel, transactionID, paymentURL,
		payment.PaymentDate, payment.Notes, payment.CreatedAt, payment.UpdatedAt,
		midtransToken, redirectURL,
	).Scan(&payment.ID)

	return err
}

// GetByID retrieves a payment by its ID
func (r *SQLPaymentRepository) GetByID(ctx context.Context, id int) (*entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.verified_by_user_id, p.verified_by_role, 
			p.verification_notes, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE p.payment_id = $1
	`

	var payment entity.Payment
	var paymentDate, verifiedAt sql.NullTime
	var verifiedBy, verifiedByUserID sql.NullInt32
	var verifiedByRole, verificationNotes sql.NullString
	var midtransToken, redirectURL, transactionID, paymentURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionID, &paymentURL,
		&paymentDate, &verifiedAt, &verifiedBy, &verifiedByUserID, &verifiedByRole,
		&verificationNotes, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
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

	if verifiedByUserID.Valid {
		userID := int(verifiedByUserID.Int32)
		payment.VerifiedByUserID = &userID
	}

	if verifiedByRole.Valid {
		payment.VerifiedByRole = verifiedByRole.String
	}

	if verificationNotes.Valid {
		payment.VerificationNotes = verificationNotes.String
	}

	if midtransToken.Valid {
		payment.MidtransToken = midtransToken.String
	}
	if redirectURL.Valid {
		payment.RedirectURL = redirectURL.String
	}

	if transactionID.Valid {
		payment.TransactionID = transactionID.String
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
		var midtransToken, redirectURL, transactionIDValue sql.NullString
		var paymentURL sql.NullString

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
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

		if transactionIDValue.Valid {
			payment.TransactionID = transactionIDValue.String
		}

		if paymentURL.Valid {
			payment.PaymentURL = paymentURL.String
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
		var midtransToken, redirectURL, transactionIDValue sql.NullString
		var paymentURL sql.NullString

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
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

		if transactionIDValue.Valid {
			payment.TransactionID = transactionIDValue.String
		}

		if paymentURL.Valid {
			payment.PaymentURL = paymentURL.String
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
	var midtransToken, redirectURL, transactionIDValue, paymentURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, transactionID).Scan(
		&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
		&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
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

	if transactionIDValue.Valid {
		payment.TransactionID = transactionIDValue.String
	}

	if paymentURL.Valid {
		payment.PaymentURL = paymentURL.String
	}

	if transactionIDValue.Valid {
		payment.TransactionID = transactionIDValue.String
	}

	if paymentURL.Valid {
		payment.PaymentURL = paymentURL.String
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
			verified_by_user_id = $5,
			verified_by_role = $6,
			verification_notes = $7,
			notes = $8,
			updated_at = $9,
			payment_url = $10,
			payment_channel = $11,
			midtrans_token = $12,
			midtrans_redirect_url = $13
		WHERE payment_id = $14
	`
	// Handle nullable string fields for update
	var paymentURL, midtransToken, redirectURL interface{}

	if payment.PaymentURL != "" {
		paymentURL = payment.PaymentURL
	}
	if payment.MidtransToken != "" {
		midtransToken = payment.MidtransToken
	}
	if payment.RedirectURL != "" {
		redirectURL = payment.RedirectURL
	}

	_, err := r.db.ExecContext(
		ctx, query,
		payment.Status, payment.PaymentDate, payment.VerifiedAt, payment.VerifiedBy,
		payment.VerifiedByUserID, payment.VerifiedByRole, payment.VerificationNotes,
		payment.Notes, payment.UpdatedAt, paymentURL, payment.PaymentChannel,
		midtransToken, redirectURL, payment.ID,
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
	// Always set FileURL and ThumbnailURL to empty string for DB-only storage
	proof.FileURL = ""
	proof.ThumbnailURL = ""
	query := `
		INSERT INTO payment_proofs (
			payment_id, file_url, file_name, file_type, image_content,
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at, content_encoding, 
			image_format, image_size_bytes, base64_thumbnail
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		) RETURNING proof_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		proof.PaymentID, proof.FileURL, proof.FileName, proof.FileType, proof.ImageContent,
		proof.ThumbnailURL, proof.BankName, proof.AccountNumber, proof.AccountHolderName,
		proof.TransferDate, proof.Notes, proof.UploadedAt, proof.ContentEncoding,
		proof.ImageFormat, proof.ImageSizeBytes, proof.Base64Thumbnail,
	).Scan(&proof.ID)

	if err != nil {
		// Log all metadata except image content for debugging
		fmt.Printf("[ERROR] Failed to insert payment proof: payment_id=%v, file_name=%v, file_type=%v, err=%v\n", proof.PaymentID, proof.FileName, proof.FileType, err)
		return fmt.Errorf("failed to save payment proof: %w", err)
	}

	return nil
}

// UpdatePaymentProof updates a payment proof record
func (r *SQLPaymentRepository) UpdatePaymentProof(ctx context.Context, proof *entity.PaymentProof) error {
	// Always set FileURL and ThumbnailURL to empty string for DB-only storage
	proof.FileURL = ""
	proof.ThumbnailURL = ""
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
			proof_id, payment_id, file_url, file_name, file_type, image_content,
			thumbnail_url, bank_name, account_number, account_holder_name,
			transfer_date, notes, uploaded_at, content_encoding,
			image_format, image_size_bytes, base64_thumbnail
		FROM payment_proofs
		WHERE payment_id = $1
	`

	var proof entity.PaymentProof
	var transferDate sql.NullTime
	var contentEncoding, imageFormat, base64Thumbnail sql.NullString
	var imageSizeBytes sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&proof.ID, &proof.PaymentID, &proof.FileURL, &proof.FileName, &proof.FileType, &proof.ImageContent,
		&proof.ThumbnailURL, &proof.BankName, &proof.AccountNumber, &proof.AccountHolderName,
		&transferDate, &proof.Notes, &proof.UploadedAt, &contentEncoding,
		&imageFormat, &imageSizeBytes, &base64Thumbnail,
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

	if imageFormat.Valid {
		proof.ImageFormat = imageFormat.String
	}

	if imageSizeBytes.Valid {
		proof.ImageSizeBytes = int(imageSizeBytes.Int32)
	}

	if base64Thumbnail.Valid {
		proof.Base64Thumbnail = base64Thumbnail.String
	}

	return &proof, nil
}

// GetPaymentProofMetadata retrieves metadata for a payment proof by payment ID
func (r *SQLPaymentRepository) GetPaymentProofMetadata(ctx context.Context, paymentID int) (*entity.PaymentProofMetadata, error) {
	query := `
		SELECT 
			pp.proof_id, pp.file_name, pp.file_type, pp.uploaded_at,
			pp.image_size_bytes
		FROM payment_proofs pp
		WHERE pp.payment_id = $1
	`

	var metadata entity.PaymentProofMetadata
	var imageSizeBytes sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, paymentID).Scan(
		&metadata.ProofID, &metadata.FileName, &metadata.FileType,
		&metadata.UploadedAt, &imageSizeBytes,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment proof metadata for payment ID %d not found", paymentID)
		}
		return nil, fmt.Errorf("failed to get payment proof metadata: %w", err)
	}

	if imageSizeBytes.Valid {
		metadata.FileSizeBytes = int(imageSizeBytes.Int32)
	}

	metadata.HasThumbnail = true // For simplicity, assume we have thumbnails

	return &metadata, nil
}

// GetTenantPaymentsWithProof retrieves payments for a tenant with proof details
func (r *SQLPaymentRepository) GetTenantPaymentsWithProof(ctx context.Context, tenantID int, filter map[string]interface{}, page, limit int) ([]entity.PaymentWithProof, int, error) {
	// Build WHERE clause based on filters
	whereClause := "WHERE p.tenant_id = $1"
	args := []interface{}{tenantID}
	argIndex := 2

	if status, ok := filter["status"]; ok {
		whereClause += fmt.Sprintf(" AND p.status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}

	if paymentMethod, ok := filter["payment_method"]; ok {
		whereClause += fmt.Sprintf(" AND p.payment_method = $%d", argIndex)
		args = append(args, paymentMethod)
		argIndex++
	}

	// Count query
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM payments p
		%s
	`, whereClause)

	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count payments: %w", err)
	}

	// Main query
	offset := (page - 1) * limit
	query := fmt.Sprintf(`
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url,
			pp.proof_id, pp.file_name, pp.file_type, pp.thumbnail_url, pp.uploaded_at
		FROM payments p
		LEFT JOIN payment_proofs pp ON p.payment_id = pp.payment_id
		%s
		ORDER BY p.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get payments with proof: %w", err)
	}
	defer rows.Close()

	var payments []entity.PaymentWithProof
	for rows.Next() {
		var payment entity.Payment
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt32
		var midtransToken, redirectURL sql.NullString
		var proofID sql.NullInt32
		var fileName, fileType, thumbnailURL sql.NullString
		var transactionIDValue, paymentURL sql.NullString
		var uploadedAt sql.NullTime

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
			&midtransToken, &redirectURL,
			&proofID, &fileName, &fileType, &thumbnailURL, &uploadedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan payment: %w", err)
		}

		// Handle nullable fields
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

		if transactionIDValue.Valid {
			payment.TransactionID = transactionIDValue.String
		}

		if paymentURL.Valid {
			payment.PaymentURL = paymentURL.String
		}

		// Handle proof metadata
		var proofMeta *entity.PaymentProofMetadata
		if proofID.Valid {
			proofMeta = &entity.PaymentProofMetadata{
				ProofID:      int(proofID.Int32),
				HasThumbnail: thumbnailURL.Valid && thumbnailURL.String != "",
			}
			if fileName.Valid {
				proofMeta.FileName = fileName.String
			}
			if fileType.Valid {
				proofMeta.FileType = fileType.String
			}
			if uploadedAt.Valid {
				proofMeta.UploadedAt = uploadedAt.Time
			}
		}

		payments = append(payments, entity.PaymentWithProof{
			Payment:       payment,
			ProofMetadata: proofMeta, // Fixed: ProofMeta -> ProofMetadata
			HasImageProof: proofMeta != nil,
		})
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate payments: %w", err)
	}

	return payments, totalCount, nil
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
			i.status, i.issue_date, i.due_date, i.paid_date, COALESCE(i.notes, '') as notes,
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
			i.status, i.issue_date, i.due_date, i.paid_date, COALESCE(i.notes, '') as notes,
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
			i.status, i.issue_date, i.due_date, i.paid_date, COALESCE(i.notes, '') as notes,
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

// GetInvoicesByBookingID retrieves invoices for a specific booking
func (r *SQLInvoiceRepository) GetInvoicesByBookingID(ctx context.Context, bookingID int) ([]*entity.Invoice, error) {
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, total_amount, 
			status, due_date, COALESCE(notes, '') as notes, created_at, updated_at, payment_method, 
			midtrans_payment_id, receipt_url
		FROM invoices
		WHERE booking_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices for booking ID %d: %w", bookingID, err)
	}
	defer rows.Close()

	var invoices []*entity.Invoice
	for rows.Next() {
		invoice := &entity.Invoice{}
		var paymentMethod, midtransPaymentID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.TotalAmount,
			&invoice.Status, &invoice.DueDate, &invoice.Notes, &invoice.CreatedAt, &invoice.UpdatedAt,
			&paymentMethod, &midtransPaymentID, &receiptURL,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan invoice: %w", err)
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

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate invoices: %w", err)
	}

	return invoices, nil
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

// SaveSnapToken saves a Midtrans Snap token to the database
func (r *SQLMidtransRepository) SaveSnapToken(ctx context.Context, token *entity.MidtransSnapToken) error {
	query := `
		INSERT INTO midtrans_snap_tokens (
			booking_id, invoice_id, token, redirect_url, expiry_time, is_used, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING token_id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		token.BookingID,
		token.InvoiceID,
		token.Token,
		token.RedirectURL,
		token.ExpiryTime,
		token.IsUsed,
		token.CreatedAt,
	).Scan(&token.TokenID)
}

// GetSnapTokenByBookingOrInvoice retrieves a snap token by booking_id or invoice_id
func (r *SQLMidtransRepository) GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error) {
	query := `
		SELECT token_id, booking_id, invoice_id, token, redirect_url, expiry_time, is_used, created_at
		FROM midtrans_snap_tokens
		WHERE (booking_id = $1 OR invoice_id = $2)
		ORDER BY created_at DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, bookingID, invoiceID)
	var snapToken entity.MidtransSnapToken
	err := row.Scan(
		&snapToken.TokenID,
		&snapToken.BookingID,
		&snapToken.InvoiceID,
		&snapToken.Token,
		&snapToken.RedirectURL,
		&snapToken.ExpiryTime,
		&snapToken.IsUsed,
		&snapToken.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &snapToken, nil
}

// GetSnapToken retrieves a snap token by token string
func (r *SQLMidtransRepository) GetSnapToken(ctx context.Context, token string) (*entity.MidtransSnapToken, error) {
	query := `
		SELECT token_id, booking_id, invoice_id, token, redirect_url, expiry_time, is_used, created_at
		FROM midtrans_snap_tokens
		WHERE token = $1
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, token)
	var snapToken entity.MidtransSnapToken
	err := row.Scan(
		&snapToken.TokenID,
		&snapToken.BookingID,
		&snapToken.InvoiceID,
		&snapToken.Token,
		&snapToken.RedirectURL,
		&snapToken.ExpiryTime,
		&snapToken.IsUsed,
		&snapToken.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &snapToken, nil
}

// MarkTokenAsUsed updates a token to mark it as used
func (r *SQLMidtransRepository) MarkTokenAsUsed(ctx context.Context, tokenID int) error {
	query := `UPDATE midtrans_snap_tokens SET is_used = true WHERE token_id = $1`
	_, err := r.db.ExecContext(ctx, query, tokenID)
	return err
}

// GetByBookingID retrieves payments for a specific booking
func (r *SQLPaymentRepository) GetByBookingID(ctx context.Context, bookingID int) ([]entity.Payment, error) {
	query := `
		SELECT 
			p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
			p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
			p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
			p.midtrans_token, p.midtrans_redirect_url
		FROM payments p
		WHERE p.booking_id = $1
		ORDER BY p.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []entity.Payment
	for rows.Next() {
		var payment entity.Payment
		var paymentDate, verifiedAt sql.NullTime
		var verifiedBy sql.NullInt32
		var midtransToken, redirectURL, transactionIDValue, paymentURL sql.NullString

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
			&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
			&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
			&midtransToken, &redirectURL,
		)
		if err != nil {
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

		if transactionIDValue.Valid {
			payment.TransactionID = transactionIDValue.String
		}

		if paymentURL.Valid {
			payment.PaymentURL = paymentURL.String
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

	return payments, nil
}

// GetTenantInvoiceByID retrieves an invoice by ID for a specific tenant with optional includes
func (r *SQLInvoiceRepository) GetTenantInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.Invoice, error) {
	query := `
		SELECT 
			i.invoice_id, i.booking_id, i.tenant_id, i.invoice_number, i.total_amount,
			i.status, i.issue_date, i.due_date, i.paid_date, COALESCE(i.notes, '') as notes,
			i.created_at, i.updated_at, i.payment_method, i.midtrans_payment_id, i.receipt_url
		FROM invoices i
		WHERE i.invoice_id = $1 AND i.tenant_id = $2
	`

	var invoice entity.Invoice
	var paidDate sql.NullTime
	var paymentMethod, midtransPaymentID, receiptURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, invoiceID, tenantID).Scan(
		&invoice.ID, &invoice.BookingID, &invoice.TenantID, &invoice.InvoiceNumber, &invoice.TotalAmount,
		&invoice.Status, &invoice.IssueDate, &invoice.DueDate, &paidDate, &invoice.Notes,
		&invoice.CreatedAt, &invoice.UpdatedAt, &paymentMethod, &midtransPaymentID, &receiptURL,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("invoice with ID %d not found for tenant %d", invoiceID, tenantID)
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

// GetEnhancedInvoiceByID retrieves complete invoice information with tenant, booking, room, and payment details
func (r *SQLInvoiceRepository) GetEnhancedInvoiceByID(ctx context.Context, tenantID, invoiceID int, includePayments, includeItems, includeProofMetadata bool) (*entity.EnhancedInvoice, error) {
	// Start with basic invoice
	invoice, err := r.GetTenantInvoiceByID(ctx, tenantID, invoiceID, includePayments, includeItems, includeProofMetadata)
	if err != nil {
		return nil, err
	}

	enhancedInvoice := &entity.EnhancedInvoice{
		Invoice: invoice,
	}

	// Get tenant information
	tenantQuery := `
		SELECT 
			t.tenant_id, t.user_id, t.type_id, t.gender, t.phone, t.address, t.nim,
			t.home_latitude, t.home_longitude, t.distance_to_campus, t.created_at, t.updated_at,
			u.full_name, u.email,
			tt.name as tenant_type_name
		FROM tenants t
		JOIN users u ON t.user_id = u.user_id
		JOIN tenant_types tt ON t.type_id = tt.type_id
		WHERE t.tenant_id = $1
	`

	var tenant entity.Tenant

	err = r.db.QueryRowContext(ctx, tenantQuery, tenantID).Scan(
		&tenant.ID, &tenant.UserID, &tenant.TypeID, &tenant.Gender, &tenant.Phone, &tenant.Address, &tenant.NIM,
		&tenant.HomeLatitude, &tenant.HomeLongitude, &tenant.DistanceToCampus, &tenant.CreatedAt, &tenant.UpdatedAt,
		&tenant.Name, &tenant.Email, &tenant.TenantType,
	)
	if err == nil {
		enhancedInvoice.TenantInfo = &tenant
	}

	// Get booking information
	if invoice.BookingID > 0 {
		bookingQuery := `
			SELECT 
				b.booking_id, b.tenant_id, b.room_id, b.check_in, b.check_out,
				b.total_amount, b.status, b.created_at, b.updated_at, b.payment_status
			FROM bookings b
			WHERE b.booking_id = $1
		`

		var booking entity.Booking
		err = r.db.QueryRowContext(ctx, bookingQuery, invoice.BookingID).Scan(
			&booking.BookingID, &booking.TenantID, &booking.RoomID, &booking.CheckIn, &booking.CheckOut,
			&booking.TotalAmount, &booking.Status, &booking.CreatedAt, &booking.UpdatedAt, &booking.PaymentStatus,
		)
		if err == nil {
			enhancedInvoice.BookingInfo = &booking

			// Get room information
			if booking.RoomID > 0 {
				roomQuery := `
					SELECT 
						r.room_id, r.name, r.classification_id, r.capacity, r.description, r.created_at, r.updated_at,
						rc.name as classification_name
					FROM rooms r
					JOIN room_classifications rc ON r.classification_id = rc.classification_id
					WHERE r.room_id = $1
				`

				var room entity.Room
				var classificationName string

				err = r.db.QueryRowContext(ctx, roomQuery, booking.RoomID).Scan(
					&room.ID, &room.Name, &room.ClassificationID, &room.Capacity, &room.Description, &room.CreatedAt, &room.UpdatedAt,
					&classificationName,
				)
				if err == nil {
					room.Classification = classificationName
					enhancedInvoice.RoomInfo = &room
				}
			}
		}
	}

	// Get payments and payment proofs if requested
	if includePayments {
		paymentsQuery := `
			SELECT 
				p.payment_id, p.booking_id, p.tenant_id, p.invoice_id, p.amount,
				p.status, p.payment_method, p.payment_channel, p.transaction_id, p.payment_url,
				p.payment_date, p.verified_at, p.verified_by, p.notes, p.created_at, p.updated_at,
				p.midtrans_token, p.midtrans_redirect_url
			FROM payments p
			WHERE p.invoice_id = $1
			ORDER BY p.created_at DESC
		`

		rows, err := r.db.QueryContext(ctx, paymentsQuery, invoiceID)
		if err == nil {
			defer rows.Close()

			var payments []entity.Payment
			var paymentProofs []entity.PaymentProof

			for rows.Next() {
				var payment entity.Payment
				var paymentDate, verifiedAt sql.NullTime
				var verifiedBy sql.NullInt32
				var midtransToken, redirectURL, transactionIDValue, paymentURL sql.NullString

				err := rows.Scan(
					&payment.ID, &payment.BookingID, &payment.TenantID, &payment.InvoiceID, &payment.Amount,
					&payment.Status, &payment.PaymentMethod, &payment.PaymentChannel, &transactionIDValue, &paymentURL,
					&paymentDate, &verifiedAt, &verifiedBy, &payment.Notes, &payment.CreatedAt, &payment.UpdatedAt,
					&midtransToken, &redirectURL,
				)
				if err == nil {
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

					if transactionIDValue.Valid {
						payment.TransactionID = transactionIDValue.String
					}

					if paymentURL.Valid {
						payment.PaymentURL = paymentURL.String
					}

					// Get payment proof if requested and payment is manual
					if includeProofMetadata && payment.PaymentMethod == entity.PaymentMethodManual {
						proofQuery := `
							SELECT 
								proof_id, payment_id, file_url, file_name, file_type, thumbnail_url,
								bank_name, account_number, account_holder_name, transfer_date, notes, uploaded_at,
								content_encoding, image_format, image_size_bytes, base64_thumbnail
							FROM payment_proofs
							WHERE payment_id = $1
						`

						var proof entity.PaymentProof
						var transferDate sql.NullTime
						var contentEncoding, imageFormat, base64Thumbnail sql.NullString
						var imageSizeBytes sql.NullInt32

						proofErr := r.db.QueryRowContext(ctx, proofQuery, payment.ID).Scan(
							&proof.ID, &proof.PaymentID, &proof.FileURL, &proof.FileName, &proof.FileType, &proof.ThumbnailURL,
							&proof.BankName, &proof.AccountNumber, &proof.AccountHolderName, &transferDate, &proof.Notes, &proof.UploadedAt,
							&contentEncoding, &imageFormat, &imageSizeBytes, &base64Thumbnail,
						)
						if proofErr == nil {
							if transferDate.Valid {
								proof.TransferDate = &transferDate.Time
							}
							if contentEncoding.Valid {
								proof.ContentEncoding = contentEncoding.String
							}
							if imageFormat.Valid {
								proof.ImageFormat = imageFormat.String
							}
							if imageSizeBytes.Valid {
								proof.ImageSizeBytes = int(imageSizeBytes.Int32)
							}
							if base64Thumbnail.Valid {
								proof.Base64Thumbnail = base64Thumbnail.String
							}

							paymentProofs = append(paymentProofs, proof)
							payment.Proof = &proof
						}
					}

					payments = append(payments, payment)
				}
			}

			enhancedInvoice.Payments = payments
			enhancedInvoice.PaymentProofs = paymentProofs
		}
	}

	return enhancedInvoice, nil
}
