package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Room represents a room in the system
type Room struct {
	ID               int            `db:"room_id" json:"room_id"` // This is likely the correct field name
	Name             string         `db:"name" json:"name"`
	ClassificationID int            `db:"classification_id" json:"classification_id"` // Added field
	Classification   string         `db:"classification" json:"classification"`       // perempuan, laki_laki, VIP, ruang_rapat
	RentalTypeID     int            `db:"rental_type_id" json:"rental_type_id"`       // Added field
	RentalType       string         `db:"rental_type" json:"rental_type"`             // harian, bulanan
	RateID           int            `db:"rate_id" json:"rate_id"`                     // Added field
	Rate             float64        `db:"rate" json:"rate"`
	Capacity         int            `db:"capacity" json:"capacity"`
	Description      string         `db:"description" json:"description"`
	CreatedAt        time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time      `db:"updated_at" json:"updated_at"`
	Amenities        []*RoomAmenity // Room amenities
	Images           []*RoomImage   // Room images

	// Add occupants field
	Occupants []*RoomOccupant `json:"occupants"`
}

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
		PaymentStatus: ro.PaymentStatus}
}

// RoomAmenity represents an amenity in a specific room - simplified structure
type RoomAmenity struct {
	RoomID            int       `db:"room_id"`
	Name              string    `db:"name"`
	CustomFeatureName string    `db:"custom_feature_name"` // Support custom amenities
	Description       string    `db:"description"`
	Quantity          int       `db:"quantity"`
	AddedAt           time.Time `db:"added_at"`
}

// ToProto converts a RoomAmenity entity to a RoomAmenity proto message
func (ra *RoomAmenity) ToProto() *base.RoomAmenity {
	if ra == nil {
		return nil
	}
	return &base.RoomAmenity{
		RoomId:            int32(ra.RoomID),
		Name:              ra.Name,
		CustomFeatureName: ra.CustomFeatureName,
		Description:       ra.Description,
		Quantity:          int32(ra.Quantity),
		IsCustom:          ra.CustomFeatureName != "", // Mark as custom if custom_feature_name is set
	}
}

// FromProtoInput populates a RoomAmenity entity from a RoomAmenityInput proto message
func (ra *RoomAmenity) FromProtoInput(proto *base.RoomAmenityInput, roomID int) {
	if proto == nil {
		return
	}
	ra.RoomID = roomID
	ra.Name = proto.Name
	ra.CustomFeatureName = proto.CustomFeatureName
	ra.Description = proto.Description
	ra.Quantity = int(proto.Quantity)
	ra.AddedAt = time.Now()
}

// RoomImage represents an image associated with a room
type RoomImage struct {
	ImageID     int       `db:"image_id" json:"image_id"`
	RoomID      int       `db:"room_id" json:"room_id"`
	ImageData   []byte    `db:"image_data" json:"-"` // Don't include in JSON by default
	ImageName   string    `db:"image_name" json:"image_name"`
	ContentType string    `db:"content_type" json:"content_type"`
	FileSize    int       `db:"file_size" json:"file_size"`
	IsPrimary   bool      `db:"is_primary" json:"is_primary"`
	UploadedAt  time.Time `db:"uploaded_at" json:"uploaded_at"`
}

// ToProto converts a RoomImage entity to a RoomImage proto message (without binary data)
func (ri *RoomImage) ToProto() *base.RoomImage {
	if ri == nil {
		return nil
	}
	return &base.RoomImage{
		ImageId:     int32(ri.ImageID),
		RoomId:      int32(ri.RoomID),
		ImageName:   ri.ImageName,
		ContentType: ri.ContentType,
		FileSize:    int32(ri.FileSize),
		IsPrimary:   ri.IsPrimary,
		UploadedAt:  timestamppb.New(ri.UploadedAt),
	}
}

// ToProtoWithData converts a RoomImage entity to a RoomImageResponse proto message (with binary data)
func (ri *RoomImage) ToProtoWithData() *base.GetRoomImageResponse {
	if ri == nil {
		return nil
	}
	return &base.GetRoomImageResponse{
		ImageId:     int32(ri.ImageID),
		RoomId:      int32(ri.RoomID),
		ImageData:   ri.ImageData,
		ImageName:   ri.ImageName,
		ContentType: ri.ContentType,
		FileSize:    int32(ri.FileSize),
		IsPrimary:   ri.IsPrimary,
		UploadedAt:  timestamppb.New(ri.UploadedAt),
	}
}

