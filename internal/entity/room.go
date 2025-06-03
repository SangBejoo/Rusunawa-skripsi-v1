package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Room represents a room in the system
type Room struct {
	ID               int            `db:"room_id"`
	Name             string         `db:"name"`
	ClassificationID int            `db:"classification_id"` // Added field
	Classification   string         `db:"classification"`    // perempuan, laki_laki, VIP, ruang_rapat
	RentalTypeID     int            `db:"rental_type_id"`    // Added field
	RentalType       string         `db:"rental_type"`       // harian, bulanan
	RateID           int            `db:"rate_id"`           // Added field
	Rate             float64        `db:"rate"`
	Capacity         int            `db:"capacity"`
	Description      string         `db:"description"`
	CreatedAt        time.Time      `db:"created_at"`
	UpdatedAt        time.Time      `db:"updated_at"`
	Amenities        []*RoomAmenity // Room amenities
}

// RoomFeature represents a feature that can be added to rooms
type RoomFeature struct {
	ID          int    `db:"feature_id"`
	Name        string `db:"name"`
	Description string `db:"description"`
}

// RoomAmenity represents a feature added to a specific room
type RoomAmenity struct {
	RoomID    int          `db:"room_id"`
	FeatureID int          `db:"feature_id"`
	Quantity  int          `db:"quantity"`
	Feature   *RoomFeature // The feature details
}

// ToProto converts a Room entity to a Room proto message
func (r *Room) ToProto() *base.Room {
	if r == nil {
		return nil
	}

	protoRoom := &base.Room{
		RoomId:           int32(r.ID),
		Name:             r.Name,
		ClassificationId: int32(r.ClassificationID),
		RentalTypeId:     int32(r.RentalTypeID),
		RateId:           int32(r.RateID),
		Classification: &base.RoomClassification{
			ClassificationId: int32(r.ClassificationID),
			Name:             r.Classification,
		},
		RentalType: &base.RentalType{
			RentalTypeId: int32(r.RentalTypeID),
			Name:         r.RentalType,
		},
		Rate:        r.Rate,
		Capacity:    int32(r.Capacity),
		Description: r.Description,
		CreatedAt:   timestamppb.New(r.CreatedAt),
		UpdatedAt:   timestamppb.New(r.UpdatedAt),
	}

	// Add amenities if available
	if r.Amenities != nil {
		for _, amenity := range r.Amenities {
			protoRoom.Amenities = append(protoRoom.Amenities, &base.RoomAmenity{
				RoomId:    int32(amenity.RoomID),
				FeatureId: int32(amenity.FeatureID),
				Quantity:  int32(amenity.Quantity),
				Feature: &base.RoomFeature{
					FeatureId:   int32(amenity.Feature.ID),
					Name:        amenity.Feature.Name,
					Description: amenity.Feature.Description,
				},
			})
		}
	}

	return protoRoom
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
