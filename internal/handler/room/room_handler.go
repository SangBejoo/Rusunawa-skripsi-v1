package room

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// GetRoom retrieves a room by ID
// Update GetRoom to include the required includeOccupants parameter
func (h *roomHandler) GetRoom(ctx context.Context, req *base.GetRoomRequest) (*base.GetRoomResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoom", "handler")
	defer span.End()

	// Convert proto int32 to int
	roomID := int(req.RoomId)
	// Get room with details including occupants
	room, err := h.roomUsecase.GetRoom(ctx, roomID, true) // true to include occupants
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Room not found: %v", err)
	}

	// DEBUG: Check amenities before ToProto conversion
	fmt.Printf("DEBUG GetRoom - Room %d has %d amenities\n", roomID, len(room.Amenities))
	for i, amenity := range room.Amenities {
		fmt.Printf("DEBUG GetRoom - Amenity %d: Name='%s', CustomFeatureName='%s'\n",
			i, amenity.Name, amenity.CustomFeatureName)
	}

	return &base.GetRoomResponse{
		Room: room.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room retrieved successfully",
		},
	}, nil
}

// GetRooms retrieves a list of rooms with pagination and filtering
func (h *roomHandler) GetRooms(ctx context.Context, req *base.GetRoomsRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRooms", "handler")
	defer span.End()

	// Set default pagination values if not provided
	page := 1
	limit := 10

	if req.Page > 0 {
		page = int(req.Page)
	}

	if req.Limit > 0 && req.Limit <= 100 {
		limit = int(req.Limit)
	}

	// Use optional filters (empty string means no filter)
	// Prepare parameters for usecase
	params := &entity.RoomQueryParams{
		Classification: req.Classification,
		RentalType:     req.RentalType,
		Page:           page,
		Limit:          limit,
	}

	// Also include occupants in the room list
	includeOccupants := true
	params.IncludeOccupants = &includeOccupants

	// Get rooms with all details including occupants
	rooms, total, err := h.roomUsecase.GetRooms(ctx, params)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve rooms: %v", err)
	}

	// Convert room entities to proto
	protoRooms := make([]*base.Room, len(rooms))
	for i, room := range rooms {
		protoRooms[i] = room.ToProto()
	}

	return &base.GetRoomsResponse{
		Rooms:      protoRooms,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms retrieved successfully",
		},
	}, nil
}

// GetRoomsByGender retrieves rooms filtered by gender
func (h *roomHandler) GetRoomsByGender(ctx context.Context, req *base.GetRoomsByGenderRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomsByGender", "handler")
	defer span.End()

	if req.Gender == "" {
		return nil, status.Error(codes.InvalidArgument, "gender is required")
	}

	// Parse request params into query params
	params := &entity.RoomQueryParams{
		Page:   int(req.Page),
		Limit:  int(req.Limit),
		Gender: req.Gender,
	}

	// Get rooms by gender
	rooms, total, err := h.roomUsecase.GetRooms(ctx, params)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve rooms: %v", err)
	}

	// Convert room entities to proto
	protoRooms := make([]*base.Room, len(rooms))
	for i, room := range rooms {
		protoRooms[i] = room.ToProto()
	}

	return &base.GetRoomsResponse{
		Rooms:      protoRooms,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms retrieved successfully",
		},
	}, nil
}

// Added missing method to align with proto definition
func (h *roomHandler) GetRoomsByStudentType(ctx context.Context, req *base.GetRoomsByStudentTypeRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomsByStudentType", "handler")
	defer span.End()

	rooms, total, err := h.roomUsecase.GetRoomsByStudentType(
		ctx,
		req.TenantType,
		req.RentalType,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve rooms: %v", err)
	}

	roomsList := entity.RoomList(rooms)

	return &base.GetRoomsResponse{
		Rooms:      roomsList.ToProto(),
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms retrieved successfully",
		},
	}, nil
}

// Added missing method to align with proto definition
func (h *roomHandler) GetRoomRates(ctx context.Context, req *base.GetRoomRatesRequest) (*base.GetRoomRatesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomRates", "handler")
	defer span.End()

	// Pass the correct types to usecase - make sure to convert from int32 to int
	rates, err := h.roomUsecase.GetRoomRates(
		ctx,
		int(req.ClassificationId),
		int(req.RentalTypeId),
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve room rates: %v", err)
	}

	// Convert entity rates to proto rates
	var protoRates []*base.RoomRate
	for _, rate := range rates {
		protoRates = append(protoRates, rate.ToProto())
	}

	return &base.GetRoomRatesResponse{
		Rates: protoRates,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room rates retrieved successfully",
		},
	}, nil
}

