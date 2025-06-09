package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// RoomOccupant represents an occupant of a room
type RoomOccupant struct {
	BookingID     int       `json:"booking_id"`
	TenantID      int       `json:"tenant_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Gender        string    `json:"gender"`
	CheckIn       time.Time `json:"check_in"`
	CheckOut      time.Time `json:"check_out"`
	Status        string    `json:"status"`
	PaymentStatus string    `json:"payment_status"` // "unpaid", "partially_paid", "paid"
}

// ToProto converts a RoomOccupant entity to a RoomOccupant proto message
func (ro *RoomOccupant) ToProto() *base.RoomOccupant {
	if ro == nil {
		return nil
	}

	return &base.RoomOccupant{
		BookingId:     int32(ro.BookingID),
		TenantId:      int32(ro.TenantID),
		Name:          ro.Name,
		Email:         ro.Email,
		Gender:        ro.Gender,
		CheckIn:       timestamppb.New(ro.CheckIn),
		CheckOut:      timestamppb.New(ro.CheckOut),
		Status:        ro.Status,
		PaymentStatus: ro.PaymentStatus,
	}
}

// FromProto populates a RoomOccupant entity from a RoomOccupant proto message
func (ro *RoomOccupant) FromProto(proto *base.RoomOccupant) {
	if proto == nil {
		return
	}

	ro.BookingID = int(proto.BookingId)
	ro.TenantID = int(proto.TenantId)
	ro.Name = proto.Name
	ro.Email = proto.Email
	ro.Gender = proto.Gender
	ro.Status = proto.Status
	ro.PaymentStatus = proto.PaymentStatus

	if proto.CheckIn != nil {
		ro.CheckIn = proto.CheckIn.AsTime()
	}

	if proto.CheckOut != nil {
		ro.CheckOut = proto.CheckOut.AsTime()
	}
}

// RoomOccupantList represents a list of room occupants
type RoomOccupantList []*RoomOccupant

// ToProto converts a RoomOccupantList to a slice of proto RoomOccupant messages
func (rol RoomOccupantList) ToProto() []*base.RoomOccupant {
	if rol == nil {
		return nil
	}

	occupants := make([]*base.RoomOccupant, len(rol))
	for i, occupant := range rol {
		occupants[i] = occupant.ToProto()
	}

	return occupants
}