// ToProtoWithDataForListing converts a RoomImage entity to a RoomImageWithData proto message (with binary data for listing)
func (ri *RoomImage) ToProtoWithDataForListing() *base.RoomImageWithData {
	if ri == nil {
		return nil
	}
	return &base.RoomImageWithData{
		ImageId:     int32(ri.ImageID),
		RoomId:      int32(ri.RoomID),
		ImageData:   ri.ImageData,
		ImageName:   ri.ImageName,
		ContentType: ri.ContentType,
		FileSize:    int32(ri.FileSize),
		IsPrimary:   ri.IsPrimary,
		UploadedAt:  timestamppb.New(ri.UploadedAt),
	}
}

// FromProtoInput populates a RoomImage entity from a RoomImageInput proto message
func (ri *RoomImage) FromProtoInput(proto *base.RoomImageInput, roomID int) {
	if proto == nil {
		return
	}
	ri.RoomID = roomID
	ri.ImageData = proto.ImageData
	ri.ImageName = proto.ImageName
	ri.ContentType = proto.ContentType
	ri.FileSize = len(proto.ImageData)
	ri.IsPrimary = proto.IsPrimary
	ri.UploadedAt = time.Now()
}

// RoomClassification represents a classification of a room (e.g., perempuan, laki_laki, VIP, ruang_rapat)
type RoomClassification struct {
	ClassificationID int    `db:"classification_id"`
	Name             string `db:"name"`
}

// RoomRate represents a pricing configuration for rooms with specific classifications and rental types
type RoomRate struct {
	RateID           int                 `db:"rate_id"`
	ClassificationID int                 `db:"classification_id"`
	RentalTypeID     int                 `db:"rental_type_id"`
	Rate             float64             `db:"rate"`
	Classification   *RoomClassification `db:"-"` // Joined data
	RentalType       *RentalType         `db:"-"` // Joined data
}

// ToProto converts a RoomRate entity to a RoomRate proto message
func (rr *RoomRate) ToProto() *base.RoomRate {
	if rr == nil {
		return nil
	}

	return &base.RoomRate{
		RateId:           int32(rr.RateID),
		ClassificationId: int32(rr.ClassificationID),
		RentalTypeId:     int32(rr.RentalTypeID),
		Rate:             rr.Rate,
		Classification:   rr.Classification.ToProto(),
		RentalType:       rr.RentalType.ToProto(),
	}
}

// FromProto populates a RoomRate entity from a RoomRate proto message
func (rr *RoomRate) FromProto(proto *base.RoomRate) {
	if proto == nil {
		return
	}

	rr.RateID = int(proto.RateId)
	rr.ClassificationID = int(proto.ClassificationId)
	rr.RentalTypeID = int(proto.RentalTypeId)
	rr.Rate = proto.Rate

	if proto.Classification != nil && rr.Classification == nil {
		rr.Classification = &RoomClassification{}
		rr.Classification.FromProto(proto.Classification)
	}

	if proto.RentalType != nil && rr.RentalType == nil {
		rr.RentalType = &RentalType{}
		rr.RentalType.FromProto(proto.RentalType)
	}
}

// ToProto converts a RoomClassification entity to a RoomClassification proto message
func (rc *RoomClassification) ToProto() *base.RoomClassification {
	if rc == nil {
		return nil
	}

	return &base.RoomClassification{
		ClassificationId: int32(rc.ClassificationID),
		Name:             rc.Name,
	}
}

// FromProto populates a RoomClassification entity from a RoomClassification proto message
func (rc *RoomClassification) FromProto(proto *base.RoomClassification) {
	if proto == nil {
		return
	}

	rc.ClassificationID = int(proto.ClassificationId)
	rc.Name = proto.Name
}

// RentalType represents a rental type from rental_types table
type RentalType struct {
	RentalTypeID int    `db:"rental_type_id"`
	Name         string `db:"name"`
}

// ToProto converts a RentalType entity to a RentalType proto message
func (rt *RentalType) ToProto() *base.RentalType {
	if rt == nil {
		return nil
	}

	return &base.RentalType{
		RentalTypeId: int32(rt.RentalTypeID),
		Name:         rt.Name,
	}
}

