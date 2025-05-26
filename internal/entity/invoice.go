package entity

import (
	"time"
)

// Invoice represents a payment invoice for a booking
type Invoice struct {
	ID                int       `json:"invoice_id"`
	BookingID         int       `json:"booking_id"`
	PaymentMethod     string    `json:"payment_method"`
	InvoiceNo         string    `json:"invoice_no"`
	IssuedAt          time.Time `json:"issued_at"`
	DueDate           time.Time `json:"due_date"`
	Amount            float64   `json:"amount"`
	Status            string    `json:"status"` // pending, paid, failed, refunded
	MidtransPaymentID string    `json:"midtrans_payment_id,omitempty"`
	ReceiptURL        string    `json:"receipt_url,omitempty"`
	PaidAt            time.Time `json:"paid_at,omitempty"`
	UpdatedAt         time.Time `json:"updated_at"`

	// Relations
	Booking *Booking `json:"booking,omitempty"`
}

// InvoiceStatus constants
const (
	InvoiceStatusPending  = "pending"
	InvoiceStatusPaid     = "paid"
	InvoiceStatusFailed   = "failed"
	InvoiceStatusRefunded = "refunded"
)