// CreateRoom creates a new room
func (h *roomHandler) CreateRoom(ctx context.Context, req *base.CreateRoomRequest) (*base.CreateRoomResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateRoom", "handler")
	defer span.End()

	// ALWAYS ensure capacity has a valid value for all room types
	if req.Capacity == 0 {
		if req.ClassificationId == 4 {
			req.Capacity = 4 // Default capacity for ruang_rapat (meeting rooms)
		} else {
			req.Capacity = 2 // Default capacity for other room types
		}
	}

	// Validate capacity (1-4 people per room)
	if req.Capacity < 1 || req.Capacity > 4 {
		return nil, status.Errorf(codes.InvalidArgument, "Room capacity must be between 1 and 4 people")
	}

	// Convert amenities from proto to domain entities
	var amenities []*entity.RoomAmenity
	if len(req.Amenities) > 0 {
		amenities = make([]*entity.RoomAmenity, len(req.Amenities))
		for i, a := range req.Amenities {
			amenity := &entity.RoomAmenity{
				Quantity: int(a.Quantity),
			} // Handle custom vs predefined amenities
			if a.CustomFeatureName != "" {
				// For custom amenities, use custom_feature_name and custom_description
				amenity.CustomFeatureName = a.CustomFeatureName
				amenity.Name = a.Name // Keep the original name for reference
				if a.CustomDescription != "" {
					amenity.Description = a.CustomDescription
				} else {
					amenity.Description = a.Description
				}
			} else {
				// For predefined amenities, use name and description
				amenity.Name = a.Name
				amenity.Description = a.Description
			}

			amenities[i] = amenity
		}
	}

	// Convert images from proto to domain entities
	var images []*entity.RoomImage
	if len(req.Images) > 0 {
		images = make([]*entity.RoomImage, len(req.Images))
		for i, img := range req.Images {
			images[i] = &entity.RoomImage{
				ImageData:   img.ImageData,
				ImageName:   img.ImageName,
				ContentType: img.ContentType,
				IsPrimary:   img.IsPrimary,
			}
		}
	}
	room, err := h.roomUsecase.CreateRoom(
		ctx,
		req.Name,
		int(req.ClassificationId),
		1, // Default to daily rental (rental_type_id = 1)
		int(req.Capacity),
		req.Description,
		int(req.BuildingId), // Add building_id parameter
		int(req.FloorId),    // Add floor_id parameter
		req.RoomNumber,      // Add room_number parameter
		amenities,           // Pass amenities to the usecase
		images,              // Pass images to the usecase
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to create room: %v", err)
	}

	return &base.CreateRoomResponse{
		Room: room.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room created successfully",
		},
	}, nil
}

// UpdateRoom updates room information
func (h *roomHandler) UpdateRoom(ctx context.Context, req *base.UpdateRoomRequest) (*base.UpdateRoomResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateRoom", "handler")
	defer span.End()

	// Validate capacity (1-4 people per room)
	if req.Capacity < 1 || req.Capacity > 4 {
		return nil, status.Errorf(codes.InvalidArgument, "Room capacity must be between 1 and 4 people")
	}
	// Convert amenities from proto to domain entities
	var amenities []*entity.RoomAmenity
	if len(req.Amenities) > 0 {
		amenities = make([]*entity.RoomAmenity, len(req.Amenities))
		for i, a := range req.Amenities {
			amenities[i] = &entity.RoomAmenity{
				Name:              a.Name,
				CustomFeatureName: a.CustomFeatureName,
				Description:       a.Description,
				Quantity:          int(a.Quantity),
			}
		}
	}

	// Parse building_id and floor_id from the request
	var buildingID, floorID *int
	if req.BuildingId > 0 {
		buildingIDVal := int(req.BuildingId)
		buildingID = &buildingIDVal
	}
	if req.FloorId > 0 {
		floorIDVal := int(req.FloorId)
		floorID = &floorIDVal
	}

	room, err := h.roomUsecase.UpdateRoomWithLocation(
		ctx,
		int(req.RoomId),
		req.Name,
		int(req.ClassificationId),
		1, // Default to daily rental (rental_type_id = 1)
		int(req.Capacity),
		req.Description,
		buildingID,
		floorID,
		req.RoomNumber,
		amenities, // Pass amenities to the usecase
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update room: %v", err)
	}

	return &base.UpdateRoomResponse{
		Room: room.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room updated successfully",
		},
	}, nil
}

// GetRoomAvailability retrieves room availability for a date range
func (h *roomHandler) GetRoomAvailability(ctx context.Context, req *base.GetRoomAvailabilityRequest) (*base.GetRoomAvailabilityResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomAvailability", "handler")
	defer span.End()

	// Convert proto timestamps to Go time.Time
	var startDate, endDate time.Time
	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	}
	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	}

	availability, err := h.roomUsecase.GetRoomAvailability(ctx, int(req.RoomId), startDate, endDate)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to get room availability: %v", err)
	}

	availabilityList := entity.RoomAvailabilityList(availability)

	return &base.GetRoomAvailabilityResponse{
		Availability: availabilityList.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room availability retrieved successfully",
		},
	}, nil
}

