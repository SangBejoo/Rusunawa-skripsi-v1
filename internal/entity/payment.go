package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PaymentMethod represents a payment method from the payment_methods table
type PaymentMethod struct {
	MethodID int    `db:"method_id"`
	Name     string `db:"name"`
}

// ToProto converts PaymentMethod to proto
func (pm *PaymentMethod) ToProto() *base.PaymentMethod {
	return &base.PaymentMethod{
		MethodId: int32(pm.MethodID),
		Name:     pm.Name,
	}
}

// PaymentStatus represents the possible payment statuses as defined in the payment_status enum
type PaymentStatus string

// Define payment statuses
const (
	PaymentStatusPending         PaymentStatus = "pending"
	PaymentStatusWaitingApproval PaymentStatus = "waiting_approval"
	PaymentStatusSuccess         PaymentStatus = "success"
	PaymentStatusFailed          PaymentStatus = "failed"
	PaymentStatusRefunded        PaymentStatus = "refunded"
	PaymentStatusExpired         PaymentStatus = "expired" // Add this constant
)

// InvoiceStatus represents the possible invoice statuses as defined in the invoice_status enum
type InvoiceStatus string

// Define invoice statuses
const (
	InvoiceStatusPending  InvoiceStatus = "pending"
	InvoiceStatusPaid     InvoiceStatus = "paid"
	InvoiceStatusFailed   InvoiceStatus = "failed"
	InvoiceStatusRefunded InvoiceStatus = "refunded"
)

// Invoice represents an invoice from the invoices table
// Payment represents a payment from the payments table
type Payment struct {
	PaymentID       int       `db:"payment_id" json:"payment_id"`
	InvoiceID       int       `db:"invoice_id" json:"invoice_id"`
	Amount          float64   `db:"amount" json:"amount"`
	MethodID        int       `db:"method_id" json:"method_id"`
	PaymentMethod   string    `db:"payment_method" json:"payment_method"`
	PaymentChannel  string    `db:"payment_channel" json:"payment_channel"`
	TransactionID   string    `db:"transaction_id" json:"transaction_id"`
	Status          string    `db:"status" json:"status"`
	PaymentURL      string    `db:"payment_url" json:"payment_url"`
	VirtualAccount  string    `db:"virtual_account" json:"virtual_account"`
	QRCodeURL       string    `db:"qr_code_url" json:"qr_code_url"`
	ExpiryTime      time.Time `db:"expiry_time" json:"expiry_time"`
	PaidAt          time.Time `db:"paid_at" json:"paid_at"`
	PaymentDate     time.Time `db:"payment_date" json:"payment_date"`
	Provider        string    `db:"provider" json:"provider"`
	Metadata        string    `db:"metadata" json:"metadata"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
	ReceiptID       string    `db:"receipt_id" json:"receipt_id"`
	ReceiptFileType string    `db:"receipt_file_type" json:"receipt_file_type"`
	Notes           string    `db:"notes" json:"notes"`

	// Related entities
	Invoice *Invoice `db:"-" json:"invoice,omitempty"`
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	if p == nil {
		return nil
	}

	payment := &base.Payment{
		PaymentId:         int32(p.PaymentID),
		InvoiceId:         int32(p.InvoiceID),
		Amount:            p.Amount,
		PaymentMethodType: p.PaymentMethod, // Changed field name to match proto
		PaymentChannel:    p.PaymentChannel,
		PaymentUrl:        p.PaymentURL,
		VirtualAccount:    p.VirtualAccount,
		QrCodeUrl:         p.QRCodeURL,
		Provider:          p.Provider,
		TransactionId:     p.TransactionID,
		Status:            p.Status,
		Metadata:          p.Metadata,
		CreatedAt:         timestamppb.New(p.CreatedAt),
		UpdatedAt:         timestamppb.New(p.UpdatedAt),
		ReceiptUrl:        p.ReceiptID,
		ReceiptFileType:   p.ReceiptFileType,
		Notes:             p.Notes,
	}

	// Handle zero time values
	if !p.ExpiryTime.IsZero() {
		payment.ExpiryTime = timestamppb.New(p.ExpiryTime)
	}

	if !p.PaidAt.IsZero() {
		payment.PaidAt = timestamppb.New(p.PaidAt)
	}

	if !p.PaymentDate.IsZero() {
		payment.PaymentDate = timestamppb.New(p.PaymentDate)
	}

	return payment
}

// FromProto populates Payment from proto message
func (p *Payment) FromProto(proto *base.Payment) {
	if proto == nil {
		return
	}

	p.PaymentID = int(proto.PaymentId)
	p.InvoiceID = int(proto.InvoiceId)
	p.Amount = proto.Amount
	p.PaymentMethod = proto.PaymentMethodType // Changed field name to match proto
	p.PaymentChannel = proto.PaymentChannel
	p.PaymentURL = proto.PaymentUrl
	p.VirtualAccount = proto.VirtualAccount
	p.QRCodeURL = proto.QrCodeUrl
	p.Provider = proto.Provider
	p.TransactionID = proto.TransactionId
	p.Status = proto.Status
	p.Metadata = proto.Metadata
	p.ReceiptID = proto.ReceiptUrl
	p.ReceiptFileType = proto.ReceiptFileType
	p.Notes = proto.Notes

	// Handle timestamp fields
	if proto.CreatedAt != nil {
		p.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		p.UpdatedAt = proto.UpdatedAt.AsTime()
	}

	if proto.ExpiryTime != nil {
		p.ExpiryTime = proto.ExpiryTime.AsTime()
	}

	if proto.PaidAt != nil {
		p.PaidAt = proto.PaidAt.AsTime()
	}

	if proto.PaymentDate != nil {
		p.PaymentDate = proto.PaymentDate.AsTime()
	}
}

// PaymentAnalytics represents analytics data for payments
type PaymentAnalytics struct {
	Period           string  `json:"period"`
	TotalAmount      float64 `json:"total_amount"`
	PaidAmount       float64 `json:"paid_amount"`
	PendingAmount    float64 `json:"pending_amount"`
	TransactionCount int     `json:"transaction_count"`
	Category         string  `json:"category,omitempty"`
}

// RoomClassification represents a room classification from room_classifications table
type RoomClassification struct {
	ClassificationID int32  `db:"classification_id"`
	Name             string `db:"name"`
}

// RentalType represents a rental type from rental_types table

// PaymentLink represents a pre-generated payment link from the payment_links table
type PaymentLink struct {
	LinkID           int       `db:"link_id"`
	ClassificationID int       `db:"classification_id"`
	RentalTypeID     int       `db:"rental_type_id"`
	OrderID          string    `db:"order_id"`
	PaymentLinkID    string    `db:"payment_link_id"`
	URL              string    `db:"url"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
	IsActive         bool      `db:"is_active"`

	// Relations
	Classification *RoomClassification `db:"-"`
	RentalType     *RentalType         `db:"-"`
}

// ToProto converts PaymentLink to proto
func (pl *PaymentLink) ToProto() *base.PaymentLink {
	if pl == nil {
		return nil
	}

	return &base.PaymentLink{
		LinkId:           int32(pl.LinkID),
		ClassificationId: int32(pl.ClassificationID),
		RentalTypeId:     int32(pl.RentalTypeID),
		OrderId:          pl.OrderID,
		PaymentLinkId:    pl.PaymentLinkID,
		Url:              pl.URL,
		CreatedAt:        timestamppb.New(pl.CreatedAt),
		UpdatedAt:        timestamppb.New(pl.UpdatedAt),
		IsActive:         pl.IsActive,
	}
}
