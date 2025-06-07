package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Invoice represents an invoice entity
type Invoice struct {
	InvoiceID         int       `db:"invoice_id" json:"invoice_id"`
	BookingID         int       `db:"booking_id" json:"booking_id"`
	MethodID          int       `db:"method_id" json:"method_id"`
	PaymentMethod     string    `db:"payment_method" json:"payment_method"`
	InvoiceNo         string    `db:"invoice_no" json:"invoice_no"`
	IssuedAt          time.Time `db:"issued_at" json:"issued_at"`
	DueDate           time.Time `db:"due_date" json:"due_date"`
	Amount            float64   `db:"amount" json:"amount"`
	Status            string    `db:"status" json:"status"`
	ReceiptURL        string    `db:"receipt_url" json:"receipt_url"`
	MidtransPaymentID string    `db:"midtrans_payment_id" json:"midtrans_payment_id"`
	PaidAt            time.Time `db:"paid_at" json:"paid_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
	PaymentLinkURL    string    `db:"payment_link_url" json:"payment_link_url"`
	LastPaymentID     int       `db:"last_payment_id" json:"last_payment_id"`

	// Relations
	Booking *Booking `db:"-" json:"booking,omitempty"`
}

// ToProto converts Invoice to proto message
func (i *Invoice) ToProto() *base.Invoice {
	if i == nil {
		return nil
	}

	invoice := &base.Invoice{
		InvoiceId:         int32(i.InvoiceID),
		BookingId:         int32(i.BookingID),
		MethodId:          int32(i.MethodID),
		PaymentMethod:     i.PaymentMethod,
		InvoiceNo:         i.InvoiceNo,
		IssuedAt:          timestamppb.New(i.IssuedAt),
		DueDate:           timestamppb.New(i.DueDate),
		Amount:            i.Amount,
		Status:            i.Status,
		ReceiptUrl:        i.ReceiptURL,
		MidtransPaymentId: i.MidtransPaymentID,
		UpdatedAt:         timestamppb.New(i.UpdatedAt),
		PaymentLinkUrl:    i.PaymentLinkURL,
		LastPaymentId:     int32(i.LastPaymentID),
	}

	// Handle zero time value for PaidAt
	if !i.PaidAt.IsZero() {
		invoice.PaidAt = timestamppb.New(i.PaidAt)
	}

	return invoice
}

// FromProto populates Invoice from proto message
func (i *Invoice) FromProto(proto *base.Invoice) {
	if proto == nil {
		return
	}

	i.InvoiceID = int(proto.InvoiceId)
	i.BookingID = int(proto.BookingId)
	i.MethodID = int(proto.MethodId)
	i.PaymentMethod = proto.PaymentMethod
	i.InvoiceNo = proto.InvoiceNo
	i.Amount = proto.Amount
	i.Status = proto.Status
	i.ReceiptURL = proto.ReceiptUrl
	i.MidtransPaymentID = proto.MidtransPaymentId
	i.PaymentLinkURL = proto.PaymentLinkUrl
	i.LastPaymentID = int(proto.LastPaymentId)

	// Handle timestamp fields
	if proto.IssuedAt != nil {
		i.IssuedAt = proto.IssuedAt.AsTime()
	}

	if proto.DueDate != nil {
		i.DueDate = proto.DueDate.AsTime()
	}

	if proto.PaidAt != nil {
		i.PaidAt = proto.PaidAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		i.UpdatedAt = proto.UpdatedAt.AsTime()
	}
}