// UpdateRoomAvailability updates room availability for a specific date
func (h *roomHandler) UpdateRoomAvailability(ctx context.Context, req *base.UpdateRoomAvailabilityRequest) (*base.UpdateRoomAvailabilityResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateRoomAvailability", "handler")
	defer span.End()

	// Convert proto timestamp to Go time.Time
	var date time.Time
	if req.Date != nil {
		date = req.Date.AsTime()
	} else {
		return nil, status.Errorf(codes.InvalidArgument, "Date is required")
	}

	availability, err := h.roomUsecase.UpdateRoomAvailability(ctx, int(req.RoomId), date, req.IsAvailable)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update room availability: %v", err)
	}

	return &base.UpdateRoomAvailabilityResponse{
		Availability: availability.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room availability updated successfully",
		},
	}, nil
}

// GetRoomAmenities retrieves amenities for a room
func (h *roomHandler) GetRoomAmenities(ctx context.Context, req *base.GetRoomAmenitiesRequest) (*base.GetRoomAmenitiesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomAmenities", "handler")
	defer span.End()

	amenities, err := h.roomUsecase.GetRoomAmenities(ctx, int(req.RoomId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get room amenities: %v", err)
	}
	// Properly convert entity amenities to proto amenities
	var protoAmenities []*base.RoomAmenity
	for _, amenity := range amenities {
		protoAmenities = append(protoAmenities, amenity.ToProto())
	}

	return &base.GetRoomAmenitiesResponse{
		Amenities: protoAmenities,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room amenities retrieved successfully",
		},
	}, nil
}

// AddRoomAmenities adds amenities to a room
func (h *roomHandler) AddRoomAmenities(ctx context.Context, req *base.AddRoomAmenitiesRequest) (*base.AddRoomAmenitiesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.AddRoomAmenities", "handler")
	defer span.End()

	var amenities []*entity.RoomAmenity
	for _, a := range req.Amenities {
		amenities = append(amenities, &entity.RoomAmenity{
			RoomID:            int(req.RoomId),
			Name:              a.Name,
			CustomFeatureName: a.CustomFeatureName,
			Description:       a.Description,
			Quantity:          int(a.Quantity),
		})
	}

	_, err := h.roomUsecase.AddRoomAmenities(ctx, int(req.RoomId), amenities)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to add room amenities: %v", err)
	}

	// Get updated room with new amenities - add the missing 'includeOccupants' parameter
	room, err := h.roomUsecase.GetRoom(ctx, int(req.RoomId), false)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve updated room: %v", err)
	}

	return &base.AddRoomAmenitiesResponse{
		Room: room.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room amenities added successfully",
		},
	}, nil
}

// UpdateRoomAmenity updates an amenity for a room
func (h *roomHandler) UpdateRoomAmenity(ctx context.Context, req *base.UpdateRoomAmenityRequest) (*base.UpdateRoomAmenityResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateRoomAmenity", "handler")
	defer span.End()

	updatedAmenity, err := h.roomUsecase.UpdateRoomAmenity(ctx, int(req.RoomId), req.AmenityName, int(req.Quantity))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update room amenity: %v", err)
	}
	return &base.UpdateRoomAmenityResponse{
		Amenity: updatedAmenity.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Amenity updated successfully",
		},
	}, nil
}

// RemoveRoomAmenity removes an amenity from a room
func (h *roomHandler) RemoveRoomAmenity(ctx context.Context, req *base.RemoveRoomAmenityRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.RemoveRoomAmenity", "handler")
	defer span.End()

	err := h.roomUsecase.RemoveRoomAmenity(ctx, int(req.RoomId), req.AmenityName)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to remove room amenity: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room amenity removed successfully"}, nil
}

// Comment out or remove GetRoomFeatures method
/*
func (h *roomHandler) GetRoomFeatures(ctx context.Context, req *base.GetRoomFeaturesRequest) (*base.GetRoomFeaturesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomFeatures", "handler")
	defer span.End()

	features, err := h.roomUsecase.GetRoomFeatures(ctx, int(req.RoomId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get room features: %v", err)
	}

	var protoFeatures []*base.RoomFeature
	for _, feature := range features {
		protoFeatures = append(protoFeatures, &base.RoomFeature{
			FeatureId:   int32(feature.ID),
			Name:        feature.Name,
			Description: feature.Description,
		})
	}

	return &base.GetRoomFeaturesResponse{
		Features: protoFeatures,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room features retrieved successfully",
		},
	}, nil
}
*/

// Comment out or remove GetRoomClassificationName method
/*
func (h *roomHandler) GetRoomClassificationName(ctx context.Context, req *base.GetRoomClassificationNameRequest) (*base.GetRoomClassificationNameResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomClassificationName", "handler")
	defer span.End()

	classification, err := h.roomUsecase.GetRoomClassificationName(ctx, int(req.ClassificationId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Room classification not found: %v", err)
	}

	return &base.GetRoomClassificationNameResponse{
		Name: classification.Name,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room classification name retrieved successfully",
		},
	}, nil
}
*/

