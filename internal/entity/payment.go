package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	PaymentStatusPending         = "pending"
	PaymentStatusWaitingApproval = "waiting_approval" // New status for manual payments waiting for admin approval
	PaymentStatusSuccess         = "success"
	PaymentStatusFailed          = "failed"
	PaymentStatusExpired         = "expired"
	PaymentStatusRefunded        = "refunded"
)

// Payment represents a payment transaction
type Payment struct {
	ID              int       `db:"payment_id"`
	InvoiceID       int       `db:"invoice_id"`
	Amount          float64   `db:"amount"`
	PaymentMethod   string    `db:"payment_method"`
	PaymentChannel  string    `db:"payment_channel"` // e.g., BCA, Mandiri, DANA, etc.
	TransactionID   string    `db:"transaction_id"`  // ID from payment gateway or internal ID for manual
	Status          string    `db:"status"`
	PaymentURL      string    `db:"payment_url"`     // URL for payment gateway redirect
	VirtualAccount  string    `db:"virtual_account"` // For bank transfers
	QRCodeURL       string    `db:"qr_code_url"`     // For QR-based payments
	ExpiryTime      time.Time `db:"expiry_time"`
	PaidAt          time.Time `db:"paid_at"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
	ReceiptID       string    `db:"receipt_id"`        // ID for uploaded receipts
	ReceiptFileType string    `db:"receipt_file_type"` // MIME type of receipt file
	Invoice         *Invoice  // Related invoice
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	if p == nil {
		return nil
	}

	payment := &base.Payment{
		PaymentId:      int32(p.ID),
		InvoiceId:      int32(p.InvoiceID),
		Amount:         p.Amount,
		PaymentMethod:  p.PaymentMethod,
		PaymentChannel: p.PaymentChannel,
		TransactionId:  p.TransactionID,
		Status:         p.Status,
		PaymentUrl:     p.PaymentURL,
		VirtualAccount: p.VirtualAccount,
		QrCodeUrl:      p.QRCodeURL,
		CreatedAt:      timestamppb.New(p.CreatedAt),
		UpdatedAt:      timestamppb.New(p.UpdatedAt),
	}

	if !p.ExpiryTime.IsZero() {
		payment.ExpiryTime = timestamppb.New(p.ExpiryTime)
	}

	if !p.PaidAt.IsZero() {
		payment.PaidAt = timestamppb.New(p.PaidAt)
	}

	return payment
}

// PaymentList represents a list of payments
type PaymentList []*Payment

// ToProto converts a PaymentList to a slice of proto Payment messages
func (pl PaymentList) ToProto() []*base.Payment {
	if pl == nil {
		return nil
	}

	payments := make([]*base.Payment, len(pl))
	for i, payment := range pl {
		payments[i] = payment.ToProto()
	}

	return payments
}
