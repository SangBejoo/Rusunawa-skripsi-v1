package midtrans

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// MidtransRepository handles data access for Midtrans transactions and callbacks
type MidtransRepository struct {
	db *sql.DB
}

// NewMidtransRepository creates a new midtrans repository
func NewMidtransRepository(db *sql.DB) *MidtransRepository {
	return &MidtransRepository{
		db: db,
	}
}

// SaveTransaction stores a Midtrans transaction record
func (r *MidtransRepository) SaveTransaction(ctx context.Context, transaction *entity.MidtransTransaction) error {
	query := `
		INSERT INTO midtrans_transactions (
			order_id, transaction_id, payment_id, status_code, 
			transaction_status, fraud_status, payment_type, 
			gross_amount, transaction_time, signature_key, 
			raw_response, created_at, updated_at, status_message
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		transaction.OrderID,
		transaction.TransactionID,
		transaction.PaymentID,
		transaction.StatusCode,
		transaction.TransactionStatus,
		transaction.FraudStatus,
		transaction.PaymentType,
		transaction.GrossAmount,
		transaction.TransactionTime,
		transaction.SignatureKey,
		transaction.RawResponse,
		transaction.CreatedAt,
		transaction.UpdatedAt,
		transaction.StatusMessage,
	).Scan(&transaction.ID)
}

// UpdateTransaction updates an existing Midtrans transaction
func (r *MidtransRepository) UpdateTransaction(ctx context.Context, transaction *entity.MidtransTransaction) error {
	query := `
		UPDATE midtrans_transactions SET
			transaction_id = $1,
			status_code = $2,
			transaction_status = $3,
			fraud_status = $4,
			payment_type = $5,
			gross_amount = $6,
			transaction_time = $7,
			signature_key = $8,
			raw_response = $9,
			updated_at = $10,
			status_message = $11
		WHERE order_id = $12
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		transaction.TransactionID,
		transaction.StatusCode,
		transaction.TransactionStatus,
		transaction.FraudStatus,
		transaction.PaymentType,
		transaction.GrossAmount,
		transaction.TransactionTime,
		transaction.SignatureKey,
		transaction.RawResponse,
		time.Now(),
		transaction.StatusMessage,
		transaction.OrderID,
	)

	return err
}

// GetTransactionByOrderID retrieves a transaction by its order ID
func (r *MidtransRepository) GetTransactionByOrderID(ctx context.Context, orderID string) (*entity.MidtransTransaction, error) {
	query := `
		SELECT id, order_id, transaction_id, payment_id, status_code, 
			   transaction_status, fraud_status, payment_type, gross_amount,
			   transaction_time, signature_key, raw_response, created_at, updated_at, 
			   status_message
		FROM midtrans_transactions
		WHERE order_id = $1
	`

	row := r.db.QueryRow(query, orderID)

	var transaction entity.MidtransTransaction
	err := row.Scan(
		&transaction.ID,
		&transaction.OrderID,
		&transaction.TransactionID,
		&transaction.PaymentID,
		&transaction.StatusCode,
		&transaction.TransactionStatus,
		&transaction.FraudStatus,
		&transaction.PaymentType,
		&transaction.GrossAmount,
		&transaction.TransactionTime,
		&transaction.SignatureKey,
		&transaction.RawResponse,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
		&transaction.StatusMessage,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Not found but not an error
		}
		return nil, err
	}

	return &transaction, nil
}

// GetTransactionByTransactionID retrieves a transaction by transaction ID (interface signature)
func (r *MidtransRepository) GetTransactionByTransactionID(ctx context.Context, transactionID string) (*entity.MidtransTransaction, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// GetTransactionsByPaymentID retrieves transactions by payment ID (interface signature)
func (r *MidtransRepository) GetTransactionsByPaymentID(ctx context.Context, paymentID int) ([]entity.MidtransTransaction, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// LogCallback logs a callback (interface signature)
func (r *MidtransRepository) LogCallback(ctx context.Context, log *entity.MidtransCallbackLog) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// SaveSnapToken stores a new SNAP token for frontend integration
func (r *MidtransRepository) SaveSnapToken(ctx context.Context, token *entity.MidtransSnapToken) error {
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

// GetSnapToken is a stub to satisfy the MidtransRepository interface
func (r *MidtransRepository) GetSnapToken(ctx context.Context, token string) (*entity.MidtransSnapToken, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// MarkTokenAsUsed updates a token to mark it as used
func (r *MidtransRepository) MarkTokenAsUsed(ctx context.Context, tokenID int) error {
	query := `UPDATE midtrans_snap_tokens SET is_used = true WHERE token_id = $1`
	_, err := r.db.ExecContext(ctx, query, tokenID)
	return err
}

// CreatePaymentLink is a stub to satisfy the MidtransRepository interface
func (r *MidtransRepository) CreatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	// This repository does not manage payment links directly. Use MidtransPaymentLinkRepository instead.
	return nil, nil
}

// DeletePaymentLink is a stub to satisfy the MidtransRepository interface
func (r *MidtransRepository) DeletePaymentLink(ctx context.Context, id int) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// GetPaymentLinks is a stub to satisfy the MidtransRepository interface
func (r *MidtransRepository) GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// UpdatePaymentLink is a stub to satisfy the MidtransRepository interface
func (r *MidtransRepository) UpdatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	// This repository does not manage payment links directly. Use MidtransPaymentLinkRepository instead.
	return nil, nil
}

// GetSnapTokenByBookingOrInvoice retrieves a snap token by booking_id or invoice_id
func (r *MidtransRepository) GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error) {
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
