package entity

import (
	"context"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BookingStatus represents the possible booking statuses as defined in the booking_status enum
type BookingStatus string

// Define booking statuses
const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusApproved  BookingStatus = "approved"
	BookingStatusRejected  BookingStatus = "rejected"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusCompleted BookingStatus = "completed"
)

// BookingPaymentStatus represents the possible payment statuses for a booking
type BookingPaymentStatus string

// Define booking payment statuses
const (
	BookingPaymentStatusUnpaid        BookingPaymentStatus = "unpaid"
	BookingPaymentStatusPartiallyPaid BookingPaymentStatus = "partially_paid"
	BookingPaymentStatusPaid          BookingPaymentStatus = "paid"
)

// Booking represents a booking from the bookings table
type Booking struct {
	BookingID   int           `db:"booking_id"`
	TenantID    int           `db:"tenant_id"`
	RoomID      int           `db:"room_id"`
	CheckIn     time.Time     `db:"check_in"`
	CheckOut    time.Time     `db:"check_out"`
	TotalAmount float64       `db:"total_amount"`
	Status      BookingStatus `db:"status"`
	CreatedAt   time.Time     `db:"created_at"`
	UpdatedAt   time.Time     `db:"updated_at"`

	// Payment-related fields
	PaymentStatus string `db:"payment_status"` // "unpaid", "partially_paid", "paid"

	// Relations
	Tenant    *Tenant            `db:"-"`
	Room      *Room              `db:"-"`
	Approvals []*BookingApproval `db:"-"`
	Invoices  []*Invoice         `db:"-"`
	Payments  []*Payment         `db:"-"` // Added payments relation
}

// First, let's define the Invoice type correctly
type Invoice struct {
	ID                int           `json:"invoice_id" db:"invoice_id"`
	BookingID         int           `json:"booking_id" db:"booking_id"`
	TenantID          int           `json:"tenant_id" db:"tenant_id"`
	InvoiceNumber     string        `json:"invoice_number" db:"invoice_number"`
	TotalAmount       float64       `json:"total_amount" db:"total_amount"`
	Status            InvoiceStatus `json:"status" db:"status"`
	IssueDate         time.Time     `json:"issue_date" db:"issue_date"`
	DueDate           time.Time     `json:"due_date" db:"due_date"`
	PaidDate          *time.Time    `json:"paid_date" db:"paid_date"`
	Notes             string        `json:"notes" db:"notes"`
	CreatedAt         time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at" db:"updated_at"`
	PaymentMethod     string        `json:"payment_method" db:"payment_method"`
	MidtransPaymentID *string       `json:"midtrans_payment_id,omitempty" db:"midtrans_payment_id"`
	ReceiptURL        *string       `json:"receipt_url,omitempty" db:"receipt_url"`

	// Relations
	Tenant   *Tenant       `json:"tenant,omitempty"`
	Items    []InvoiceItem `json:"items,omitempty"`
	Payments []Payment     `json:"payments,omitempty"`
}

// ToProto converts an Invoice entity to an Invoice proto message
func (inv *Invoice) ToProto() *base.Invoice {
	if inv == nil {
		return nil
	}

	protoInvoice := &base.Invoice{
		InvoiceId:     int32(inv.ID),
		BookingId:     int32(inv.BookingID),
		TenantId:      int32(inv.TenantID),
		InvoiceNumber: inv.InvoiceNumber,
		TotalAmount:   inv.TotalAmount,
		Status:        string(inv.Status), // Convert InvoiceStatus to string
		Notes:         inv.Notes,
		CreatedAt:     timestamppb.New(inv.CreatedAt),
		UpdatedAt:     timestamppb.New(inv.UpdatedAt),
		PaymentMethod: inv.PaymentMethod,
	}

	// Handle optional/nullable fields
	if !inv.IssueDate.IsZero() {
		protoInvoice.IssueDate = timestamppb.New(inv.IssueDate)
	}

	if !inv.DueDate.IsZero() {
		protoInvoice.DueDate = timestamppb.New(inv.DueDate)
	}

	if inv.PaidDate != nil {
		protoInvoice.PaidDate = timestamppb.New(*inv.PaidDate)
	}

	if inv.MidtransPaymentID != nil {
		protoInvoice.MidtransPaymentId = *inv.MidtransPaymentID
	}

	if inv.ReceiptURL != nil {
		protoInvoice.ReceiptUrl = *inv.ReceiptURL
	}

	// Add tenant relation if available
	if inv.Tenant != nil {
		protoInvoice.Tenant = inv.Tenant.ToProto()
	}

	// Add invoice items if available
	if len(inv.Items) > 0 {
		protoItems := make([]*base.InvoiceItem, 0, len(inv.Items))
		for _, item := range inv.Items {
			protoItems = append(protoItems, item.ToProto())
		}
		protoInvoice.Items = protoItems
	}

	return protoInvoice
}

