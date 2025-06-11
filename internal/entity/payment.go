package entity

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// PaymentStatus represents the status of a payment
type PaymentStatus string

// Payment method types
type PaymentMethod string

// Invoice status types
type InvoiceStatus string

const (
	// Payment statuses
	PaymentPending  PaymentStatus = "pending"
	PaymentVerified PaymentStatus = "verified"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
	PaymentExpired  PaymentStatus = "expired"

	// Payment methods
	PaymentMethodManual   PaymentMethod = "manual"
	PaymentMethodMidtrans PaymentMethod = "midtrans"

	// Invoice statuses
	InvoiceUnpaid        InvoiceStatus = "unpaid"
	InvoicePartiallyPaid InvoiceStatus = "partially_paid"
	InvoicePaid          InvoiceStatus = "paid"
)

// Payment represents a payment transaction
type Payment struct {
	ID             int           `json:"payment_id" db:"payment_id"`
	BookingID      int           `json:"booking_id" db:"booking_id"`
	TenantID       int           `json:"tenant_id" db:"tenant_id"`
	InvoiceID      int           `json:"invoice_id" db:"invoice_id"`
	Amount         float64       `json:"amount" db:"amount"`
	Status         PaymentStatus `json:"status" db:"status"`
	PaymentMethod  PaymentMethod `json:"payment_method" db:"payment_method"`
	PaymentChannel string        `json:"payment_channel" db:"payment_channel"`
	TransactionID  string        `json:"transaction_id" db:"transaction_id"`
	PaymentURL     string        `json:"payment_url" db:"payment_url"`
	PaymentDate    *time.Time    `json:"payment_date" db:"payment_date"`
	VerifiedAt     *time.Time    `json:"verified_at" db:"verified_at"`
	VerifiedBy     *int          `json:"verified_by" db:"verified_by"`
	Notes          string        `json:"notes" db:"notes"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
	Proof          *PaymentProof `json:"proof,omitempty"`
	Verifier       *User         `json:"verifier,omitempty"`
	Booking        *Booking      `json:"booking,omitempty"`
	Tenant         *Tenant       `json:"tenant,omitempty"`
	Invoice        *Invoice      `json:"invoice,omitempty"`
}

// PaymentProof represents proof of payment uploaded by tenants
type PaymentProof struct {
	ID                int        `json:"proof_id" db:"proof_id"`
	PaymentID         int        `json:"payment_id" db:"payment_id"`
	FileURL           string     `json:"file_url" db:"file_url"`
	FileName          string     `json:"file_name" db:"file_name"`
	FileType          string     `json:"file_type" db:"file_type"`
	ThumbnailURL      string     `json:"thumbnail_url" db:"thumbnail_url"`
	BankName          string     `json:"bank_name" db:"bank_name"`
	AccountNumber     string     `json:"account_number" db:"account_number"`
	AccountHolderName string     `json:"account_holder_name" db:"account_holder_name"`
	TransferDate      *time.Time `json:"transfer_date" db:"transfer_date"`
	Notes             string     `json:"notes" db:"notes"`
	UploadedAt        time.Time  `json:"uploaded_at" db:"uploaded_at"`
	// Image optimization fields
	ImageFormat     string `json:"image_format,omitempty" db:"image_format"`
	ImageSizeBytes  int    `json:"image_size_bytes,omitempty" db:"image_size_bytes"`
	Base64Thumbnail string `json:"base64_thumbnail,omitempty" db:"base64_thumbnail"`
}

// ManualPaymentParams represents parameters for creating manual payments
type ManualPaymentParams struct {
	BookingID         int
	TenantID          int
	InvoiceID         int
	Amount            float64
	PaymentChannel    string
	Notes             string
	FileName          string
	FileType          string
	Content           []byte
	ContentEncoding   string
	BankName          string
	AccountNumber     string
	AccountHolderName string
	TransferDate      time.Time
}

// MidtransCallback represents data received from Midtrans callback
type MidtransCallback struct {
	OrderID           string
	TransactionID     string
	StatusCode        string
	TransactionStatus string
	PaymentType       string
	GrossAmount       float64
	TransactionTime   time.Time
	SignatureKey      string
	RawNotification   string
}

// PaymentMethodEntity represents a payment method configuration
type PaymentMethodEntity struct {
	ID                int                  `json:"id"`
	Name              string               `json:"name"`
	DisplayName       string               `json:"display_name"`
	Description       string               `json:"description"`
	Enabled           bool                 `json:"enabled"`
	Category          string               `json:"category"`
	Type              string               `json:"type"`
	SupportedChannels []string             `json:"supported_channels"`
	Config            *PaymentMethodConfig `json:"config"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`
}

// PaymentMethodConfig represents configuration for a payment method
type PaymentMethodConfig struct {
	MinAmount            float64 `json:"min_amount"`
	MaxAmount            float64 `json:"max_amount"`
	Currency             string  `json:"currency"`
	RequiresVerification bool    `json:"requires_verification"`
	ProcessingTimeHours  int     `json:"processing_time_hours"`
	Instructions         string  `json:"instructions"`
}

// PaymentRepository defines the methods for payment data access
// Refactored: all methods now accept context.Context as the first parameter
// This matches the real repository implementation and enables proper mocking/testing
type PaymentRepository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByID(ctx context.Context, id int) (*Payment, error)
	GetAll(ctx context.Context, page, limit int) ([]Payment, int, error)
	GetByStatus(ctx context.Context, status PaymentStatus, page, limit int) ([]Payment, int, error)
	GetByTenantID(ctx context.Context, tenantID int, page, limit int) ([]Payment, int, error)
	GetByBookingID(ctx context.Context, bookingID int) ([]Payment, error)
	GetByInvoiceID(ctx context.Context, invoiceID int) ([]Payment, error)
	Update(ctx context.Context, payment *Payment) error
	Delete(ctx context.Context, id int) error

	// Payment proof operations
	CreateProof(ctx context.Context, proof *PaymentProof) error
	GetProofByPaymentID(ctx context.Context, paymentID int) (*PaymentProof, error)
	SavePaymentProof(ctx context.Context, proof *PaymentProof) error
	GetByTransactionID(ctx context.Context, transactionID string) (*Payment, error)
	GetByTenantIDAndStatus(ctx context.Context, tenantID int, status PaymentStatus, page, limit int) ([]Payment, int, error)

	// Invoice operations
	CreateInvoice(ctx context.Context, invoice *Invoice) error
	GetInvoiceByID(ctx context.Context, id int) (*Invoice, error)
	GetInvoices(ctx context.Context, page, limit int) ([]Invoice, int, error)
	GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]Invoice, int, error)
	GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status InvoiceStatus, page, limit int) ([]Invoice, int, error)
	GetInvoicesByStatus(ctx context.Context, status InvoiceStatus, page, limit int) ([]Invoice, int, error)
	UpdateInvoice(ctx context.Context, invoice *Invoice) error

	// Invoice items
	AddInvoiceItem(ctx context.Context, item *InvoiceItem) error
	GetInvoiceItems(ctx context.Context, invoiceID int) ([]InvoiceItem, error)
}

// PaymentService defines the business logic for payments
type PaymentService interface {
	CreatePayment(payment *Payment) error
	GetPayment(id int) (*Payment, error)
	GetPayments(status string, startDate, endDate *time.Time, page, limit int) ([]Payment, int, error)
	GetTenantPayments(tenantID int, status string, page, limit int) ([]Payment, int, error)
	UpdatePaymentStatus(id int, status string, verifiedBy int, notes string) (*Payment, error)
	DeletePayment(id int) error

	// Manual payment with proof upload
	UploadPaymentProof(proof *PaymentProof, imageContent []byte) error
	GetPaymentProof(paymentID int, format, encoding string, maxWidth, maxHeight int) (*PaymentProof, []byte, string, error)
	VerifyPayment(id int, approved bool, verifiedBy int, notes string) (*Payment, error)

	// Invoice management
	GetInvoice(id int) (*Invoice, error)
	GetInvoices(status string, startDate, endDate *time.Time, page, limit int) ([]Invoice, int, error)
	GetTenantInvoices(tenantID int, status string, page, limit int) ([]Invoice, int, error)
	GenerateInvoice(bookingID int, dueDate time.Time, notes string) (*Invoice, error)
	SendInvoiceReminder(invoiceID int, customMessage string) error
}

// TenantRepository interface for tenant operations
type TenantRepository interface {
	GetByID(ctx context.Context, id int) (*Tenant, error)
	GetByUserID(ctx context.Context, userID int) (*Tenant, error)
	Create(ctx context.Context, tenant *Tenant) error
	Update(ctx context.Context, tenant *Tenant) error
	// Add other methods as needed
}

// RoomRepository interface for room operations
type RoomRepository interface {
	GetByID(ctx context.Context, id int) (*Room, error)
	GetRooms(ctx context.Context, params RoomQueryParams) ([]Room, int, error)
	Create(ctx context.Context, room *Room) error
	Update(ctx context.Context, room *Room) error
	// Add other methods as needed
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	if p == nil {
		return nil
	}

	protoPayment := &base.Payment{
		PaymentId:      int32(p.ID),
		BookingId:      int32(p.BookingID),
		TenantId:       int32(p.TenantID),
		InvoiceId:      int32(p.InvoiceID),
		Amount:         p.Amount,
		Status:         string(p.Status),
		PaymentMethod:  string(p.PaymentMethod),
		PaymentChannel: p.PaymentChannel,
		TransactionId:  p.TransactionID,
		PaymentUrl:     p.PaymentURL,
		Notes:          p.Notes,
		CreatedAt:      timestamppb.New(p.CreatedAt),
		UpdatedAt:      timestamppb.New(p.UpdatedAt),
	}

	// Handle optional fields
	if p.PaymentDate != nil {
		protoPayment.PaymentDate = timestamppb.New(*p.PaymentDate)
	}

	if p.VerifiedAt != nil {
		protoPayment.VerifiedAt = timestamppb.New(*p.VerifiedAt)
	}

	if p.VerifiedBy != nil {
		protoPayment.VerifiedBy = int32(*p.VerifiedBy)
	}

	// Add relations
	if p.Proof != nil {
		protoPayment.Proof = p.Proof.ToProto()
	}

	if p.Verifier != nil {
		protoPayment.Verifier = p.Verifier.ToProto()
	}

	return protoPayment
}

// ToProto converts a PaymentProof entity to a PaymentProof proto message
func (pp *PaymentProof) ToProto() *base.PaymentProof {
	if pp == nil {
		return nil
	}

	protoProof := &base.PaymentProof{
		ProofId:           int32(pp.ID),
		PaymentId:         int32(pp.PaymentID),
		FileUrl:           pp.FileURL,
		FileName:          pp.FileName,
		FileType:          pp.FileType,
		ThumbnailUrl:      pp.ThumbnailURL,
		BankName:          pp.BankName,
		AccountNumber:     pp.AccountNumber,
		AccountHolderName: pp.AccountHolderName,
		Notes:             pp.Notes,
		UploadedAt:        timestamppb.New(pp.UploadedAt),
	}

	// Handle optional fields
	if pp.TransferDate != nil {
		protoProof.TransferDate = timestamppb.New(*pp.TransferDate)
	}

	return protoProof
}