// FromProto populates a RentalType entity from a RentalType proto message
func (rt *RentalType) FromProto(proto *base.RentalType) {
	if proto == nil {
		return
	}

	rt.RentalTypeID = int(proto.RentalTypeId)
	rt.Name = proto.Name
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
		UpdatedAt:   timestamppb.New(r.UpdatedAt)}
	// Add amenities if available
	if r.Amenities != nil {
		for _, amenity := range r.Amenities {
			protoAmenity := &base.RoomAmenity{
				RoomId:      int32(amenity.RoomID),
				Name:        amenity.Name,
				Description: amenity.Description,
				Quantity:    int32(amenity.Quantity),
			}

			protoRoom.Amenities = append(protoRoom.Amenities, protoAmenity)
		}
	}
	// Convert occupant entities to proto using RoomOccupant's ToProto method
	if len(r.Occupants) > 0 {
		protoOccupants := make([]*base.RoomOccupant, 0, len(r.Occupants))
		for _, occupant := range r.Occupants {
			protoOccupants = append(protoOccupants, occupant.ToProto())
		}
		protoRoom.Occupants = protoOccupants
	}

	// Convert room images to proto (without binary data for listing)
	if len(r.Images) > 0 {
		protoImages := make([]*base.RoomImage, 0, len(r.Images))
		for _, image := range r.Images {
			protoImages = append(protoImages, image.ToProto())
		}
		protoRoom.Images = protoImages
	}

	return protoRoom
}

// FromProto populates a Room entity from a Room proto message
func (r *Room) FromProto(proto *base.Room) {
	if proto == nil {
		return
	}

	r.ID = int(proto.RoomId)
	r.Name = proto.Name
	r.ClassificationID = int(proto.ClassificationId)
	r.RentalTypeID = int(proto.RentalTypeId)
	r.RateID = int(proto.RateId)
	r.Rate = proto.Rate
	r.Capacity = int(proto.Capacity)
	r.Description = proto.Description

	// Handle nested objects if available
	if proto.Classification != nil {
		r.Classification = proto.Classification.Name
	}

	if proto.RentalType != nil {
		r.RentalType = proto.RentalType.Name
	}

	if proto.CreatedAt != nil {
		r.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		r.UpdatedAt = proto.UpdatedAt.AsTime()
	}

	// Amenities are typically loaded from database, not from proto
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

// ToProto converts a RoomAvailability entity to a RoomAvailability proto message
// func (ra *RoomAvailability) ToProto() *base.RoomAvailability {
// 	if ra == nil {
// 		return nil
// 	}

// 	return &base.RoomAvailability{
// 		AvailabilityId: int32(ra.AvailabilityID),
// 		RoomId:         int32(ra.RoomID),
// 		Date:           timestamppb.New(ra.Date),
// 		IsAvailable:    ra.IsAvailable,
// 	}
// }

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

// RoomStats represents room statistics
type RoomStats struct {
	TotalRooms              int            `json:"total_rooms"`
	AvailableRooms          int            `json:"available_rooms"`
	OccupiedRooms           int            `json:"occupied_rooms"`
	MaintenanceRooms        int            `json:"maintenance_rooms"`
	ClassificationBreakdown map[string]int `json:"classification_breakdown"`
	RentalTypeBreakdown     map[string]int `json:"rental_type_breakdown"`
	OccupancyRate           float64        `json:"occupancy_rate"`
	AverageRate             float64        `json:"average_rate"`
}

// ToProto converts RoomStats entity to proto
func (rs *RoomStats) ToProto() *base.GetRoomStatsResponse {
	if rs == nil {
		return nil
	}

	return &base.GetRoomStatsResponse{
		TotalRooms:              int32(rs.TotalRooms),
		AvailableRooms:          int32(rs.AvailableRooms),
		OccupiedRooms:           int32(rs.OccupiedRooms),
		MaintenanceRooms:        int32(rs.MaintenanceRooms),
		ClassificationBreakdown: convertToInt32Map(rs.ClassificationBreakdown),
		RentalTypeBreakdown:     convertToInt32Map(rs.RentalTypeBreakdown),
		OccupancyRate:           rs.OccupancyRate,
		AverageRate:             rs.AverageRate,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room statistics retrieved successfully",
		},
	}
}

// Helper function to convert map[string]int to map[string]int32
func convertToInt32Map(input map[string]int) map[string]int32 {
	result := make(map[string]int32)
	for k, v := range input {
		result[k] = int32(v)
	}
	return result
}