// Comment out or remove GetRentalTypeName method
/*
func (h *roomHandler) GetRentalTypeName(ctx context.Context, req *base.GetRentalTypeNameRequest) (*base.GetRentalTypeNameResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRentalTypeName", "handler")
	defer span.End()

	rentalType, err := h.roomUsecase.GetRentalTypeName(ctx, int(req.RentalTypeId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Rental type not found: %v", err)
	}

	return &base.GetRentalTypeNameResponse{
		Name: rentalType.Name,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rental type name retrieved successfully",
		},
	}, nil
}
*/

// Comment out or remove GetRoomFeatureName method
/*
func (h *roomHandler) GetRoomFeatureName(ctx context.Context, req *base.GetRoomFeatureNameRequest) (*base.GetRoomFeatureNameResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomFeatureName", "handler")
	defer span.End()

	feature, err := h.roomUsecase.GetRoomFeatureName(ctx, int(req.FeatureId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Room feature not found: %v", err)
	}

	return &base.GetRoomFeatureNameResponse{
		Name: feature.Name,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room feature name retrieved successfully",
		},
	}, nil
}
*/

// GetRoomStats retrieves comprehensive room statistics
func (h *roomHandler) GetRoomStats(ctx context.Context, req *emptypb.Empty) (*base.GetRoomStatsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomStats", "handler")
	defer span.End()

	stats, err := h.roomUsecase.GetRoomStats(ctx)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get room statistics: %v", err)
	}

	statsProto := stats.ToProto()

	return &base.GetRoomStatsResponse{
		TotalRooms:              statsProto.TotalRooms,
		AvailableRooms:          statsProto.AvailableRooms,
		OccupiedRooms:           statsProto.OccupiedRooms,
		MaintenanceRooms:        statsProto.MaintenanceRooms,
		ClassificationBreakdown: statsProto.ClassificationBreakdown,
		RentalTypeBreakdown:     statsProto.RentalTypeBreakdown,
		OccupancyRate:           statsProto.OccupancyRate,
		AverageRate:             statsProto.AverageRate,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room statistics retrieved successfully",
		},
	}, nil
}

// ============================================================================
// ROOM IMAGE HANDLERS
// ============================================================================

// GetRoomImages retrieves all images for a room
func (h *roomHandler) GetRoomImages(ctx context.Context, req *base.GetRoomImagesRequest) (*base.GetRoomImagesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomImages", "handler")
	defer span.End()

	images, err := h.roomUsecase.GetRoomImages(ctx, int(req.RoomId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get room images: %v", err)
	}

	// Convert to proto with image data for preview
	protoImages := make([]*base.RoomImageWithData, len(images))
	for i, img := range images {
		protoImages[i] = img.ToProtoWithDataForListing()
	}

	return &base.GetRoomImagesResponse{
		Images: protoImages,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room images retrieved successfully",
		},
	}, nil
}

// GetRoomImage retrieves a single room image with binary data
func (h *roomHandler) GetRoomImage(ctx context.Context, req *base.GetRoomImageRequest) (*base.GetRoomImageResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomImage", "handler")
	defer span.End()

	image, err := h.roomUsecase.GetRoomImage(ctx, int(req.ImageId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get room image: %v", err)
	}

	response := image.ToProtoWithData()
	response.Status = &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room image retrieved successfully",
	}

	return response, nil
}

// AddRoomImage adds a new image to a room
func (h *roomHandler) AddRoomImage(ctx context.Context, req *base.AddRoomImageRequest) (*base.AddRoomImageResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.AddRoomImage", "handler")
	defer span.End()

	if req.Image == nil {
		return nil, status.Errorf(codes.InvalidArgument, "Image data is required")
	}

	image, err := h.roomUsecase.AddRoomImage(
		ctx,
		int(req.RoomId),
		req.Image.ImageData,
		req.Image.ImageName,
		req.Image.ContentType,
		req.Image.IsPrimary,
	)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to add room image: %v", err)
	}

	return &base.AddRoomImageResponse{
		Image: image.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room image added successfully",
		},
	}, nil
}

// DeleteRoomImage deletes a room image
func (h *roomHandler) DeleteRoomImage(ctx context.Context, req *base.DeleteRoomImageRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteRoomImage", "handler")
	defer span.End()

	err := h.roomUsecase.DeleteRoomImage(ctx, int(req.ImageId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to delete room image: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room image deleted successfully",
	}, nil
}

// SetPrimaryRoomImage sets an image as the primary image for a room
func (h *roomHandler) SetPrimaryRoomImage(ctx context.Context, req *base.SetPrimaryRoomImageRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.SetPrimaryRoomImage", "handler")
	defer span.End()

	err := h.roomUsecase.SetPrimaryRoomImage(ctx, int(req.ImageId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to set primary room image: %v", err)
	}
	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Primary room image set successfully",
	}, nil
}

// ============================================================================
// DYNAMIC RATE SYSTEM HANDLER METHODS - New Implementation
// ============================================================================

// GetDynamicRate calculates rate based on tenant type, room classification, and rental type
func (h *roomHandler) GetDynamicRate(ctx context.Context, req *base.GetDynamicRateRequest) (*base.GetDynamicRateResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetDynamicRate", "handler")
	defer span.End()

	// Validate request
	if req.TenantId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid tenant ID")
	}
	if req.RoomId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid room ID")
	}
	if req.RentalTypeId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid rental type ID")
	}

	// Get dynamic rate from usecase
	dynamicRate, err := h.roomUsecase.GetDynamicRate(ctx, int(req.TenantId), int(req.RoomId), int(req.RentalTypeId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get dynamic rate: %v", err)
	}

	return dynamicRate.ToProto(), nil
}

