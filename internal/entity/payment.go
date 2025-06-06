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
	MethodID        int       `db:"method_id"`       // Added to match DB schema
	PaymentMethod   string    `db:"payment_method"`  // Name derived from method_id
	PaymentChannel  string    `db:"payment_channel"` // e.g., BCA, Mandiri, DANA, etc.
	TransactionID   string    `db:"transaction_id"`  // ID from payment gateway or internal ID for manual
	Status          string    `db:"status"`
	PaymentURL      string    `db:"payment_url"`     // URL for payment gateway redirect
	VirtualAccount  string    `db:"virtual_account"` // For bank transfers
	QRCodeURL       string    `db:"qr_code_url"`     // For QR-based payments
	ExpiryTime      time.Time `db:"expiry_time"`
	PaidAt          time.Time `db:"paid_at"`
	PaymentDate     time.Time `db:"payment_date"` // Added to match DB schema
	Provider        string    `db:"provider"`     // Added to match DB schema (midtrans, manual, etc.)
	Metadata        string    `db:"metadata"`     // Added to match DB schema (JSON string)
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
	ReceiptID       string    `db:"receipt_id"`
	ReceiptFileType string    `db:"receipt_file_type"`
	Notes           string    `db:"notes"` // Added for rejection reasons
	Invoice         *Invoice  // Related invoice
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	if p == nil {
		return nil
	}
	payment := &base.Payment{
		PaymentId:       int32(p.ID),
		InvoiceId:       int32(p.InvoiceID),
		Amount:          p.Amount,
		PaymentMethod:   p.PaymentMethod,
		PaymentChannel:  p.PaymentChannel,
		TransactionId:   p.TransactionID,
		Status:          p.Status,
		PaymentUrl:      p.PaymentURL,
		VirtualAccount:  p.VirtualAccount,
		QrCodeUrl:       p.QRCodeURL,
		CreatedAt:       timestamppb.New(p.CreatedAt),
		UpdatedAt:       timestamppb.New(p.UpdatedAt),
		ReceiptId:       p.ReceiptID,
		ReceiptFileType: p.ReceiptFileType,
	}

	if !p.ExpiryTime.IsZero() {
		payment.ExpiryTime = timestamppb.New(p.ExpiryTime)
	}

	if !p.PaidAt.IsZero() {
		payment.PaidAt = timestamppb.New(p.PaidAt)
	}

	if !p.PaymentDate.IsZero() {
		payment.PaymentDate = timestamppb.New(p.PaymentDate)
	}

	// Add provider and metadata if they're in the proto definition
	if p.Provider != "" {
		payment.Provider = p.Provider
	}

	if p.Metadata != "" {
		payment.Metadata = p.Metadata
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

const (
	InvoiceStatusPending  = "pending"
	InvoiceStatusPaid     = "paid"
	InvoiceStatusFailed   = "failed"
	InvoiceStatusRefunded = "refunded"
)

// Invoice represents an invoice for a booking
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

// ToProto converts an Invoice entity to a Invoice proto message
func (i *Invoice) ToProto() *base.Invoice {
	if i == nil {
		return nil
	}
	invoice := &base.Invoice{
		InvoiceId:         int32(i.ID),
		BookingId:         int32(i.BookingID),
		PaymentMethod:     i.PaymentMethod,
		InvoiceNo:         i.InvoiceNo,
		IssuedAt:          timestamppb.New(i.IssuedAt),
		DueDate:           timestamppb.New(i.DueDate),
		Amount:            i.Amount,
		Status:            i.Status,
		MidtransPaymentId: i.MidtransPaymentID,
		ReceiptUrl:        i.ReceiptURL,
		UpdatedAt:         timestamppb.New(i.UpdatedAt),
	}

	if !i.PaidAt.IsZero() {
		invoice.PaidAt = timestamppb.New(i.PaidAt)
	}

	return invoice
}

// InvoiceList represents a list of invoices
type InvoiceList []*Invoice

// ToProto converts an InvoiceList to a slice of proto Invoice messages
func (il InvoiceList) ToProto() []*base.Invoice {
	if il == nil {
		return nil
	}

	invoices := make([]*base.Invoice, len(il))
	for i, invoice := range il {
		invoices[i] = invoice.ToProto()
	}

	return invoices
}

// PaymentAnalytics represents aggregated payment data for analytics
type PaymentAnalytics struct {
	Period           string  `db:"period"`
	TotalAmount      float64 `db:"total_amount"`
	PaidAmount       float64 `db:"paid_amount"`
	PendingAmount    float64 `db:"pending_amount"`
	TransactionCount int     `db:"transaction_count"`
	Category         string  `db:"category"`
}

// ToProto converts PaymentAnalytics to a proto RevenueData message
func (pa *PaymentAnalytics) ToProto() *base.RevenueData {
	if pa == nil {
		return nil
	}

	return &base.RevenueData{
		Period:           pa.Period,
		TotalRevenue:     pa.TotalAmount,
		PaidRevenue:      pa.PaidAmount,
		PendingRevenue:   pa.PendingAmount,
		TransactionCount: int32(pa.TransactionCount),
		Category:         pa.Category,
	}
}

// PaymentAnalyticsList represents a list of payment analytics data
type PaymentAnalyticsList []*PaymentAnalytics

// ToProto converts a list of PaymentAnalytics to a list of proto RevenueData messages
func (pal PaymentAnalyticsList) ToProto() []*base.RevenueData {
	if pal == nil {
		return nil
	}

	result := make([]*base.RevenueData, len(pal))
	for i, pa := range pal {
		result[i] = pa.ToProto()
	}

	return result
}
