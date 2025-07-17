package entity

import (
	"database/sql"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Room represents a room in the system - Enhanced with Building and Floor Support
type Room struct {
	ID               int    `db:"room_id" json:"room_id"`
	Name             string `db:"name" json:"name"`
	ClassificationID int    `db:"classification_id" json:"classification_id"`
	Classification   string `db:"classification" json:"classification"` // perempuan, laki_laki, VIP, ruang_rapat
	// Removed RentalTypeID, RateID, Rate - now dynamic based on tenant type

	// Building and Floor Information
	BuildingID   *int   `db:"building_id" json:"building_id,omitempty"`
	FloorID      *int   `db:"floor_id" json:"floor_id,omitempty"`
	RoomNumber   string `db:"room_number" json:"room_number"`
	FullRoomCode string `db:"full_room_code" json:"full_room_code"`
	FloorNumber  *int   `db:"floor_number" json:"floor_number,omitempty"`

	// Building and Floor Details (joined)
	BuildingCode   string `db:"building_code" json:"building_code,omitempty"`
	BuildingName   string `db:"building_name" json:"building_name,omitempty"`
	BuildingGender string `db:"building_gender" json:"building_gender,omitempty"`
	FloorName      string `db:"floor_name" json:"floor_name,omitempty"`

	Capacity    int       `db:"capacity" json:"capacity"`
	Description string    `db:"description" json:"description"`
	IsAvailable bool      `db:"is_available" json:"is_available"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	Amenities   []*RoomAmenity
	Images      []*RoomImage
	Occupants   []*RoomOccupant `json:"occupants"`
}

// Building represents a building in the rusunawa complex
type Building struct {
	ID          int            `db:"building_id" json:"building_id"`
	Code        string         `db:"building_code" json:"building_code"`
	Name        string         `db:"building_name" json:"building_name"`
	GenderType  string         `db:"gender_type" json:"gender_type"`
	Address     sql.NullString `db:"address" json:"address"`
	Description sql.NullString `db:"description" json:"description"`
	TotalFloors int            `db:"total_floors" json:"total_floors"`
	IsActive    bool           `db:"is_active" json:"is_active"`
	CreatedAt   time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at" json:"updated_at"`

	// Related data
	Floors []*BuildingFloor `json:"floors,omitempty"`
	Rooms  []*Room          `json:"rooms,omitempty"`
}

// BuildingFloor represents a floor within a building
type BuildingFloor struct {
	ID          int            `db:"floor_id" json:"floor_id"`
	BuildingID  int            `db:"building_id" json:"building_id"`
	FloorNumber int            `db:"floor_number" json:"floor_number"`
	FloorName   sql.NullString `db:"floor_name" json:"floor_name"`
	Description sql.NullString `db:"description" json:"description"`
	TotalRooms  int            `db:"total_rooms" json:"total_rooms"`
	IsAvailable bool           `db:"is_available" json:"is_available"`
	CreatedAt   time.Time      `db:"created_at" json:"created_at"`

	// Related data
	Building *Building `json:"building,omitempty"`
	Rooms    []*Room   `json:"rooms,omitempty"`
}

// BuildingStats represents statistics for a building
type BuildingStats struct {
	Building       *Building `json:"building"`
	TotalRooms     int       `json:"total_rooms"`
	AvailableRooms int       `json:"available_rooms"`
	OccupiedRooms  int       `json:"occupied_rooms"`
	TotalCapacity  int       `json:"total_capacity"`
	FemaleRooms    int       `json:"female_rooms"`
	MaleRooms      int       `json:"male_rooms"`
	VIPRooms       int       `json:"vip_rooms"`
	MeetingRooms   int       `json:"meeting_rooms"`
}

// FloorStats represents statistics for a floor
type FloorStats struct {
	Floor          *BuildingFloor `json:"floor"`
	TotalRooms     int            `json:"total_rooms"`
	AvailableRooms int            `json:"available_rooms"`
	TotalCapacity  int            `json:"total_capacity"`
}

// BuildingFilter for filtering buildings
type BuildingFilter struct {
	GenderType string `json:"gender_type,omitempty"`
	IsActive   *bool  `json:"is_active,omitempty"`
}

// RoomSearchFilter for enhanced room filtering
type RoomSearchFilter struct {
	BuildingID     *int   `json:"building_id,omitempty"`
	BuildingCode   string `json:"building_code,omitempty"`
	FloorID        *int   `json:"floor_id,omitempty"`
	FloorNumber    *int   `json:"floor_number,omitempty"`
	Classification string `json:"classification,omitempty"`
	MinCapacity    int    `json:"min_capacity,omitempty"`
	MaxCapacity    int    `json:"max_capacity,omitempty"`
	IsAvailable    *bool  `json:"is_available,omitempty"`
	SearchQuery    string `json:"search_query,omitempty"` // Search in name, description, room_code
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

// ToProto converts a Room entity to a Room proto message - Enhanced with Building/Floor Support
func (r *Room) ToProto() *base.Room {
	if r == nil {
		return nil
	}

	protoRoom := &base.Room{
		RoomId:           int32(r.ID),
		Name:             r.Name,
		ClassificationId: int32(r.ClassificationID),

		// Building and Floor Information
		BuildingId:   int32(getIntValue(r.BuildingID)),
		FloorId:      int32(getIntValue(r.FloorID)),
		RoomNumber:   r.RoomNumber,
		FullRoomCode: r.FullRoomCode,
		FloorNumber:  int32(getIntValue(r.FloorNumber)),

		// Building and Floor Details
		BuildingCode:   r.BuildingCode,
		BuildingName:   r.BuildingName,
		BuildingGender: r.BuildingGender,
		FloorName:      r.FloorName,

		// Room Details
		Capacity:    int32(r.Capacity),
		Description: r.Description,
		IsAvailable: r.IsAvailable,
		CreatedAt:   timestamppb.New(r.CreatedAt),
		UpdatedAt:   timestamppb.New(r.UpdatedAt),
		Classification: &base.RoomClassification{
			ClassificationId: int32(r.ClassificationID),
			Name:             r.Classification,
		},
	}

	// Add amenities if available
	if r.Amenities != nil {
		protoRoom.Amenities = make([]*base.RoomAmenity, 0, len(r.Amenities))
		for _, amenity := range r.Amenities {
			protoRoom.Amenities = append(protoRoom.Amenities, amenity.ToProto())
		}
	}

	// Convert occupant entities to proto using RoomOccupant's ToProto method
	if len(r.Occupants) > 0 {
		protoRoom.Occupants = make([]*base.RoomOccupant, 0, len(r.Occupants))
		for _, occupant := range r.Occupants {
			protoRoom.Occupants = append(protoRoom.Occupants, occupant.ToProto())
		}
	}

	// Convert room images to proto (without binary data for listing)
	if len(r.Images) > 0 {
		protoRoom.Images = make([]*base.RoomImage, 0, len(r.Images))
		for _, image := range r.Images {
			protoRoom.Images = append(protoRoom.Images, image.ToProto())
		}
	}

	return protoRoom
}

// FromProto populates a Room entity from a Room proto message - Updated for Dynamic Rate System
func (r *Room) FromProto(proto *base.Room) {
	if proto == nil {
		return
	}

	r.ID = int(proto.RoomId)
	r.Name = proto.Name
	r.ClassificationID = int(proto.ClassificationId)
	// Removed static rate fields - dynamic rates calculated separately
	r.Capacity = int(proto.Capacity)
	r.Description = proto.Description
	r.IsAvailable = proto.IsAvailable

	// Handle nested objects if available
	if proto.Classification != nil {
		r.Classification = proto.Classification.Name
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

// ============================================================================
// DYNAMIC RATE SYSTEM ENTITIES - New Implementation
// ============================================================================

// TenantTypeRate represents the dynamic rate structure
type TenantTypeRate struct {
	RateID             int       `db:"rate_id" json:"rate_id"`
	TenantTypeID       int       `db:"tenant_type_id" json:"tenant_type_id"`
	TenantTypeName     string    `db:"tenant_type_name" json:"tenant_type_name"`
	ClassificationID   int       `db:"classification_id" json:"classification_id"`
	ClassificationName string    `db:"classification_name" json:"classification_name"`
	RentalTypeID       int       `db:"rental_type_id" json:"rental_type_id"`
	RentalTypeName     string    `db:"rental_type_name" json:"rental_type_name"`
	Rate               float64   `db:"rate" json:"rate"`
	IsActive           bool      `db:"is_active" json:"is_active"`
	CreatedAt          time.Time `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at" json:"updated_at"`
}

// ToProto converts TenantTypeRate to AvailableRate proto
func (ttr *TenantTypeRate) ToProto() *base.AvailableRate {
	if ttr == nil {
		return nil
	}
	return &base.AvailableRate{
		TenantTypeId:       int32(ttr.TenantTypeID),
		TenantTypeName:     ttr.TenantTypeName,
		ClassificationId:   int32(ttr.ClassificationID),
		ClassificationName: ttr.ClassificationName,
		RentalTypeId:       int32(ttr.RentalTypeID),
		RentalTypeName:     ttr.RentalTypeName,
		Rate:               ttr.Rate,
		IsActive:           ttr.IsActive,
	}
}

// DynamicRateRequest represents a request for dynamic rate calculation
type DynamicRateRequest struct {
	TenantID     int `json:"tenant_id"`
	RoomID       int `json:"room_id"`
	RentalTypeID int `json:"rental_type_id"`
}

// DynamicRateResponse represents the calculated dynamic rate
type DynamicRateResponse struct {
	Rate               float64 `json:"rate"`
	TenantType         string  `json:"tenant_type"`
	RoomClassification string  `json:"room_classification"`
	RentalType         string  `json:"rental_type"`
}

// ToProto converts DynamicRateResponse to GetDynamicRateResponse proto
func (drr *DynamicRateResponse) ToProto() *base.GetDynamicRateResponse {
	if drr == nil {
		return nil
	}
	return &base.GetDynamicRateResponse{
		Rate:               drr.Rate,
		TenantType:         drr.TenantType,
		RoomClassification: drr.RoomClassification,
		RentalType:         drr.RentalType,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Dynamic rate calculated successfully",
		},
	}
}

// ToAvailableRateProto converts DynamicRateResponse to AvailableRate proto
func (drr *DynamicRateResponse) ToAvailableRateProto() *base.AvailableRate {
	if drr == nil {
		return nil
	}
	return &base.AvailableRate{
		TenantTypeName:     drr.TenantType,
		ClassificationName: drr.RoomClassification,
		RentalTypeName:     drr.RentalType,
		Rate:               drr.Rate,
		IsActive:           true, // Dynamic rates are always active
		// Note: IDs would need to be fetched from database if needed for more detailed info
		TenantTypeId:     0, // Can be set later if needed
		ClassificationId: 0, // Can be set later if needed
		RentalTypeId:     0, // Can be set later if needed
	}
}

// BookingCostCalculation represents detailed booking cost breakdown
type BookingCostCalculation struct {
	TenantID       int       `json:"tenant_id"`
	RoomID         int       `json:"room_id"`
	RentalTypeID   int       `json:"rental_type_id"`
	CheckIn        time.Time `json:"check_in"`
	CheckOut       time.Time `json:"check_out"`
	BaseRate       float64   `json:"base_rate"`
	DurationCount  int       `json:"duration_count"`
	TotalAmount    float64   `json:"total_amount"`
	TenantType     string    `json:"tenant_type"`
	RoomName       string    `json:"room_name"`
	Classification string    `json:"classification"`
	RentalType     string    `json:"rental_type"`
}

// ToProto converts BookingCostCalculation to CalculateBookingCostResponse proto
func (bcc *BookingCostCalculation) ToProto() *base.CalculateBookingCostResponse {
	if bcc == nil {
		return nil
	}

	var calculationMethod string
	var dailyRate, monthlyRate float64
	var totalDays, totalMonths int32

	switch bcc.RentalType {
	case "harian":
		calculationMethod = "daily"
		dailyRate = bcc.BaseRate
		totalDays = int32(bcc.DurationCount)
	case "bulanan":
		calculationMethod = "monthly"
		monthlyRate = bcc.BaseRate
		totalMonths = int32(bcc.DurationCount)
	}

	return &base.CalculateBookingCostResponse{
		Breakdown: &base.BookingCostBreakdown{
			DailyRate:         dailyRate,
			MonthlyRate:       monthlyRate,
			TotalDays:         totalDays,
			TotalMonths:       totalMonths,
			Subtotal:          bcc.TotalAmount,
			TotalAmount:       bcc.TotalAmount,
			CalculationMethod: calculationMethod,
		},
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking cost calculated successfully",
		},
	}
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

// ============================================================================
// BUILDING AND FLOOR PROTOBUF CONVERSION METHODS
// ============================================================================

// ToProto converts Building entity to protobuf message
func (b *Building) ToProto() *base.Building {
	address := ""
	if b.Address.Valid {
		address = b.Address.String
	}

	description := ""
	if b.Description.Valid {
		description = b.Description.String
	}

	return &base.Building{
		BuildingId:   int32(b.ID),
		BuildingCode: b.Code,
		BuildingName: b.Name,
		GenderType:   b.GenderType,
		Address:      address,
		Description:  description,
		TotalFloors:  int32(b.TotalFloors),
		IsActive:     b.IsActive,
		CreatedAt:    timestamppb.New(b.CreatedAt),
		UpdatedAt:    timestamppb.New(b.UpdatedAt),
	}
}

// ToProto converts BuildingFloor entity to protobuf message
func (bf *BuildingFloor) ToProto() *base.BuildingFloor {
	floorName := ""
	if bf.FloorName.Valid {
		floorName = bf.FloorName.String
	}

	description := ""
	if bf.Description.Valid {
		description = bf.Description.String
	}

	return &base.BuildingFloor{
		FloorId:     int32(bf.ID),
		BuildingId:  int32(bf.BuildingID),
		FloorNumber: int32(bf.FloorNumber),
		FloorName:   floorName,
		Description: description,
		TotalRooms:  int32(bf.TotalRooms),
		IsAvailable: bf.IsAvailable,
		CreatedAt:   timestamppb.New(bf.CreatedAt),
	}
}

// ToProto converts BuildingStats entity to protobuf message
func (bs *BuildingStats) ToProto() *base.BuildingStats {
	return &base.BuildingStats{
		TotalRooms:     int32(bs.TotalRooms),
		AvailableRooms: int32(bs.AvailableRooms),
		OccupiedRooms:  int32(bs.OccupiedRooms),
		TotalCapacity:  int32(bs.TotalCapacity),
		FemaleRooms:    int32(bs.FemaleRooms),
		MaleRooms:      int32(bs.MaleRooms),
		VipRooms:       int32(bs.VIPRooms),
		MeetingRooms:   int32(bs.MeetingRooms),
	}
}

// ToProto converts FloorStats entity to protobuf message
func (fs *FloorStats) ToProto() *base.FloorStats {
	return &base.FloorStats{
		TotalRooms:     int32(fs.TotalRooms),
		AvailableRooms: int32(fs.AvailableRooms),
		TotalCapacity:  int32(fs.TotalCapacity),
	}
}

// Helper function to safely convert *int to int (returns 0 if nil)
func getIntValue(val *int) int {
	if val == nil {
		return 0
	}
	return *val
}