// InvoiceItem represents a line item in an invoice
type InvoiceItem struct {
	ID          int       `json:"item_id" db:"item_id"`
	InvoiceID   int       `json:"invoice_id" db:"invoice_id"`
	Description string    `json:"description" db:"description"`
	Quantity    int       `json:"quantity" db:"quantity"`
	UnitPrice   float64   `json:"unit_price" db:"unit_price"`
	Total       float64   `json:"total" db:"total"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// ToProto converts an InvoiceItem entity to an InvoiceItem proto message
func (item *InvoiceItem) ToProto() *base.InvoiceItem {
	if item == nil {
		return nil
	}

	return &base.InvoiceItem{
		ItemId:      int32(item.ID),
		InvoiceId:   int32(item.InvoiceID),
		Description: item.Description,
		Quantity:    int32(item.Quantity),
		UnitPrice:   item.UnitPrice,
		Total:       item.Total,
		CreatedAt:   timestamppb.New(item.CreatedAt),
	}
}

// ToProto converts a Booking entity to a Booking proto message
func (b *Booking) ToProto() *base.Booking {
	if b == nil {
		return nil
	}

	protoBooking := &base.Booking{
		BookingId:     int32(b.BookingID),
		TenantId:      int32(b.TenantID),
		RoomId:        int32(b.RoomID),
		CheckInDate:   timestamppb.New(b.CheckIn),
		CheckOutDate:  timestamppb.New(b.CheckOut),
		TotalAmount:   b.TotalAmount,
		Status:        string(b.Status),
		CreatedAt:     timestamppb.New(b.CreatedAt),
		UpdatedAt:     timestamppb.New(b.UpdatedAt),
		PaymentStatus: b.PaymentStatus,
	}

	// Add room if available
	if b.Room != nil {
		protoBooking.Room = b.Room.ToProto()
	}

	// Add tenant if available
	if b.Tenant != nil {
		protoBooking.Tenant = b.Tenant.ToProto()
	}

	// Add approvals if available
	if len(b.Approvals) > 0 {
		protoBooking.Approvals = make([]*base.BookingApproval, len(b.Approvals))
		for i, approval := range b.Approvals {
			protoBooking.Approvals[i] = approval.ToProto()
		}
	}

	// Add invoice if available (first one)
	if len(b.Invoices) > 0 && b.Invoices[0] != nil {
		protoBooking.Invoice = b.Invoices[0].ToProto()
	}

	// Add payments if available
	if len(b.Payments) > 0 {
		protoPayments := make([]*base.Payment, len(b.Payments))
		for i, payment := range b.Payments {
			protoPayments[i] = payment.ToProto()
		}
		protoBooking.Payments = protoPayments
	}

	return protoBooking
}

// FromProto populates a Booking entity from a Booking proto message
func (b *Booking) FromProto(proto *base.Booking) {
	if proto == nil {
		return
	}

	b.BookingID = int(proto.BookingId)
	b.TenantID = int(proto.TenantId)
	b.RoomID = int(proto.RoomId)

	if proto.CheckInDate != nil {
		b.CheckIn = proto.CheckInDate.AsTime()
	}

	if proto.CheckOutDate != nil {
		b.CheckOut = proto.CheckOutDate.AsTime()
	}

	b.TotalAmount = proto.TotalAmount
	b.Status = BookingStatus(proto.Status)
	b.PaymentStatus = proto.PaymentStatus // Added payment status

	if proto.CreatedAt != nil {
		b.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		b.UpdatedAt = proto.UpdatedAt.AsTime()
	}

	// Handle nested objects if needed
	// Tenant, Room, Approvals, Payments are typically loaded from DB, not from proto
}

// BookingList represents a list of bookings
type BookingList []*Booking

// ToProto converts a BookingList to a slice of proto Booking messages
func (bl BookingList) ToProto() []*base.Booking {
	if bl == nil {
		return nil
	}

	bookings := make([]*base.Booking, 0, len(bl))
	for _, booking := range bl {
		if protoBooking := booking.ToProto(); protoBooking != nil {
			bookings = append(bookings, protoBooking)
		}
	}

	return bookings
}

// BookingApproval represents a booking approval from the booking_approvals table
type BookingApproval struct {
	ApprovalID int       `db:"approval_id"`
	BookingID  int       `db:"booking_id"`
	ApproverID int       `db:"approver_id"`
	Approved   bool      `db:"approved"`
	Comments   string    `db:"comments"`
	ActedAt    time.Time `db:"acted_at"`

	// Relations
	Booking  *Booking `db:"-"`
	Approver *User    `db:"-"`
}

// ToProto converts a BookingApproval entity to a BookingApproval proto message
func (ba *BookingApproval) ToProto() *base.BookingApproval {
	if ba == nil {
		return nil
	}

	protoApproval := &base.BookingApproval{
		ApprovalId: int32(ba.ApprovalID),
		BookingId:  int32(ba.BookingID),
		ApproverId: int32(ba.ApproverID),
		Approved:   ba.Approved,
		Comments:   ba.Comments,
		ActedAt:    timestamppb.New(ba.ActedAt),
	}

	// Add approver information if available
	if ba.Approver != nil {
		protoApproval.Approver = ba.Approver.ToProto()
	}

	return protoApproval
}

// FromProto populates a BookingApproval entity from a BookingApproval proto message
func (ba *BookingApproval) FromProto(proto *base.BookingApproval) {
	if proto == nil {
		return
	}

	ba.ApprovalID = int(proto.ApprovalId)
	ba.BookingID = int(proto.BookingId)
	ba.ApproverID = int(proto.ApproverId)
	ba.Approved = proto.Approved
	ba.Comments = proto.Comments

	if proto.ActedAt != nil {
		ba.ActedAt = proto.ActedAt.AsTime()
	}

	// Approver usually loaded from DB, not from proto
}

// RoomAvailability represents room availability for a specific date
type RoomAvailability struct {
	AvailabilityID int       `db:"availability_id"`
	RoomID         int       `db:"room_id"`
	Date           time.Time `db:"date"`
	IsAvailable    bool      `db:"is_available"`
}

// ToProto converts a RoomAvailability entity to a RoomAvailability proto message
func (ra *RoomAvailability) ToProto() *base.RoomAvailability {
	if ra == nil {
		return nil
	}

	return &base.RoomAvailability{
		AvailabilityId: int32(ra.AvailabilityID),
		RoomId:         int32(ra.RoomID),
		Date:           timestamppb.New(ra.Date),
		IsAvailable:    ra.IsAvailable,
	}
}

// FromProto populates a RoomAvailability entity from a RoomAvailability proto message
func (ra *RoomAvailability) FromProto(proto *base.RoomAvailability) {
	if proto == nil {
		return
	}

	ra.AvailabilityID = int(proto.AvailabilityId)
	ra.RoomID = int(proto.RoomId)

	if proto.Date != nil {
		ra.Date = proto.Date.AsTime()
	}

	ra.IsAvailable = proto.IsAvailable
}

// BookingRepository defines the methods for booking data access
// All methods accept context.Context as the first parameter
// This matches the real repository implementation and enables proper mocking/testing
type BookingRepository interface {
	Create(ctx context.Context, booking *Booking) error
	GetByID(ctx context.Context, id int) (*Booking, error)
	// Add other methods as needed for your usecases
}

// InvoiceRepository defines the methods for invoice data access
// All methods accept context.Context as the first parameter
type InvoiceRepository interface {
	CreateInvoice(ctx context.Context, invoice *Invoice) error
	GetInvoiceByID(ctx context.Context, id int) (*Invoice, error)
	GetInvoices(ctx context.Context, page, limit int) ([]Invoice, int, error)
	GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]Invoice, int, error)
	GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status InvoiceStatus, page, limit int) ([]Invoice, int, error)
	GetInvoicesByStatus(ctx context.Context, status InvoiceStatus, page, limit int) ([]Invoice, int, error)
	UpdateInvoice(ctx context.Context, invoice *Invoice) error
	AddInvoiceItem(ctx context.Context, item *InvoiceItem) error
	GetInvoiceItems(ctx context.Context, invoiceID int) ([]InvoiceItem, error)
}
