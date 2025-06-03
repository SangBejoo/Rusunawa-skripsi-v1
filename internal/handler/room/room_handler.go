package room

import (
	"context"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/entity"
	"go.elastic.co/apm/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetRoom retrieves a room by ID
func (h *roomHandler) GetRoom(ctx context.Context, req *base.GetRoomRequest) (*base.GetRoomResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoom", "handler")
	defer span.End()

	room, err := h.roomUsecase.GetRoom(ctx, int(req.RoomId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Room not found: %v", err)
	}

	return &base.GetRoomResponse{
		Room: room.ToProto(),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room retrieved successfully",
		},
	}, nil
}

// GetRooms retrieves a list of rooms with optional filters
func (h *roomHandler) GetRooms(ctx context.Context, req *base.GetRoomsRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRooms", "handler")
	defer span.End()

	rooms, total, err := h.roomUsecase.GetRooms(
		ctx,
		req.Classification,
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

// GetRoomsByGender retrieves rooms filtered by tenant gender
func (h *roomHandler) GetRoomsByGender(ctx context.Context, req *base.GetRoomsByGenderRequest) (*base.GetRoomsResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetRoomsByGender", "handler")
	defer span.End()

	rooms, total, err := h.roomUsecase.GetRoomsByGender(
		ctx,
		req.Gender,
		req.Classification,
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

// CreateRoom creates a new room
func (h *roomHandler) CreateRoom(ctx context.Context, req *base.CreateRoomRequest) (*base.CreateRoomResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.CreateRoom", "handler")
	defer span.End()

	// Extract classification and rental type names from their IDs
	classificationName, err := h.getClassificationName(req.ClassificationId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Invalid classification ID: %v", err)
	}

	rentalTypeName, err := h.getRentalTypeName(req.RentalTypeId)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Invalid rental type ID: %v", err)
	}

	// Convert amenities from proto to domain entities
	var amenities []*entity.RoomAmenity
	if req.Amenities != nil && len(req.Amenities) > 0 {
		amenities = make([]*entity.RoomAmenity, len(req.Amenities))
		for i, a := range req.Amenities {
			amenities[i] = &entity.RoomAmenity{
				FeatureID: int(a.FeatureId),
				Quantity:  int(a.Quantity),
			}
		}
	}

	room, err := h.roomUsecase.CreateRoom(
		ctx,
		req.Name,
		classificationName,
		rentalTypeName,
		int(req.Capacity),
		req.Description,
		amenities, // Pass amenities to the usecase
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

	// Extract classification and rental type names from their IDs
	var classificationName, rentalTypeName string
	var err error

	if req.ClassificationId != 0 {
		classificationName, err = h.getClassificationName(req.ClassificationId)
		if err != nil {
			apm.CaptureError(ctx, err).Send()
			return nil, status.Errorf(codes.InvalidArgument, "Invalid classification ID: %v", err)
		}
	}

	if req.RentalTypeId != 0 {
		rentalTypeName, err = h.getRentalTypeName(req.RentalTypeId)
		if err != nil {
			apm.CaptureError(ctx, err).Send()
			return nil, status.Errorf(codes.InvalidArgument, "Invalid rental type ID: %v", err)
		}
	}

	// Convert amenities from proto to domain entities
	var amenities []*entity.RoomAmenity
	if req.Amenities != nil && len(req.Amenities) > 0 {
		amenities = make([]*entity.RoomAmenity, len(req.Amenities))
		for i, a := range req.Amenities {
			amenities[i] = &entity.RoomAmenity{
				FeatureID: int(a.FeatureId),
				Quantity:  int(a.Quantity),
			}
		}
	}

	room, err := h.roomUsecase.UpdateRoom(
		ctx,
		int(req.RoomId),
		req.Name,
		classificationName,
		rentalTypeName,
		int(req.Capacity),
		req.Description,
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

// DeleteRoom removes a room
func (h *roomHandler) DeleteRoom(ctx context.Context, req *base.DeleteRoomRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.DeleteRoom", "handler")
	defer span.End()

	err := h.roomUsecase.DeleteRoom(ctx, int(req.RoomId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.NotFound, "Failed to delete room: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room deleted successfully",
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

	var protoAmenities []*base.RoomAmenity
	for _, amenity := range amenities {
		protoAmenities = append(protoAmenities, &base.RoomAmenity{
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
			RoomID:    int(req.RoomId),
			FeatureID: int(a.FeatureId),
			Quantity:  int(a.Quantity),
		})
	}

	addedAmenities, err := h.roomUsecase.AddRoomAmenities(ctx, int(req.RoomId), amenities)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to add room amenities: %v", err)
	}

	var protoAmenities []*base.RoomAmenity
	for _, amenity := range addedAmenities {
		protoAmenities = append(protoAmenities, &base.RoomAmenity{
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

	return &base.AddRoomAmenitiesResponse{
		Amenities: protoAmenities,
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

	updatedAmenity, err := h.roomUsecase.UpdateRoomAmenity(ctx, int(req.RoomId), int(req.FeatureId), int(req.Quantity))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to update room amenity: %v", err)
	}

	protoAmenity := &base.RoomAmenity{
		RoomId:    int32(updatedAmenity.RoomID),
		FeatureId: int32(updatedAmenity.FeatureID),
		Quantity:  int32(updatedAmenity.Quantity),
		Feature: &base.RoomFeature{
			FeatureId:   int32(updatedAmenity.Feature.ID),
			Name:        updatedAmenity.Feature.Name,
			Description: updatedAmenity.Feature.Description,
		},
	}

	return &base.UpdateRoomAmenityResponse{
		Amenity: protoAmenity,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Room amenity updated successfully",
		},
	}, nil
}

// RemoveRoomAmenity removes an amenity from a room
func (h *roomHandler) RemoveRoomAmenity(ctx context.Context, req *base.RemoveRoomAmenityRequest) (*base.MessageStatusResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.RemoveRoomAmenity", "handler")
	defer span.End()

	err := h.roomUsecase.RemoveRoomAmenity(ctx, int(req.RoomId), int(req.FeatureId))
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.InvalidArgument, "Failed to remove room amenity: %v", err)
	}

	return &base.MessageStatusResponse{
		Status:  "success",
		Message: "Room amenity removed successfully",
	}, nil
}

// GetAvailableFeatures retrieves all available room features
func (h *roomHandler) GetAvailableFeatures(ctx context.Context, req *base.GetAvailableFeaturesRequest) (*base.GetAvailableFeaturesResponse, error) {
	span, ctx := apm.StartSpan(ctx, "handler.GetAvailableFeatures", "handler")
	defer span.End()

	features, err := h.roomUsecase.GetAvailableFeatures(ctx)
	if err != nil {
		apm.CaptureError(ctx, err).Send()
		return nil, status.Errorf(codes.Internal, "Failed to get available features: %v", err)
	}

	var protoFeatures []*base.RoomFeature
	for _, feature := range features {
		protoFeatures = append(protoFeatures, &base.RoomFeature{
			FeatureId:   int32(feature.ID),
			Name:        feature.Name,
			Description: feature.Description,
		})
	}

	return &base.GetAvailableFeaturesResponse{
		Features: protoFeatures,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Available features retrieved successfully",
		},
	}, nil
}

// Helper methods to get names from IDs
func (h *roomHandler) getClassificationName(classificationId int32) (string, error) {
	// This would typically query the database, but for now we'll use a simple map
	classifications := map[int32]string{
		1: "perempuan",
		2: "laki_laki",
		3: "VIP",
		4: "ruang_rapat",
	}

	name, ok := classifications[classificationId]
	if !ok {
		return "", fmt.Errorf("classification ID %d not found", classificationId)
	}
	return name, nil
}

func (h *roomHandler) getRentalTypeName(rentalTypeId int32) (string, error) {
	// This would typically query the database, but for now we'll use a simple map
	rentalTypes := map[int32]string{
		1: "harian",
		2: "bulanan",
	}

	name, ok := rentalTypes[rentalTypeId]
	if !ok {
		return "", fmt.Errorf("rental type ID %d not found", rentalTypeId)
	}
	return name, nil
}