// GetAvailableRates gets all available rates for a specific tenant type
func (h *roomHandler) GetAvailableRates(ctx context.Context, req *base.GetAvailableRatesRequest) (*base.GetAvailableRatesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetAvailableRates", "handler")
	defer span.End()

	// Validate request
	if req.TenantId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid tenant ID")
	}

	// Get available rates from usecase
	rates, err := h.roomUsecase.GetAvailableRatesForTenant(ctx, int(req.TenantId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to get available rates: %v", err)
	} // Convert to proto using the new method
	protoRates := make([]*base.AvailableRate, 0, len(rates))
	for _, rate := range rates {
		protoRates = append(protoRates, rate.ToAvailableRateProto())
	}

	return &base.GetAvailableRatesResponse{
		Rates: protoRates,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Available rates retrieved successfully",
		},
	}, nil
}

// CalculateBookingCost calculates total booking cost with detailed breakdown
func (h *roomHandler) CalculateBookingCost(ctx context.Context, req *base.CalculateBookingCostRequest) (*base.CalculateBookingCostResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CalculateBookingCost", "handler")
	defer span.End()

	// Validate request
	if req.TenantId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid tenant ID")
	}
	if req.RoomId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid room ID")
	}
	if req.RentalTypeId <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid rental type ID")
	}
	if req.CheckInDate == "" || req.CheckOutDate == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Check-in and check-out dates are required")
	}

	// Parse date strings to time.Time (YYYY-MM-DD format)
	checkIn, err := time.Parse("2006-01-02", req.CheckInDate)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid check-in date format (expected YYYY-MM-DD): %v", err)
	}

	checkOut, err := time.Parse("2006-01-02", req.CheckOutDate)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid check-out date format (expected YYYY-MM-DD): %v", err)
	}

	// Validate dates
	if checkOut.Before(checkIn) || checkOut.Equal(checkIn) {
		return nil, status.Errorf(codes.InvalidArgument, "Check-out date must be after check-in date")
	}

	// Calculate booking cost from usecase
	calculation, err := h.roomUsecase.CalculateBookingCost(ctx, int(req.TenantId), int(req.RoomId), int(req.RentalTypeId), checkIn, checkOut)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to calculate booking cost: %v", err)
	}

	return calculation.ToProto(), nil
}

// DeleteRoom deletes a room
func (h *roomHandler) DeleteRoom(ctx context.Context, req *base.DeleteRoomRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteRoom", "handler")
	defer span.End()

	roomID := int(req.RoomId)
	if roomID <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid room ID")
	}

	err := h.roomUsecase.DeleteRoom(ctx, roomID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		errMsg := err.Error()

		// Check for specific error types
		if errMsg == "room not found" {
			return nil, status.Errorf(codes.NotFound, "Room not found")
		}

		// Check if it's a validation error (room has tenants or bookings)
		if strings.Contains(errMsg, "cannot delete room") ||
			strings.Contains(errMsg, "active tenant") ||
			strings.Contains(errMsg, "referenced in bookings") {
			return nil, status.Errorf(codes.FailedPrecondition, "%s", errMsg)
		}

		return nil, status.Errorf(codes.Internal, "Failed to delete room: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: fmt.Sprintf("Room %d deleted successfully", roomID),
	}, nil
}

// ============================================================================
// ENHANCED ROOM SEARCH HANDLERS
// ============================================================================

