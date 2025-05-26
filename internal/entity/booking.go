package entity

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// Booking represents a room booking
type Booking struct {
	ID        int                `db:"booking_id"`
	TenantID  string             `db:"tenant_id"`
	RoomID    int                `db:"room_id"`
	StartDate time.Time          `db:"start_date"`
	EndDate   time.Time          `db:"end_date"`
	Status    string             `db:"status"`
	CreatedAt time.Time          `db:"created_at"`
	UpdatedAt time.Time          `db:"updated_at"`
	Room      *Room              `db:"-"`
	Tenant    *Tenant            `db:"-"`
	Invoice   *Invoice           `db:"-"`
	Approvals []*BookingApproval `db:"-"` // Change from Approval to BookingApproval
}

// ToProto converts the entity to a protobuf message
func (b *Booking) ToProto() *base.Booking {
	proto := &base.Booking{
		BookingId: int32(b.ID),
		TenantId:  b.TenantID,
		RoomId:    int32(b.RoomID),
		Status:    b.Status,
		CreatedAt: timestamppb.New(b.CreatedAt),
		UpdatedAt: timestamppb.New(b.UpdatedAt),
	}

	// Handle dates properly
	if !b.StartDate.IsZero() {
		proto.StartDate = timestamppb.New(b.StartDate)
	}

	if !b.EndDate.IsZero() {
		proto.EndDate = timestamppb.New(b.EndDate)
	}

	// Add related data if available
	if b.Room != nil {
		proto.Room = b.Room.ToProto()
	}

	if b.Tenant != nil {
		proto.Tenant = b.Tenant.ToProto()
	}

	// Add approvals
	if len(b.Approvals) > 0 {
		proto.Approvals = make([]*base.BookingApproval, len(b.Approvals))
		for i, approval := range b.Approvals {
			proto.Approvals[i] = approval.ToProto()
		}
	}

	return proto
}

// BookingApproval represents an approval or rejection of a booking
type BookingApproval struct {
	ID         int       `json:"approval_id"`
	BookingID  int       `json:"booking_id"`
	ApproverID int       `json:"approver_id"` // Changed from string to int
	Approved   bool      `json:"approved"`
	Comments   string    `json:"comments"`
	ActedAt    time.Time `json:"acted_at"`

	// Relations
	Approver *User `json:"approver,omitempty"`
}

// ToProto converts BookingApproval entity to proto message
func (a *BookingApproval) ToProto() *base.BookingApproval {
	proto := &base.BookingApproval{
		ApprovalId: int32(a.ID),
		BookingId:  int32(a.BookingID),
		ApproverId: int32(a.ApproverID), // Ensure this is int32
		Approved:   a.Approved,
		Comments:   a.Comments,
		ActedAt:    timestamppb.New(a.ActedAt),
	}

	if a.Approver != nil {
		proto.Approver = &base.User{ // Assuming User.ID in proto is string
			Id:    a.Approver.ID, // If User entity ID is int, convert: fmt.Sprintf("%d", a.Approver.ID)
			Name:  a.Approver.Name,
			Email: a.Approver.Email,
			Role:  a.Approver.Role,
		}
	}

	return proto
}

// BookingStatus constants
const (
	BookingStatusPending   = "pending"
	BookingStatusApproved  = "approved"
	BookingStatusRejected  = "rejected"
	BookingStatusCancelled = "cancelled"
	BookingStatusCompleted = "completed"
)
