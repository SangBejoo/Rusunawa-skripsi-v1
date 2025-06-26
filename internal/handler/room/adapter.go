package room

import (
	"context"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// RoomServiceAdapter wraps a Handler and implements the RoomService gRPC interface
type RoomServiceAdapter struct {
	base.UnimplementedRoomServiceServer
	handler Handler
}

// NewRoomServiceAdapter creates a new adapter for room handlers
func NewRoomServiceAdapter(handler Handler) *RoomServiceAdapter {
	return &RoomServiceAdapter{
		handler: handler,
	}
}

// GetRoom delegates to the handler
func (a *RoomServiceAdapter) GetRoom(ctx context.Context, req *base.GetRoomRequest) (*base.GetRoomResponse, error) {
	return a.handler.GetRoom(ctx, req)
}

// GetRooms delegates to the handler
func (a *RoomServiceAdapter) GetRooms(ctx context.Context, req *base.GetRoomsRequest) (*base.GetRoomsResponse, error) {
	return a.handler.GetRooms(ctx, req)
}

// GetRoomsByGender delegates to the handler
func (a *RoomServiceAdapter) GetRoomsByGender(ctx context.Context, req *base.GetRoomsByGenderRequest) (*base.GetRoomsResponse, error) {
	return a.handler.GetRoomsByGender(ctx, req)
}

// CreateRoom delegates to the handler
func (a *RoomServiceAdapter) CreateRoom(ctx context.Context, req *base.CreateRoomRequest) (*base.CreateRoomResponse, error) {
	return a.handler.CreateRoom(ctx, req)
}

// UpdateRoom delegates to the handler
func (a *RoomServiceAdapter) UpdateRoom(ctx context.Context, req *base.UpdateRoomRequest) (*base.UpdateRoomResponse, error) {
	return a.handler.UpdateRoom(ctx, req)
}

// DeleteRoom delegates to the handler
func (a *RoomServiceAdapter) DeleteRoom(ctx context.Context, req *base.DeleteRoomRequest) (*base.MessageStatusResponse, error) {
	return a.handler.DeleteRoom(ctx, req)
}

// GetRoomAvailability delegates to the handler
func (a *RoomServiceAdapter) GetRoomAvailability(ctx context.Context, req *base.GetRoomAvailabilityRequest) (*base.GetRoomAvailabilityResponse, error) {
	return a.handler.GetRoomAvailability(ctx, req)
}

// UpdateRoomAvailability delegates to the handler
func (a *RoomServiceAdapter) UpdateRoomAvailability(ctx context.Context, req *base.UpdateRoomAvailabilityRequest) (*base.UpdateRoomAvailabilityResponse, error) {
	return a.handler.UpdateRoomAvailability(ctx, req)
}

// GetRoomsByStudentType delegates to the handler
func (a *RoomServiceAdapter) GetRoomsByStudentType(ctx context.Context, req *base.GetRoomsByStudentTypeRequest) (*base.GetRoomsResponse, error) {
	return a.handler.GetRoomsByStudentType(ctx, req)
}

// GetRoomRates delegates to the handler
func (a *RoomServiceAdapter) GetRoomRates(ctx context.Context, req *base.GetRoomRatesRequest) (*base.GetRoomRatesResponse, error) {
	return a.handler.GetRoomRates(ctx, req)
}

// GetRoomAmenities delegates to the handler
func (a *RoomServiceAdapter) GetRoomAmenities(ctx context.Context, req *base.GetRoomAmenitiesRequest) (*base.GetRoomAmenitiesResponse, error) {
	return a.handler.GetRoomAmenities(ctx, req)
}

// AddRoomAmenities delegates to the handler
func (a *RoomServiceAdapter) AddRoomAmenities(ctx context.Context, req *base.AddRoomAmenitiesRequest) (*base.AddRoomAmenitiesResponse, error) {
	return a.handler.AddRoomAmenities(ctx, req)
}

// UpdateRoomAmenity delegates to the handler
func (a *RoomServiceAdapter) UpdateRoomAmenity(ctx context.Context, req *base.UpdateRoomAmenityRequest) (*base.UpdateRoomAmenityResponse, error) {
	return a.handler.UpdateRoomAmenity(ctx, req)
}

// RemoveRoomAmenity delegates to the handler
func (a *RoomServiceAdapter) RemoveRoomAmenity(ctx context.Context, req *base.RemoveRoomAmenityRequest) (*base.MessageStatusResponse, error) {
	return a.handler.RemoveRoomAmenity(ctx, req)
}

// GetRoomStats delegates to the handler
func (a *RoomServiceAdapter) GetRoomStats(ctx context.Context, req *emptypb.Empty) (*base.GetRoomStatsResponse, error) {
	return a.handler.GetRoomStats(ctx, req)
}

// ============================================================================
// ROOM IMAGE METHODS
// ============================================================================

// GetRoomImages delegates to the handler
func (a *RoomServiceAdapter) GetRoomImages(ctx context.Context, req *base.GetRoomImagesRequest) (*base.GetRoomImagesResponse, error) {
	return a.handler.GetRoomImages(ctx, req)
}

// GetRoomImage delegates to the handler
func (a *RoomServiceAdapter) GetRoomImage(ctx context.Context, req *base.GetRoomImageRequest) (*base.GetRoomImageResponse, error) {
	return a.handler.GetRoomImage(ctx, req)
}

// AddRoomImage delegates to the handler
func (a *RoomServiceAdapter) AddRoomImage(ctx context.Context, req *base.AddRoomImageRequest) (*base.AddRoomImageResponse, error) {
	return a.handler.AddRoomImage(ctx, req)
}

// DeleteRoomImage delegates to the handler
func (a *RoomServiceAdapter) DeleteRoomImage(ctx context.Context, req *base.DeleteRoomImageRequest) (*base.MessageStatusResponse, error) {
	return a.handler.DeleteRoomImage(ctx, req)
}

// SetPrimaryRoomImage delegates to the handler
func (a *RoomServiceAdapter) SetPrimaryRoomImage(ctx context.Context, req *base.SetPrimaryRoomImageRequest) (*base.MessageStatusResponse, error) {
	return a.handler.SetPrimaryRoomImage(ctx, req)
}

// ============================================================================
// DYNAMIC RATE METHODS
// ============================================================================

// GetDynamicRate delegates to the handler
func (a *RoomServiceAdapter) GetDynamicRate(ctx context.Context, req *base.GetDynamicRateRequest) (*base.GetDynamicRateResponse, error) {
	return a.handler.GetDynamicRate(ctx, req)
}

// GetAvailableRates delegates to the handler
func (a *RoomServiceAdapter) GetAvailableRates(ctx context.Context, req *base.GetAvailableRatesRequest) (*base.GetAvailableRatesResponse, error) {
	return a.handler.GetAvailableRates(ctx, req)
}

// CalculateBookingCost delegates to the handler
func (a *RoomServiceAdapter) CalculateBookingCost(ctx context.Context, req *base.CalculateBookingCostRequest) (*base.CalculateBookingCostResponse, error) {
	return a.handler.CalculateBookingCost(ctx, req)
}
