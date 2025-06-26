package booking // Make sure package name is 'booking' and not 'bookinghandler'

import (
	"context"
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/service/rbac"
	bookingUsecase "github.com/SangBejoo/Rusunawa/internal/usecase/booking"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BookingHandler implements the BookingService gRPC interface
type BookingHandler struct {
	bookingUsecase  *bookingUsecase.BookingUsecase
	approvalService *rbac.ApprovalService
	base.UnimplementedBookingServiceServer
}

// NewBookingHandler creates a new bookingHandler instance
func NewBookingHandler(bookingUsecase *bookingUsecase.BookingUsecase) *BookingHandler {
	return &BookingHandler{
		bookingUsecase:  bookingUsecase,
		approvalService: rbac.NewApprovalService(),
	}
}

// CreateBooking implements the CreateBooking RPC method
func (h *BookingHandler) CreateBooking(ctx context.Context, req *base.CreateBookingRequest) (*base.CreateBookingResponse, error) {
	// Parse timestamps
	checkInDate := req.CheckInDate.AsTime()
	checkOutDate := req.CheckOutDate.AsTime()

	// Get rental type ID from request or default to daily
	rentalTypeID := int(req.RentalTypeId)
	if rentalTypeID == 0 {
		rentalTypeID = 1 // Default to daily
	}

	// Pass all required parameters to usecase
	booking, err := h.bookingUsecase.CreateBookingWithRentalType(ctx, int(req.TenantId), int(req.RoomId), rentalTypeID, checkInDate, checkOutDate)
	if err != nil {
		return &base.CreateBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Debug: Log booking details
	fmt.Printf("DEBUG: Created booking - ID: %d, TenantID: %d, RoomID: %d, RentalTypeID: %d, Amount: %.2f, Status: %s\n",
		booking.BookingID, booking.TenantID, booking.RoomID, booking.RentalTypeID, booking.TotalAmount, booking.Status)

	// Convert entity to proto using the entity's method
	// Handle potential errors during conversion due to related data issues
	var bookingProto *base.Booking

	// Set invoice and related data to nil to avoid DB schema issues
	booking.Invoices = nil

	bookingProto = booking.ToProto()

	// Debug: Log proto conversion
	if bookingProto != nil {
		fmt.Printf("DEBUG: Proto booking - ID: %d, TenantID: %d, RoomID: %d, Amount: %.2f, Status: %s\n",
			bookingProto.BookingId, bookingProto.TenantId, bookingProto.RoomId, bookingProto.TotalAmount, bookingProto.Status)
	} else {
		fmt.Printf("DEBUG: Proto booking is nil!\n")
	}

	return &base.CreateBookingResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking created successfully",
		},
	}, nil
}

// GetBooking implements the GetBooking RPC method
func (h *BookingHandler) GetBooking(ctx context.Context, req *base.GetBookingRequest) (*base.GetBookingResponse, error) {
	// Convert booking_id from int32 to int for usecase
	booking, err := h.bookingUsecase.GetBooking(ctx, int(req.BookingId))
	if err != nil {
		return &base.GetBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert entity to proto using the entity's method
	bookingProto := booking.ToProto()

	return &base.GetBookingResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking retrieved successfully",
		},
	}, nil
}

// GetBookings gets a list of bookings with optional filters
func (h *BookingHandler) GetBookings(ctx context.Context, req *base.GetBookingsRequest) (*base.GetBookingsResponse, error) {
	var startDate, endDate time.Time

	if req.StartDate != nil {
		startDate = req.StartDate.AsTime()
	}

	if req.EndDate != nil {
		endDate = req.EndDate.AsTime()
	}

	bookings, total, err := h.bookingUsecase.GetBookings(
		ctx,
		req.Status,
		startDate,
		endDate,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetBookingsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert all bookings to proto format
	protoBookings := make([]*base.Booking, len(bookings))
	for i, booking := range bookings {
		protoBookings[i] = booking.ToProto()
	}

	return &base.GetBookingsResponse{
		Bookings:   protoBookings,
		TotalCount: int32(total),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Bookings retrieved successfully",
		},
	}, nil
}

// GetTenantBookings implements the GetTenantBookings RPC method
func (h *BookingHandler) GetTenantBookings(ctx context.Context, req *base.GetTenantBookingsRequest) (*base.GetBookingsResponse, error) {
	// Convert tenant_id from int32 to int for usecase
	tenantID := int(req.TenantId)

	// Call usecase with integer tenant ID
	bookings, totalCount, err := h.bookingUsecase.GetTenantBookings(
		ctx,
		tenantID,
		req.Status,
		int(req.Page),
		int(req.Limit),
	)
	if err != nil {
		return &base.GetBookingsResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert all bookings to proto format
	bookingsProto := make([]*base.Booking, len(bookings))
	for i, booking := range bookings {
		bookingsProto[i] = booking.ToProto()
	}

	return &base.GetBookingsResponse{
		Bookings:   bookingsProto,
		TotalCount: int32(totalCount),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Tenant bookings retrieved successfully",
		},
	}, nil
}

