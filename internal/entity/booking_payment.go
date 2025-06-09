package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BookingPaymentStatus represents the payment status of a booking
type BookingPaymentStatus struct {
	BookingID       int        `json:"booking_id"`
	Status          string     `json:"status"` // "unpaid", "partially_paid", "paid"
	TotalAmount     float64    `json:"total_amount"`
	PaidAmount      float64    `json:"paid_amount"`
	PendingAmount   float64    `json:"pending_amount"`
	LastPaymentDate *time.Time `json:"last_payment_date,omitempty"`
	Payments        []*Payment `json:"payments"`
}

// ToProto converts a BookingPaymentStatus entity to a proto message
func (ps *BookingPaymentStatus) ToProto() *base.GetBookingPaymentStatusResponse {
	if ps == nil {
		return nil
	}

	response := &base.GetBookingPaymentStatusResponse{
		PaymentStatus: ps.Status,
		TotalAmount:   ps.TotalAmount,
		PaidAmount:    ps.PaidAmount,
		PendingAmount: ps.PendingAmount,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Payment status retrieved successfully",
		},
	}

	// Add last payment date if available
	if ps.LastPaymentDate != nil {
		response.LastPaymentDate = timestamppb.New(*ps.LastPaymentDate)
	}

	// Add payments if available
	if len(ps.Payments) > 0 {
		payments := make([]*base.Payment, len(ps.Payments))
		for i, payment := range ps.Payments {
			payments[i] = payment.ToProto()
		}
		response.Payments = payments
	}

	return response
}