// SearchRooms searches rooms with advanced filtering
func (h *roomHandler) SearchRooms(ctx context.Context, req *base.SearchRoomsRequest) (*base.SearchRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.SearchRooms", "handler")
	defer span.End()

	// Set default pagination
	page := 1
	limit := 20
	sortBy := "created_at"
	sortOrder := "desc"

	if req.Page > 0 {
		page = int(req.Page)
	}
	if req.Limit > 0 && req.Limit <= 100 {
		limit = int(req.Limit)
	}
	if req.SortBy != "" {
		sortBy = req.SortBy
	}
	if req.SortOrder != "" {
		sortOrder = req.SortOrder
	}

	// Convert filter from proto to entity
	filter := &entity.RoomSearchFilter{}
	if req.Filter != nil {
		filter.Classification = req.Filter.Classification

		// Convert int32 to *int for building and floor IDs
		if req.Filter.BuildingId > 0 {
			buildingID := int(req.Filter.BuildingId)
			filter.BuildingID = &buildingID
		}
		if req.Filter.FloorId > 0 {
			floorID := int(req.Filter.FloorId)
			filter.FloorID = &floorID
		}

		filter.MinCapacity = int(req.Filter.MinCapacity)
		filter.MaxCapacity = int(req.Filter.MaxCapacity)

		// Convert bool to *bool for availability
		if req.Filter.IsAvailable {
			isAvailable := req.Filter.IsAvailable
			filter.IsAvailable = &isAvailable
		}

		filter.SearchQuery = req.Filter.SearchQuery
	}

	rooms, total, err := h.roomUsecase.SearchRooms(ctx, filter, page, limit, sortBy, sortOrder)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to search rooms: %v", err)
	}

	protoRooms := make([]*base.Room, len(rooms))
	for i, room := range rooms {
		protoRooms[i] = room.ToProto()
	}

	return &base.SearchRoomsResponse{
		Rooms:      protoRooms,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms search completed successfully",
		},
	}, nil
}

// GetRoomsByBuilding retrieves rooms for a specific building
func (h *roomHandler) GetRoomsByBuilding(ctx context.Context, req *base.GetRoomsByBuildingRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomsByBuilding", "handler")
	defer span.End()

	buildingID := int(req.BuildingId)
	if buildingID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID must be positive")
	}

	// Set default pagination
	page := 1
	limit := 20

	if req.Page > 0 {
		page = int(req.Page)
	}
	if req.Limit > 0 && req.Limit <= 100 {
		limit = int(req.Limit)
	}

	var isAvailable *bool
	if req.IsAvailable {
		available := req.IsAvailable
		isAvailable = &available
	}

	rooms, total, err := h.roomUsecase.GetRoomsByBuilding(ctx, buildingID, req.Classification, isAvailable, page, limit)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve rooms by building: %v", err)
	}

	protoRooms := make([]*base.Room, len(rooms))
	for i, room := range rooms {
		protoRooms[i] = room.ToProto()
	}

	return &base.GetRoomsResponse{
		Rooms:      protoRooms,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms retrieved by building successfully",
		},
	}, nil
}

// ============================================================================
// BUILDING MANAGEMENT HANDLERS
// ============================================================================

// GetBuildings retrieves all buildings with optional filters
func (h *roomHandler) GetBuildings(ctx context.Context, req *base.GetBuildingsRequest) (*base.GetBuildingsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetBuildings", "handler")
	defer span.End()

	page := 1
	limit := 20

	if req.Page > 0 {
		page = int(req.Page)
	}
	if req.Limit > 0 && req.Limit <= 100 {
		limit = int(req.Limit)
	}

	var isActive *bool
	if req.IsActive {
		isActive = &req.IsActive
	}

	buildings, total, err := h.roomUsecase.GetBuildings(ctx, req.GenderType, isActive, page, limit)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve buildings: %v", err)
	}

	protoBuildings := make([]*base.Building, len(buildings))
	for i, building := range buildings {
		protoBuildings[i] = building.ToProto()
	}

	return &base.GetBuildingsResponse{
		Buildings:  protoBuildings,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Buildings retrieved successfully",
		},
	}, nil
}

// GetBuilding retrieves a building by ID
func (h *roomHandler) GetBuilding(ctx context.Context, req *base.GetBuildingRequest) (*base.GetBuildingResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetBuilding", "handler")
	defer span.End()

	if req.BuildingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID is required")
	}

	building, err := h.roomUsecase.GetBuildingByID(ctx, int(req.BuildingId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Building not found: %v", err)
	}

	return &base.GetBuildingResponse{
		Building: building.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Building retrieved successfully",
		},
	}, nil
}

// CreateBuilding creates a new building
func (h *roomHandler) CreateBuilding(ctx context.Context, req *base.CreateBuildingRequest) (*base.CreateBuildingResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateBuilding", "handler")
	defer span.End()

	// Validate required fields
	if req.BuildingCode == "" {
		return nil, status.Error(codes.InvalidArgument, "building code is required")
	}
	if req.BuildingName == "" {
		return nil, status.Error(codes.InvalidArgument, "building name is required")
	}
	if req.GenderType == "" {
		return nil, status.Error(codes.InvalidArgument, "gender type is required")
	}
	if req.TotalFloors <= 0 || req.TotalFloors > 10 {
		return nil, status.Error(codes.InvalidArgument, "total floors must be between 1 and 10")
	}

	building := &entity.Building{
		Code:        req.BuildingCode,
		Name:        req.BuildingName,
		GenderType:  req.GenderType,
		Address:     sql.NullString{String: req.Address, Valid: req.Address != ""},
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		TotalFloors: int(req.TotalFloors),
	}

	createdBuilding, err := h.roomUsecase.CreateBuilding(ctx, building)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate") {
			return nil, status.Errorf(codes.AlreadyExists, "Building with this code already exists: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "Failed to create building: %v", err)
	}

	return &base.CreateBuildingResponse{
		Building: createdBuilding.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Building created successfully",
		},
	}, nil
}

