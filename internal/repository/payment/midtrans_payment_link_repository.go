package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// MidtransPaymentLinkRepository handles database operations for Midtrans payment links
type MidtransPaymentLinkRepository struct {
	db *sql.DB
}

// NewMidtransPaymentLinkRepository creates a new Midtrans payment link repository
func NewMidtransPaymentLinkRepository(db *sql.DB) *MidtransPaymentLinkRepository {
	return &MidtransPaymentLinkRepository{
		db: db,
	}
}

// GetPaymentLink retrieves a payment link based on tenant type and rental type
func (r *MidtransPaymentLinkRepository) GetPaymentLink(ctx context.Context, tenantType, rentalType string) (*entity.MidtransPaymentLink, error) {
	query := `
		SELECT 
			link_id, tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		FROM midtrans_payment_links
		WHERE tenant_type = $1 AND rental_type = $2
	`

	var link entity.MidtransPaymentLink
	err := r.db.QueryRowContext(ctx, query, tenantType, rentalType).Scan(
		&link.LinkID, &link.TenantType, &link.RentalType, &link.PaymentURL, &link.LinkCode,
		&link.CreatedAt, &link.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("payment link not found for tenant type %s and rental type %s", tenantType, rentalType)
		}
		return nil, fmt.Errorf("error fetching payment link: %w", err)
	}

	return &link, nil
}

// ListPaymentLinks retrieves all payment links
func (r *MidtransPaymentLinkRepository) ListPaymentLinks(ctx context.Context) ([]*entity.MidtransPaymentLink, error) {
	query := `
		SELECT 
			link_id, tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		FROM midtrans_payment_links
		ORDER BY tenant_type, rental_type
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error fetching payment links: %w", err)
	}
	defer rows.Close()

	var links []*entity.MidtransPaymentLink
	for rows.Next() {
		var link entity.MidtransPaymentLink
		err := rows.Scan(
			&link.LinkID, &link.TenantType, &link.RentalType, &link.PaymentURL, &link.LinkCode,
			&link.CreatedAt, &link.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning payment link row: %w", err)
		}
		links = append(links, &link)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating payment link rows: %w", err)
	}

	return links, nil
}

// CreatePaymentLink inserts a new payment link
func (r *MidtransPaymentLinkRepository) CreatePaymentLink(ctx context.Context, link *entity.MidtransPaymentLink) error {
	now := time.Now()
	link.CreatedAt = now
	link.UpdatedAt = now

	query := `
		INSERT INTO midtrans_payment_links (
			tenant_type, rental_type, payment_link, link_code, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6
		) RETURNING link_id
	`

	err := r.db.QueryRowContext(
		ctx, query,
		link.TenantType, link.RentalType, link.PaymentURL, link.LinkCode, link.CreatedAt, link.UpdatedAt,
	).Scan(&link.LinkID)

	if err != nil {
		return fmt.Errorf("failed to create payment link: %w", err)
	}

	return nil
}

// UpdatePaymentLink updates an existing payment link
func (r *MidtransPaymentLinkRepository) UpdatePaymentLink(ctx context.Context, link *entity.MidtransPaymentLink) error {
	link.UpdatedAt = time.Now()

	query := `
		UPDATE midtrans_payment_links
		SET payment_link = $1, link_code = $2, updated_at = $3
		WHERE link_id = $4
	`

	result, err := r.db.ExecContext(
		ctx, query,
		link.PaymentURL, link.LinkCode, link.UpdatedAt, link.LinkID,
	)
	if err != nil {
		return fmt.Errorf("failed to update payment link: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment link not found")
	}

	return nil
}

// DeletePaymentLink deletes a payment link
func (r *MidtransPaymentLinkRepository) DeletePaymentLink(ctx context.Context, linkID int) error {
	query := `DELETE FROM midtrans_payment_links WHERE link_id = $1`

	result, err := r.db.ExecContext(ctx, query, linkID)
	if err != nil {
		return fmt.Errorf("failed to delete payment link: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment link not found")
	}

	return nil
}
