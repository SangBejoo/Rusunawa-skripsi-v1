package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PaymentStatus represents the possible payment statuses for a rental
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

// RentalStatus represents the possible rental statuses
type RentalStatus string

const (
	RentalStatusPending   RentalStatus = "pending"
	RentalStatusActive    RentalStatus = "active"
	RentalStatusCompleted RentalStatus = "completed"
	RentalStatusCancelled RentalStatus = "cancelled"
	RentalStatusExpired   RentalStatus = "expired"
)

// Rental represents a room rental entity
type Rental struct {
	ID            string        `db:"rental_id" json:"id"`
	TenantID      string        `db:"tenant_id" json:"tenant_id"`
	RoomID        int           `db:"room_id" json:"room_id"`
	StartDate     time.Time     `db:"start_date" json:"start_date"`
	EndDate       time.Time     `db:"end_date" json:"end_date"`
	Status        RentalStatus  `db:"status" json:"status"`
	PaymentStatus PaymentStatus `db:"payment_status" json:"payment_status"`
	TotalAmount   float64       `db:"total_amount" json:"total_amount"`
	Notes         string        `db:"notes" json:"notes"`
	CreatedAt     time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `db:"updated_at" json:"updated_at"`
	// Related entities
	Room   *Room   `db:"-" json:"room,omitempty"`
	Tenant *Tenant `db:"-" json:"tenant,omitempty"`
}

// ToProto converts a Rental entity to a Rental proto message
func (r *Rental) ToProto() *base.Rental {
	if r == nil {
		return nil
	}

	rental := &base.Rental{
		Id:            r.ID,
		TenantId:      r.TenantID,
		RoomId:        int32(r.RoomID),
		StartDate:     timestamppb.New(r.StartDate),
		EndDate:       timestamppb.New(r.EndDate),
		Status:        string(r.Status),
		PaymentStatus: string(r.PaymentStatus),
		TotalAmount:   r.TotalAmount,
		Notes:         r.Notes,
		CreatedAt:     timestamppb.New(r.CreatedAt),
		UpdatedAt:     timestamppb.New(r.UpdatedAt),
	}

	// Add related entities if available
	if r.Room != nil {
		rental.Room = r.Room.ToProto()
	}
	if r.Tenant != nil {
		rental.Tenant = r.Tenant.ToProto()
	}

	return rental
}

// RentalList represents a list of Rental entities
type RentalList []*Rental

// ToProto converts a RentalList to a slice of proto Rental messages
func (rl RentalList) ToProto() []*base.Rental {
	if rl == nil {
		return nil
	}

	rentals := make([]*base.Rental, len(rl))
	for i, rental := range rl {
		rentals[i] = rental.ToProto()
	}

	return rentals
}

// RentalCreateParams holds parameters for creating a new rental
type RentalCreateParams struct {
	TenantID    string
	RoomID      int
	StartDate   time.Time
	EndDate     time.Time
	Notes       string
	TotalAmount float64
}

// RentalUpdateParams holds parameters for updating a rental
type RentalUpdateParams struct {
	Status        *RentalStatus  // Pointer to allow nil (no update)
	PaymentStatus *PaymentStatus // Pointer to allow nil (no update) 
	Notes         *string        // Pointer to allow nil (no update)
	StartDate     *time.Time     // Pointer to allow nil (no update)
	EndDate       *time.Time     // Pointer to allow nil (no update)
}