// UpdateBuilding updates an existing building
func (h *roomHandler) UpdateBuilding(ctx context.Context, req *base.UpdateBuildingRequest) (*base.UpdateBuildingResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateBuilding", "handler")
	defer span.End()

	// Validate input
	if req.BuildingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID must be positive")
	}
	if req.BuildingCode == "" {
		return nil, status.Error(codes.InvalidArgument, "building code is required")
	}
	if req.BuildingName == "" {
		return nil, status.Error(codes.InvalidArgument, "building name is required")
	}
	if req.GenderType == "" {
		return nil, status.Error(codes.InvalidArgument, "gender type is required")
	}
	if req.TotalFloors <= 0 || req.TotalFloors > 10 {
		return nil, status.Error(codes.InvalidArgument, "total floors must be between 1 and 10")
	}

	building := &entity.Building{
		ID:          int(req.BuildingId),
		Code:        req.BuildingCode,
		Name:        req.BuildingName,
		GenderType:  req.GenderType,
		Address:     sql.NullString{String: req.Address, Valid: req.Address != ""},
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		TotalFloors: int(req.TotalFloors),
		IsActive:    req.IsActive,
	}

	updatedBuilding, err := h.roomUsecase.UpdateBuilding(ctx, building)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		if strings.Contains(err.Error(), "not found") {
			return nil, status.Errorf(codes.NotFound, "Building not found: %v", err)
		}
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "duplicate") {
			return nil, status.Errorf(codes.AlreadyExists, "Building with this code already exists: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "Failed to update building: %v", err)
	}

	return &base.UpdateBuildingResponse{
		Building: updatedBuilding.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Building updated successfully",
		},
	}, nil
}

// DeleteBuilding deletes a building
func (h *roomHandler) DeleteBuilding(ctx context.Context, req *base.DeleteBuildingRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteBuilding", "handler")
	defer span.End()

	if req.BuildingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID must be positive")
	}

	err := h.roomUsecase.DeleteBuilding(ctx, int(req.BuildingId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		if strings.Contains(err.Error(), "not found") {
			return nil, status.Errorf(codes.NotFound, "Building not found: %v", err)
		}
		if strings.Contains(err.Error(), "has rooms") {
			return nil, status.Errorf(codes.FailedPrecondition, "Cannot delete building that has rooms: %v", err)
		}
		return nil, status.Errorf(codes.Internal, "Failed to delete building: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Building deleted successfully",
	}, nil
}

// GetBuildingStats retrieves statistics for buildings
func (h *roomHandler) GetBuildingStats(ctx context.Context, req *base.GetBuildingStatsRequest) (*base.GetBuildingStatsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetBuildingStats", "handler")
	defer span.End()

	var buildingID *int
	if req.BuildingId > 0 {
		id := int(req.BuildingId)
		buildingID = &id
	}

	stats, err := h.roomUsecase.GetBuildingStats(ctx, buildingID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve building statistics: %v", err)
	}

	protoStats := make([]*base.BuildingStats, len(stats))
	for i, stat := range stats {
		protoStats[i] = stat.ToProto()
	}

	return &base.GetBuildingStatsResponse{
		Stats: protoStats,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Building statistics retrieved successfully",
		},
	}, nil
}

// ============================================================================
// FLOOR MANAGEMENT HANDLERS
// ============================================================================

// GetBuildingFloors retrieves floors for a specific building
func (h *roomHandler) GetBuildingFloors(ctx context.Context, req *base.GetBuildingFloorsRequest) (*base.GetBuildingFloorsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetBuildingFloors", "handler")
	defer span.End()

	buildingID := int(req.BuildingId)
	if buildingID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID must be positive")
	}

	floors, err := h.roomUsecase.GetFloorsByBuilding(ctx, buildingID, nil)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve building floors: %v", err)
	}

	protoFloors := make([]*base.BuildingFloor, len(floors))
	for i, floor := range floors {
		protoFloors[i] = floor.ToProto()
	}

	return &base.GetBuildingFloorsResponse{
		Floors: protoFloors,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Building floors retrieved successfully",
		},
	}, nil
}

// GetFloor retrieves a floor by ID
func (h *roomHandler) GetFloor(ctx context.Context, req *base.GetFloorRequest) (*base.GetFloorResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetFloor", "handler")
	defer span.End()

	floorID := int(req.FloorId)
	if floorID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "floor ID must be positive")
	}

	floor, err := h.roomUsecase.GetFloorByID(ctx, floorID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Floor not found: %v", err)
	}

	return &base.GetFloorResponse{
		Floor: floor.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Floor retrieved successfully",
		},
	}, nil
}