// UpdateBookingStatus implements the UpdateBookingStatus RPC method
func (h *BookingHandler) UpdateBookingStatus(ctx context.Context, req *base.UpdateBookingStatusRequest) (*base.UpdateBookingStatusResponse, error) {
	// Convert booking_id from int32 to int for usecase
	booking, err := h.bookingUsecase.UpdateBookingStatus(ctx, int(req.BookingId), req.Status)
	if err != nil {
		return &base.UpdateBookingStatusResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Convert entity to proto using the entity's method
	bookingProto := booking.ToProto()

	return &base.UpdateBookingStatusResponse{
		Booking: bookingProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Booking status updated successfully",
		},
	}, nil
}

// ApproveBooking implements the ApproveBooking RPC method
func (h *BookingHandler) ApproveBooking(ctx context.Context, req *base.ApproveBookingRequest) (*base.ApproveBookingResponse, error) {
	// CRITICAL SECURITY CHECK: Only wakil_direktorat can approve bookings
	if err := h.approvalService.CanApproveBooking(ctx); err != nil {
		return &base.ApproveBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Approval permission denied: %v", err),
			},
		}, nil
	}

	// Get approval info for audit trail
	approverID, approverRole, err := h.approvalService.GetApprovalInfo(ctx)
	if err != nil {
		return &base.ApproveBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: fmt.Sprintf("Failed to get approval info: %v", err),
			},
		}, nil
	}

	// Log approval action for audit
	actionType := "approve"
	if !req.Approved {
		actionType = "reject"
	}

	oldStatus := "pending"
	newStatus := "approved"
	if !req.Approved {
		newStatus = "rejected"
	}

	// Perform the approval action
	approval, err := h.bookingUsecase.ApproveBooking(
		ctx,
		int(req.BookingId),
		approverID,   // Use actual approver ID from context
		approverRole, // Use actual approver role from context
		req.Approved,
		req.Comments,
	)
	if err != nil {
		return &base.ApproveBookingResponse{
			Status: &base.MessageStatusResponse{
				Status:  "error",
				Message: err.Error(),
			},
		}, nil
	}

	// Log the approval action for audit trail
	if err := h.approvalService.LogApprovalAction(
		ctx,
		rbac.EntityBooking,
		int(req.BookingId),
		actionType,
		oldStatus,
		newStatus,
		req.Comments,
		fmt.Sprintf("Booking %s by %s (ID: %d)", actionType, approverRole, approverID),
	); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: Failed to log approval action: %v\n", err)
	}

	// Convert approval entity to proto
	approvalProto := approval.ToProto()

	return &base.ApproveBookingResponse{
		Approval: approvalProto,
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: fmt.Sprintf("Booking %s successfully by %s", getApprovalMessage(approval.Approved), approverRole),
		},
	}, nil
}

// GetBookingPaymentStatus retrieves payment status information for a booking
func (h *BookingHandler) GetBookingPaymentStatus(ctx context.Context, req *base.GetBookingPaymentStatusRequest) (*base.GetBookingPaymentStatusResponse, error) {
	bookingID := int(req.GetBookingId())

	paymentStatus, err := h.bookingUsecase.GetBookingPaymentStatus(ctx, bookingID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get booking payment status: %v", err)
	}
	var protoLastPaymentDate *timestamppb.Timestamp
	if paymentStatus.LastPaymentDate != nil {
		protoLastPaymentDate = timestamppb.New(*paymentStatus.LastPaymentDate)
	}

	protoPayments := make([]*base.Payment, len(paymentStatus.Payments))
	for i, p := range paymentStatus.Payments {
		protoPayments[i] = p.ToProto()
	}

	return &base.GetBookingPaymentStatusResponse{
		PaymentStatus:   paymentStatus.PaymentStatus,
		TotalAmount:     paymentStatus.TotalAmount,
		PaidAmount:      paymentStatus.PaidAmount,
		PendingAmount:   paymentStatus.PendingAmount,
		LastPaymentDate: protoLastPaymentDate,
		Payments:        protoPayments,
		Status: &base.MessageStatusResponse{
			Message: "Payment status retrieved successfully",
			Status:  "success",
		},
	}, nil
}

// Helper function to get approval message
func getApprovalMessage(approved bool) string {
	if approved {
		return "approved"
	}
	return "rejected"
}
