package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// PaymentLinkRepository handles database operations for pre-generated payment links
type PaymentLinkRepository struct {
	db *sql.DB
}

// NewPaymentLinkRepository creates a new payment link repository
func NewPaymentLinkRepository(db *sql.DB) *PaymentLinkRepository {
	return &PaymentLinkRepository{
		db: db,
	}
}

// GetByClassificationAndRentalType retrieves a payment link by room classification and rental type
func (r *PaymentLinkRepository) GetByClassificationAndRentalType(ctx context.Context, classificationID, rentalTypeID int) (*entity.PaymentLink, error) {
	query := `
		SELECT 
			link_id, classification_id, rental_type_id, order_id, 
			payment_link_id, url, created_at, updated_at, is_active
		FROM payment_links
		WHERE classification_id = $1 AND rental_type_id = $2 AND is_active = true
	`

	paymentLink := &entity.PaymentLink{}
	err := r.db.QueryRowContext(ctx, query, classificationID, rentalTypeID).Scan(
		&paymentLink.LinkID,
		&paymentLink.ClassificationID,
		&paymentLink.RentalTypeID,
		&paymentLink.OrderID,
		&paymentLink.PaymentLinkID,
		&paymentLink.URL,
		&paymentLink.CreatedAt,
		&paymentLink.UpdatedAt,
		&paymentLink.IsActive,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no payment link found for classification_id=%d and rental_type_id=%d",
				classificationID, rentalTypeID)
		}
		return nil, err
	}

	return paymentLink, nil
}

// GetByRoomID retrieves a payment link by room ID
func (r *PaymentLinkRepository) GetByRoomID(ctx context.Context, roomID int) (*entity.PaymentLink, error) {
	query := `
		SELECT 
			pl.link_id, pl.classification_id, pl.rental_type_id, pl.order_id, 
			pl.payment_link_id, pl.url, pl.created_at, pl.updated_at, pl.is_active
		FROM payment_links pl
		JOIN rooms r ON pl.classification_id = r.classification_id AND pl.rental_type_id = r.rental_type_id
		WHERE r.room_id = $1 AND pl.is_active = true
	`

	paymentLink := &entity.PaymentLink{}
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(
		&paymentLink.LinkID,
		&paymentLink.ClassificationID,
		&paymentLink.RentalTypeID,
		&paymentLink.OrderID,
		&paymentLink.PaymentLinkID,
		&paymentLink.URL,
		&paymentLink.CreatedAt,
		&paymentLink.UpdatedAt,
		&paymentLink.IsActive,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no payment link found for room_id=%d", roomID)
		}
		return nil, err
	}

	return paymentLink, nil
}

// GetAll retrieves all active payment links
func (r *PaymentLinkRepository) GetAll(ctx context.Context) ([]*entity.PaymentLink, error) {
	query := `
		SELECT 
			link_id, classification_id, rental_type_id, order_id, 
			payment_link_id, url, created_at, updated_at, is_active
		FROM payment_links
		WHERE is_active = true
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []*entity.PaymentLink
	for rows.Next() {
		link := &entity.PaymentLink{}
		err := rows.Scan(
			&link.LinkID,
			&link.ClassificationID,
			&link.RentalTypeID,
			&link.OrderID,
			&link.PaymentLinkID,
			&link.URL,
			&link.CreatedAt,
			&link.UpdatedAt,
			&link.IsActive,
		)
		if err != nil {
			return nil, err
		}
		links = append(links, link)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}