// CreateFloor creates a new floor
func (h *roomHandler) CreateFloor(ctx context.Context, req *base.CreateFloorRequest) (*base.CreateFloorResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateFloor", "handler")
	defer span.End()

	// Validate input
	if req.BuildingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "building ID must be positive")
	}
	if req.FloorNumber <= 0 || req.FloorNumber > 10 {
		return nil, status.Error(codes.InvalidArgument, "floor number must be between 1 and 10")
	}
	if strings.TrimSpace(req.FloorName) == "" {
		return nil, status.Error(codes.InvalidArgument, "floor name cannot be empty")
	}

	floor := &entity.BuildingFloor{
		BuildingID:  int(req.BuildingId),
		FloorNumber: int(req.FloorNumber),
		FloorName:   sql.NullString{String: strings.TrimSpace(req.FloorName), Valid: strings.TrimSpace(req.FloorName) != ""},
		Description: sql.NullString{String: strings.TrimSpace(req.Description), Valid: strings.TrimSpace(req.Description) != ""},
		IsAvailable: true, // Default to true since not specified in protobuf
	}

	createdFloor, err := h.roomUsecase.CreateFloor(ctx, floor)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to create floor: %v", err)
	}

	return &base.CreateFloorResponse{
		Floor: createdFloor.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Floor created successfully",
		},
	}, nil
}

// UpdateFloor updates an existing floor
func (h *roomHandler) UpdateFloor(ctx context.Context, req *base.UpdateFloorRequest) (*base.UpdateFloorResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.UpdateFloor", "handler")
	defer span.End()

	// Validate input
	if req.FloorId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "floor ID must be positive")
	}
	if req.FloorNumber <= 0 || req.FloorNumber > 10 {
		return nil, status.Error(codes.InvalidArgument, "floor number must be between 1 and 10")
	}
	if strings.TrimSpace(req.FloorName) == "" {
		return nil, status.Error(codes.InvalidArgument, "floor name cannot be empty")
	}

	floor := &entity.BuildingFloor{
		ID:          int(req.FloorId),
		FloorNumber: int(req.FloorNumber),
		FloorName:   sql.NullString{String: strings.TrimSpace(req.FloorName), Valid: strings.TrimSpace(req.FloorName) != ""},
		Description: sql.NullString{String: strings.TrimSpace(req.Description), Valid: strings.TrimSpace(req.Description) != ""},
		IsAvailable: req.IsAvailable,
	}

	updatedFloor, err := h.roomUsecase.UpdateFloor(ctx, floor)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to update floor: %v", err)
	}

	return &base.UpdateFloorResponse{
		Floor: updatedFloor.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Floor updated successfully",
		},
	}, nil
}

// DeleteFloor deletes a floor
func (h *roomHandler) DeleteFloor(ctx context.Context, req *base.DeleteFloorRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteFloor", "handler")
	defer span.End()

	floorID := int(req.FloorId)
	if floorID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "floor ID must be positive")
	}

	err := h.roomUsecase.DeleteFloor(ctx, floorID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to delete floor: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Floor deleted successfully",
	}, nil
}

// GetFloorStats retrieves floor statistics
func (h *roomHandler) GetFloorStats(ctx context.Context, req *base.GetFloorStatsRequest) (*base.GetFloorStatsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetFloorStats", "handler")
	defer span.End()

	var floorID *int
	var buildingID *int

	if req.FloorId > 0 {
		id := int(req.FloorId)
		floorID = &id
	}
	if req.BuildingId > 0 {
		id := int(req.BuildingId)
		buildingID = &id
	}

	stats, err := h.roomUsecase.GetFloorStats(ctx, floorID, buildingID)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve floor stats: %v", err)
	}

	protoStats := make([]*base.FloorStats, len(stats))
	for i, stat := range stats {
		protoStats[i] = stat.ToProto()
	}

	return &base.GetFloorStatsResponse{
		Stats: protoStats,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Floor stats retrieved successfully",
		},
	}, nil
}

// GetRoomsByFloor retrieves rooms for a specific floor
func (h *roomHandler) GetRoomsByFloor(ctx context.Context, req *base.GetRoomsByFloorRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomsByFloor", "handler")
	defer span.End()

	floorID := int(req.FloorId)
	if floorID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "floor ID must be positive")
	}

	page := int(req.Page)
	limit := int(req.Limit)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var isAvailable *bool
	if req.IsAvailable {
		isAvailable = &req.IsAvailable
	}

	rooms, total, err := h.roomUsecase.GetRoomsByFloor(ctx, floorID, req.Classification, isAvailable, page, limit)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to retrieve rooms by floor: %v", err)
	}

	protoRooms := make([]*base.Room, len(rooms))
	for i, room := range rooms {
		protoRooms[i] = room.ToProto()
	}

	return &base.GetRoomsResponse{
		Rooms:      protoRooms,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Rooms retrieved successfully",
		},
	}, nil
}
