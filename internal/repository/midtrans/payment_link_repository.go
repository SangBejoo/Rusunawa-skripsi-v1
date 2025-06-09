package midtrans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// MidtransPaymentLinkRepository handles data access for midtrans payment links
type MidtransPaymentLinkRepository struct {
	db *sql.DB
}

// NewMidtransPaymentLinkRepository creates a new midtrans payment link repository
func NewMidtransPaymentLinkRepository(db *sql.DB) *MidtransPaymentLinkRepository {
	return &MidtransPaymentLinkRepository{
		db: db,
	}
}

// Create creates a new payment link
func (r *MidtransPaymentLinkRepository) Create(ctx context.Context, link *entity.PaymentLink) error {
	query := `
		INSERT INTO midtrans_payment_links (tenant_type, rental_type, payment_link, link_code, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING link_id, created_at, updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		link.TenantType,
		link.RentalType,
		link.PaymentLink,
		link.LinkCode,
	).Scan(
		&link.ID,
		&link.CreatedAt,
		&link.UpdatedAt,
	)
}

// GetByTypes gets payment links for specific tenant and rental types
func (r *MidtransPaymentLinkRepository) GetByTypes(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	query := `
		SELECT link_id, tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		FROM midtrans_payment_links
		WHERE ($1 = '' OR tenant_type = $1)
		  AND ($2 = '' OR rental_type = $2)
		ORDER BY tenant_type, rental_type
	`

	rows, err := r.db.QueryContext(ctx, query, tenantType, rentalType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []entity.PaymentLink
	for rows.Next() {
		var link entity.PaymentLink
		if err := rows.Scan(
			&link.ID,
			&link.TenantType,
			&link.RentalType,
			&link.PaymentLink,
			&link.LinkCode,
			&link.CreatedAt,
			&link.UpdatedAt,
		); err != nil {
			return nil, err
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

// GetByID gets a payment link by ID
func (r *MidtransPaymentLinkRepository) GetByID(ctx context.Context, linkID int) (*entity.PaymentLink, error) {
	query := `
		SELECT link_id, tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		FROM midtrans_payment_links
		WHERE link_id = $1
	`

	var link entity.PaymentLink
	err := r.db.QueryRowContext(ctx, query, linkID).Scan(
		&link.ID,
		&link.TenantType,
		&link.RentalType,
		&link.PaymentLink,
		&link.LinkCode,
		&link.CreatedAt,
		&link.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment link not found")
		}
		return nil, err
	}

	return &link, nil
}

// Update updates a payment link
func (r *MidtransPaymentLinkRepository) Update(ctx context.Context, link *entity.PaymentLink) error {
	query := `
		UPDATE midtrans_payment_links
		SET tenant_type = $1,
			rental_type = $2,
			payment_link = $3,
			link_code = $4,
			updated_at = NOW()
		WHERE link_id = $5
		RETURNING updated_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		link.TenantType,
		link.RentalType,
		link.PaymentLink,
		link.LinkCode,
		link.ID,
	).Scan(&link.UpdatedAt)
}

// GetAll gets all payment links
func (r *MidtransPaymentLinkRepository) GetAll(ctx context.Context) ([]entity.PaymentLink, error) {
	query := `
		SELECT link_id, tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		FROM midtrans_payment_links
		ORDER BY tenant_type, rental_type
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []entity.PaymentLink
	for rows.Next() {
		var link entity.PaymentLink
		if err := rows.Scan(
			&link.ID,
			&link.TenantType,
			&link.RentalType,
			&link.PaymentLink,
			&link.LinkCode,
			&link.CreatedAt,
			&link.UpdatedAt,
		); err != nil {
			return nil, err
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

// Delete deletes a payment link
func (r *MidtransPaymentLinkRepository) Delete(ctx context.Context, linkID int) error {
	query := `DELETE FROM midtrans_payment_links WHERE link_id = $1`
	_, err := r.db.ExecContext(ctx, query, linkID)
	return err
}

// GetPaymentLinks is an alias for GetByTypes to match the method name used in usecase
func (r *MidtransPaymentLinkRepository) GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]entity.PaymentLink, error) {
	return r.GetByTypes(ctx, tenantType, rentalType)
}

// CreatePaymentLink is an alias for Create to match the method name used in usecase
func (r *MidtransPaymentLinkRepository) CreatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	err := r.Create(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment link: %w", err)
	}
	return link, nil
}

// UpdatePaymentLink is an alias for Update to match the method name used in usecase
func (r *MidtransPaymentLinkRepository) UpdatePaymentLink(ctx context.Context, link *entity.PaymentLink) (*entity.PaymentLink, error) {
	err := r.Update(ctx, link)
	if err != nil {
		return nil, fmt.Errorf("failed to update payment link: %w", err)
	}
	return link, nil
}

// DeletePaymentLink deletes a payment link by int ID (to match interface)
func (r *MidtransPaymentLinkRepository) DeletePaymentLink(ctx context.Context, id int) error {
	return r.Delete(ctx, id)
}

// GetSnapToken is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) GetSnapToken(ctx context.Context, token string) (*entity.MidtransSnapToken, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// UpdateTransaction is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) UpdateTransaction(ctx context.Context, transaction *entity.MidtransTransaction) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// GetTransactionByOrderID is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) GetTransactionByOrderID(ctx context.Context, orderID string) (*entity.MidtransTransaction, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// GetTransactionByTransactionID is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) GetTransactionByTransactionID(ctx context.Context, transactionID string) (*entity.MidtransTransaction, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// GetTransactionsByPaymentID is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) GetTransactionsByPaymentID(ctx context.Context, paymentID int) ([]entity.MidtransTransaction, error) {
	// Not implemented, stub for interface compatibility
	return nil, nil
}

// LogCallback is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) LogCallback(ctx context.Context, log *entity.MidtransCallbackLog) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// SaveSnapToken is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) SaveSnapToken(ctx context.Context, token *entity.MidtransSnapToken) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// MarkTokenAsUsed is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) MarkTokenAsUsed(ctx context.Context, tokenID int) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// SaveTransaction is a stub to satisfy the MidtransRepository interface
func (r *MidtransPaymentLinkRepository) SaveTransaction(ctx context.Context, transaction *entity.MidtransTransaction) error {
	// Not implemented, stub for interface compatibility
	return nil
}

// GetSnapTokenByBookingOrInvoice implements entity.MidtransRepository for compatibility but always returns nil
func (r *MidtransPaymentLinkRepository) GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*entity.MidtransSnapToken, error) {
	return nil, nil
}
