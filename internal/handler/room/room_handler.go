package room

import (
	"context"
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

	room, err := h.roomUsecase.CreateRoom(
		ctx,
		req.Name,
		req.Classification,
		req.RentalType,
		int(req.Capacity),
		req.Description,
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

	room, err := h.roomUsecase.UpdateRoom(
		ctx,
		int(req.RoomId),
		req.Name,
		req.Classification,
		req.RentalType,
		int(req.Capacity),
		req.Description,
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
