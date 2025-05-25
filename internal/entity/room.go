package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Room represents a room in the system
type Room struct {
	ID             int       `db:"room_id"`
	Name           string    `db:"name"`
	Classification string    `db:"classification"` // perempuan, laki_laki, VIP, ruang_rapat
	RentalType     string    `db:"rental_type"`    // harian, bulanan
	Rate           float64   `db:"rate"`
	Capacity       int       `db:"capacity"`
	Description    string    `db:"description"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

// ToProto converts a Room entity to a Room proto message
func (r *Room) ToProto() *base.Room {
	if r == nil {
		return nil
	}

	return &base.Room{
		RoomId:         int32(r.ID),
		Name:           r.Name,
		Classification: r.Classification,
		RentalType:     r.RentalType,
		Rate:           r.Rate,
		Capacity:       int32(r.Capacity),
		Description:    r.Description,
		CreatedAt:      timestamppb.New(r.CreatedAt),
		UpdatedAt:      timestamppb.New(r.UpdatedAt),
	}
}

// RoomList represents a list of rooms
type RoomList []*Room

// ToProto converts a RoomList to a slice of proto Room messages
func (rl RoomList) ToProto() []*base.Room {
	if rl == nil {
		return nil
	}

	rooms := make([]*base.Room, len(rl))
	for i, room := range rl {
		rooms[i] = room.ToProto()
	}

	return rooms
}

// RoomAvailability represents a room's availability on a specific date
type RoomAvailability struct {
	ID          int       `db:"availability_id"`
	RoomID      int       `db:"room_id"`
	Date        time.Time `db:"date"`
	IsAvailable bool      `db:"is_available"`
}

// ToProto converts a RoomAvailability entity to a RoomAvailability proto message
func (ra *RoomAvailability) ToProto() *base.RoomAvailability {
	if ra == nil {
		return nil
	}

	return &base.RoomAvailability{
		AvailabilityId: int32(ra.ID),
		RoomId:         int32(ra.RoomID),
		Date:           timestamppb.New(ra.Date),
		IsAvailable:    ra.IsAvailable,
	}
}

// RoomAvailabilityList represents a list of room availability entries
type RoomAvailabilityList []*RoomAvailability

// ToProto converts a RoomAvailabilityList to a slice of proto RoomAvailability messages
func (ral RoomAvailabilityList) ToProto() []*base.RoomAvailability {
	if ral == nil {
		return nil
	}

	availabilities := make([]*base.RoomAvailability, len(ral))
	for i, availability := range ral {
		availabilities[i] = availability.ToProto()
	}

	return availabilities
}
