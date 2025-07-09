package entity

import (
	"encoding/base64"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// PaymentStatus represents the status of a payment
type PaymentStatus string

// Payment method types
type PaymentMethodType string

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
	PaymentMethodManual   PaymentMethodType = "manual"
	PaymentMethodMidtrans PaymentMethodType = "midtrans"

	// Invoice statuses
	InvoiceUnpaid        InvoiceStatus = "unpaid"
	InvoicePartiallyPaid InvoiceStatus = "partially_paid"
	InvoicePaid          InvoiceStatus = "paid"
)

// Payment represents a payment transaction
type Payment struct {
	ID                int               `json:"payment_id" db:"payment_id"`
	BookingID         int               `json:"booking_id" db:"booking_id"`
	TenantID          int               `json:"tenant_id" db:"tenant_id"`
	InvoiceID         int               `json:"invoice_id" db:"invoice_id"`
	Amount            float64           `json:"amount" db:"amount"`
	Status            PaymentStatus     `json:"status" db:"status"`
	PaymentMethod     PaymentMethodType `json:"payment_method" db:"payment_method"`
	PaymentChannel    string            `json:"payment_channel" db:"payment_channel"`
	TransactionID     string            `json:"transaction_id" db:"transaction_id"`
	PaymentURL        string            `json:"payment_url" db:"payment_url"`
	PaymentDate       *time.Time        `json:"payment_date" db:"payment_date"`
	VerifiedAt        *time.Time        `json:"verified_at" db:"verified_at"`
	VerifiedBy        int               `json:"verified_by" db:"verified_by"`
	VerifiedByUserID  *int              `json:"verified_by_user_id" db:"verified_by_user_id"`
	VerifiedByRole    string            `json:"verified_by_role" db:"verified_by_role"`
	VerificationNotes string            `json:"verification_notes" db:"verification_notes"`
	Notes             string            `json:"notes" db:"notes"`
	CreatedAt         time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at" db:"updated_at"`
	MidtransToken     string            `json:"midtrans_token,omitempty" db:"midtrans_token"`
	RedirectURL       string            `json:"redirect_url,omitempty" db:"midtrans_redirect_url"`
	Proof             *PaymentProof     `json:"proof,omitempty"`
	Verifier          *User             `json:"verifier,omitempty"`
	Booking           *Booking          `json:"booking,omitempty"`
	Tenant            *Tenant           `json:"tenant,omitempty"`
	Invoice           *Invoice          `json:"invoice,omitempty"`
}

// PaymentProof represents proof of payment uploaded by tenants
// All image content is now stored directly in the database (image_content)
type PaymentProof struct {
	ID                int        `json:"proof_id" db:"proof_id"`
	PaymentID         int        `json:"payment_id" db:"payment_id"`
	FileURL           string     `json:"file_url" db:"file_url"` // Deprecated: unused, always empty for payment proofs
	FileName          string     `json:"file_name" db:"file_name"`
	FileType          string     `json:"file_type" db:"file_type"`
	ThumbnailURL      string     `json:"thumbnail_url" db:"thumbnail_url"` // Deprecated: unused, always empty for payment proofs
	BankName          string     `json:"bank_name" db:"bank_name"`
	AccountNumber     string     `json:"account_number" db:"account_number"`
	AccountHolderName string     `json:"account_holder_name" db:"account_holder_name"`
	TransferDate      *time.Time `json:"transfer_date" db:"transfer_date"`
	Notes             string     `json:"notes" db:"notes"`
	UploadedAt        time.Time  `json:"uploaded_at" db:"uploaded_at"`
	ContentEncoding   string     `json:"content_encoding,omitempty" db:"content_encoding"`
	// Image optimization fields
	ImageFormat     string `json:"image_format,omitempty" db:"image_format"`
	ImageSizeBytes  int    `json:"image_size_bytes,omitempty" db:"image_size_bytes"`
	Base64Thumbnail string `json:"base64_thumbnail,omitempty" db:"base64_thumbnail"`
	// Image content is stored in DB as bytes
	ImageContent []byte `json:"image_content,omitempty" db:"image_content"` // Store and load from DB
}

// Invoice represents a payment invoice
type Invoice struct {
	ID                int           `json:"invoice_id" db:"invoice_id"`
	BookingID         int           `json:"booking_id" db:"booking_id"`
	TenantID          int           `json:"tenant_id" db:"tenant_id"`
	InvoiceNumber     string        `json:"invoice_number" db:"invoice_number"`
	TotalAmount       float64       `json:"total_amount" db:"total_amount"`
	Status            InvoiceStatus `json:"status" db:"status"`
	IssueDate         time.Time     `json:"issue_date" db:"issue_date"`
	DueDate           time.Time     `json:"due_date" db:"due_date"`
	PaidDate          *time.Time    `json:"paid_date,omitempty" db:"paid_date"`
	Notes             string        `json:"notes" db:"notes"`
	CreatedAt         time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at" db:"updated_at"`
	PaymentMethod     string        `json:"payment_method" db:"payment_method"`
	MidtransPaymentID string        `json:"midtrans_payment_id,omitempty" db:"midtrans_payment_id"`
	ReceiptURL        string        `json:"receipt_url,omitempty" db:"receipt_url"`
	Booking           *Booking      `json:"booking,omitempty"`
	Tenant            *Tenant       `json:"tenant,omitempty"`
	Items             []InvoiceItem `json:"items,omitempty"`
}

// InvoiceItem represents an item in an invoice
type InvoiceItem struct {
	ID          int       `json:"item_id" db:"item_id"`
	InvoiceID   int       `json:"invoice_id" db:"invoice_id"`
	Description string    `json:"description" db:"description"`
	Quantity    int       `json:"quantity" db:"quantity"`
	UnitPrice   float64   `json:"unit_price" db:"unit_price"`
	Total       float64   `json:"total" db:"total"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// MidtransToken represents a generated Midtrans token for payment
type MidtransToken struct {
	ID          int       `json:"id" db:"token_id"`
	BookingID   int       `json:"booking_id" db:"booking_id"`
	InvoiceID   int       `json:"invoice_id" db:"invoice_id"`
	Token       string    `json:"token" db:"token"`
	RedirectURL string    `json:"redirect_url" db:"redirect_url"`
	ExpiryTime  time.Time `json:"expiry_time" db:"expiry_time"`
	IsUsed      bool      `json:"is_used" db:"is_used"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// MidtransCallback represents data received from Midtrans webhook
type MidtransCallback struct {
	OrderID           string    `json:"order_id"`
	TransactionID     string    `json:"transaction_id"`
	StatusCode        string    `json:"status_code"`
	TransactionStatus string    `json:"transaction_status"`
	PaymentType       string    `json:"payment_type"`
	GrossAmount       float64   `json:"gross_amount"`
	TransactionTime   time.Time `json:"transaction_time"`
	SignatureKey      string    `json:"signature_key"`
	RawNotification   string    `json:"raw_notification"` // Raw JSON for logging
}

// ManualPaymentParams encapsulates parameters for creating a manual payment
type ManualPaymentParams struct {
	BookingID         int       `json:"booking_id"`
	TenantID          int       `json:"tenant_id"`
	InvoiceID         int       `json:"invoice_id"`
	Amount            float64   `json:"amount"`
	PaymentChannel    string    `json:"payment_channel"`
	Notes             string    `json:"notes"`
	FileName          string    `json:"file_name"`
	FileType          string    `json:"file_type"`
	Content           []byte    `json:"content"`
	BankName          string    `json:"bank_name"`
	AccountNumber     string    `json:"account_number"`
	AccountHolderName string    `json:"account_holder_name"`
	TransferDate      time.Time `json:"transfer_date"`
	ContentEncoding   string    `json:"content_encoding"`
}

// PaymentMethodEntity represents available payment methods
type PaymentMethodEntity struct {
	ID                int                  `json:"method_id" db:"method_id"`
	Name              string               `json:"name" db:"name"`
	DisplayName       string               `json:"display_name" db:"display_name"`
	Description       string               `json:"description" db:"description"`
	Enabled           bool                 `json:"enabled" db:"enabled"`
	Category          string               `json:"category" db:"category"` // "online", "manual"
	Type              string               `json:"type" db:"type"`         // "midtrans", "manual_transfer", "bank_transfer"
	SupportedChannels []string             `json:"supported_channels" db:"supported_channels"`
	Config            *PaymentMethodConfig `json:"config,omitempty"`
	CreatedAt         time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at" db:"updated_at"`
}

// PaymentMethod represents a payment method available in the system
type PaymentMethod struct {
	MethodID          int                  `json:"method_id" db:"method_id"`
	Name              string               `json:"name" db:"name"`
	DisplayName       string               `json:"display_name" db:"display_name"`
	Description       string               `json:"description" db:"description"`
	Enabled           bool                 `json:"enabled" db:"enabled"`
	Category          string               `json:"category" db:"category"` // "online", "manual"
	Type              string               `json:"type" db:"type"`         // "midtrans", "manual_transfer", "bank_transfer"
	SupportedChannels []string             `json:"supported_channels" db:"supported_channels"`
	Config            *PaymentMethodConfig `json:"config,omitempty"`
	CreatedAt         time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at" db:"updated_at"`
}

// PaymentMethodConfig represents configuration for a payment method
type PaymentMethodConfig struct {
	MinAmount            float64  `json:"min_amount" db:"min_amount"`
	MaxAmount            float64  `json:"max_amount" db:"max_amount"`
	Currency             string   `json:"currency" db:"currency"`
	SupportedBanks       []string `json:"supported_banks" db:"supported_banks"`
	RequiresVerification bool     `json:"requires_verification" db:"requires_verification"`
	ProcessingTimeHours  int      `json:"processing_time_hours" db:"processing_time_hours"`
	Instructions         string   `json:"instructions" db:"instructions"`
}

// PaymentLink represents a payment link
type PaymentLink struct {
	ID        int       `json:"link_id" db:"link_id"`
	PaymentID int       `json:"payment_id" db:"payment_id"`
	URL       string    `json:"url" db:"url"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Status    string    `json:"status" db:"status"` // "active", "expired", "used"
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CallbackItem represents key-value pairs from callback data
type CallbackItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EnhancedPayment extends Payment with additional fields for enhanced functionality
type EnhancedPayment struct {
	*Payment
	Items          []PaymentItem          `json:"items,omitempty"`
	PaymentLink    *PaymentLink           `json:"payment_link,omitempty"`
	ProcessingInfo map[string]interface{} `json:"processing_info,omitempty"`
}

// PaymentItem represents an item for payment request
type PaymentItem struct {
	ID          int     `json:"id"`
	PaymentID   int     `json:"payment_id"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
}

// ToProto converts a PaymentItem to proto format
func (item *PaymentItem) ToProto() *base.PaymentItem {
	if item == nil {
		return nil
	}
	return &base.PaymentItem{
		ItemId:      int32(item.ID),
		PaymentId:   int32(item.PaymentID),
		Description: item.Description,
		Amount:      item.Amount,
		Category:    item.Category,
	}
}

// PaymentInitiation represents the parameters needed to start a payment
type PaymentInitiation struct {
	BookingID     int     `json:"booking_id"`
	InvoiceID     int     `json:"invoice_id"`
	TenantID      int     `json:"tenant_id"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
}

// MidtransTransactionStatus represents status from Midtrans
type MidtransTransactionStatus string

const (
	MidtransStatusPending    MidtransTransactionStatus = "pending"
	MidtransStatusCapture    MidtransTransactionStatus = "capture"
	MidtransStatusSettlement MidtransTransactionStatus = "settlement"
	MidtransStatusDeny       MidtransTransactionStatus = "deny"
	MidtransStatusCancel     MidtransTransactionStatus = "cancel"
	MidtransStatusExpire     MidtransTransactionStatus = "expire"
	MidtransStatusFailure    MidtransTransactionStatus = "failure"
)

// MidtransTransaction represents a transaction response from Midtrans
type MidtransTransaction struct {
	OrderID           string                    `json:"order_id"`
	TransactionStatus MidtransTransactionStatus `json:"transaction_status"`
	PaymentType       string                    `json:"payment_type"`
	GrossAmount       string                    `json:"gross_amount"`
	FraudStatus       string                    `json:"fraud_status"`
	TransactionTime   string                    `json:"transaction_time"`
	StatusCode        string                    `json:"status_code"`
	StatusMessage     string                    `json:"status_message"`
	MerchantID        string                    `json:"merchant_id"`
	SignatureKey      string                    `json:"signature_key"`
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	return p.ToProtoWithImageContent(true)
}

// ToProto converts a PaymentProof entity to a PaymentProof proto message
func (pp *PaymentProof) ToProto() *base.PaymentProof {
	return pp.ToProtoWithImageContent(true)
}

// ToProtoWithImageContent converts a PaymentProof entity to a PaymentProof proto message
// with optional image content inclusion (for performance optimization)
func (pp *PaymentProof) ToProtoWithImageContent(includeImageContent bool) *base.PaymentProof {
	if pp == nil {
		return nil
	}

	protoProof := &base.PaymentProof{
		ProofId:           int32(pp.ID),
		PaymentId:         int32(pp.PaymentID),
		FileName:          pp.FileName,
		FileType:          pp.FileType,
		FileUrl:           pp.FileURL,
		UploadedAt:        timestamppb.New(pp.UploadedAt),
		ContentEncoding:   pp.ContentEncoding,
		BankName:          pp.BankName,
		AccountNumber:     pp.AccountNumber,
		AccountHolderName: pp.AccountHolderName,
		ThumbnailUrl:      pp.ThumbnailURL,
	}

	if pp.TransferDate != nil {
		protoProof.TransferDate = timestamppb.New(*pp.TransferDate)
	}

	// Include image content only when requested (for single payment details, not lists)
	if includeImageContent {
		if len(pp.ImageContent) > 0 {
			protoProof.ImageContent = pp.ImageContent
			// Always provide base64 content for web preview regardless of original encoding
			protoProof.Base64Content = base64.StdEncoding.EncodeToString(pp.ImageContent)
		} else if pp.Base64Thumbnail != "" {
			// Fallback to thumbnail if main image content is not available
			protoProof.Base64Content = pp.Base64Thumbnail
		}
	}
	// When includeImageContent is false, ImageContent and Base64Content will be empty (lightweight response)

	return protoProof
}

// ToProto converts an Invoice entity to an Invoice proto message
func (i *Invoice) ToProto() *base.Invoice {
	if i == nil {
		return nil
	}
	protoInvoice := &base.Invoice{
		InvoiceId:         int32(i.ID),
		BookingId:         int32(i.BookingID),
		TenantId:          int32(i.TenantID),
		InvoiceNo:         i.InvoiceNumber, // Fixed: InvoiceNumber -> InvoiceNo
		TotalAmount:       i.TotalAmount,
		Status:            string(i.Status),
		DueDate:           timestamppb.New(i.DueDate),
		Notes:             i.Notes,
		CreatedAt:         timestamppb.New(i.CreatedAt),
		UpdatedAt:         timestamppb.New(i.UpdatedAt),
		MidtransPaymentId: i.MidtransPaymentID,
		// Remove unsupported fields: PaymentMethod, IssueDate, ReceiptUrl
	}

	if i.PaidDate != nil {
		protoInvoice.PaidAt = timestamppb.New(*i.PaidDate) // Fixed: PaidDate -> PaidAt
	}
	// Convert items
	for _, item := range i.Items {
		protoInvoice.Items = append(protoInvoice.Items, &base.InvoiceItem{
			ItemId:      int32(item.ID),
			InvoiceId:   int32(item.InvoiceID),
			Description: item.Description,
			Quantity:    int32(item.Quantity),
			UnitPrice:   item.UnitPrice,
			Total:       item.Total,
			// Remove unsupported CreatedAt field
		})
	}

	return protoInvoice
}

// ToProto converts an InvoiceItem entity to an InvoiceItem proto message
func (ii *InvoiceItem) ToProto() *base.InvoiceItem {
	if ii == nil {
		return nil
	}

	return &base.InvoiceItem{
		ItemId:      int32(ii.ID),
		InvoiceId:   int32(ii.InvoiceID),
		Description: ii.Description,
		Quantity:    int32(ii.Quantity),
		UnitPrice:   ii.UnitPrice,
		Total:       ii.Total,
	}
}

// ToProto converts PaymentMethodEntity to proto
func (pm *PaymentMethodEntity) ToProto() *base.PaymentMethod {
	if pm == nil {
		return nil
	}

	protoMethod := &base.PaymentMethod{
		MethodId:          int32(pm.ID),
		Name:              pm.Name,
		DisplayName:       pm.DisplayName,
		Description:       pm.Description,
		Enabled:           pm.Enabled,
		Category:          pm.Category,
		Type:              pm.Type,
		SupportedChannels: pm.SupportedChannels,
		CreatedAt:         timestamppb.New(pm.CreatedAt),
		UpdatedAt:         timestamppb.New(pm.UpdatedAt),
	}

	if pm.Config != nil {
		protoMethod.Config = pm.Config.ToProto()
	}

	return protoMethod
}

// ToProto converts PaymentMethod entity to proto message
func (pm *PaymentMethod) ToProto() *base.PaymentMethod {
	protoMethod := &base.PaymentMethod{
		MethodId:          int32(pm.MethodID),
		Name:              pm.Name,
		DisplayName:       pm.DisplayName,
		Description:       pm.Description,
		Enabled:           pm.Enabled,
		Category:          pm.Category,
		Type:              pm.Type,
		SupportedChannels: pm.SupportedChannels,
		CreatedAt:         timestamppb.New(pm.CreatedAt),
		UpdatedAt:         timestamppb.New(pm.UpdatedAt),
	}

	if pm.Config != nil {
		protoMethod.Config = &base.PaymentMethodConfig{
			MinAmount:            pm.Config.MinAmount,
			MaxAmount:            pm.Config.MaxAmount,
			Currency:             pm.Config.Currency,
			SupportedBanks:       pm.Config.SupportedBanks,
			RequiresVerification: pm.Config.RequiresVerification,
			ProcessingTimeHours:  int32(pm.Config.ProcessingTimeHours),
			Instructions:         pm.Config.Instructions,
		}
	}

	return protoMethod
}

// ToProto converts PaymentMethodConfig to proto
func (pmc *PaymentMethodConfig) ToProto() *base.PaymentMethodConfig {
	if pmc == nil {
		return nil
	}

	return &base.PaymentMethodConfig{
		MinAmount:            pmc.MinAmount,
		MaxAmount:            pmc.MaxAmount,
		Currency:             pmc.Currency,
		SupportedBanks:       pmc.SupportedBanks,
		RequiresVerification: pmc.RequiresVerification,
		ProcessingTimeHours:  int32(pmc.ProcessingTimeHours),
		Instructions:         pmc.Instructions,
	}
}

// ToProto converts PaymentLink to proto
func (pl *PaymentLink) ToProto() *base.PaymentLink {
	if pl == nil {
		return nil
	}

	return &base.PaymentLink{
		LinkId:    int32(pl.ID),
		PaymentId: int32(pl.PaymentID),
		Url:       pl.URL,
		Token:     pl.Token,
		ExpiresAt: timestamppb.New(pl.ExpiresAt),
		Status:    pl.Status,
		CreatedAt: timestamppb.New(pl.CreatedAt),
	}
}

// Enhanced ToProto for Payment with additional fields
func (p *Payment) ToEnhancedProto() *base.Payment {
	if p == nil {
		return nil
	}

	protoPayment := p.ToProto()

	// Add enhanced fields
	protoPayment.MidtransToken = p.MidtransToken
	protoPayment.MidtransRedirectUrl = p.RedirectURL

	return protoPayment
}

// Enhanced ToProto for Invoice with additional fields
func (i *Invoice) ToEnhancedProto() *base.Invoice {
	if i == nil {
		return nil
	}

	protoInvoice := i.ToProto()

	// Add additional mapping for enhanced fields
	protoInvoice.Amount = i.TotalAmount // Map total_amount to amount field

	return protoInvoice
}

// ToProto converts EnhancedInvoice to proto
func (ei *EnhancedInvoice) ToProto() *base.Invoice {
	if ei == nil || ei.Invoice == nil {
		return nil
	}

	protoInvoice := ei.Invoice.ToProto()

	// Add tenant information
	if ei.TenantInfo != nil {
		protoInvoice.Tenant = ei.TenantInfo.ToProto()
	}

	// Add booking information
	if ei.BookingInfo != nil {
		protoInvoice.Booking = ei.BookingInfo.ToProto()
	}

	// Add room information through booking
	if ei.RoomInfo != nil && ei.BookingInfo != nil {
		ei.BookingInfo.Room = ei.RoomInfo
		protoInvoice.Booking = ei.BookingInfo.ToProto()
	}

	// Add payments if available
	if len(ei.Payments) > 0 {
		protoInvoice.Payments = make([]*base.Payment, len(ei.Payments))
		for idx, payment := range ei.Payments {
			protoInvoice.Payments[idx] = payment.ToProto()
		}
	}

	return protoInvoice
}

// Enhanced payment method types constants (additional to existing ones)
const (
	// Enhanced payment method types
	PaymentMethodMidtransBCA     PaymentMethodType = "midtrans_bca"
	PaymentMethodMidtransBNI     PaymentMethodType = "midtrans_bni"
	PaymentMethodMidtransMandiri PaymentMethodType = "midtrans_mandiri"
	PaymentMethodMidtransGopay   PaymentMethodType = "midtrans_gopay"
	PaymentMethodMidtransQRIS    PaymentMethodType = "midtrans_qris"
	PaymentMethodCreditCard      PaymentMethodType = "credit_card"
	PaymentMethodBankTransfer    PaymentMethodType = "bank_transfer"
	PaymentMethodCash            PaymentMethodType = "cash"
	PaymentMethodManualUpload    PaymentMethodType = "manual_upload"
)

// Enhanced payment status constants
const (
	// Additional payment statuses
	PaymentSuccess         PaymentStatus = "success"
	PaymentWaitingApproval PaymentStatus = "waiting_approval"
	PaymentCancelled       PaymentStatus = "cancelled"
)

// Enhanced invoice status constants
const (
	// Additional invoice statuses
	InvoiceOverdue   InvoiceStatus = "overdue"
	InvoiceCancelled InvoiceStatus = "cancelled"
)

// PaymentSummary represents a summary of payment information
type PaymentSummary struct {
	TotalAmount   float64    `json:"total_amount"`
	PaidAmount    float64    `json:"paid_amount"`
	PendingAmount float64    `json:"pending_amount"`
	PaymentStatus string     `json:"payment_status"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	LastPaymentAt *time.Time `json:"last_payment_at,omitempty"`
}

// GetPaymentMethodsRequest represents request for getting payment methods
type GetPaymentMethodsRequest struct {
	EnabledOnly bool   `json:"enabled_only"`
	Category    string `json:"category"` // "online", "manual", "all"
}

// CreateManualPaymentResponse represents response for manual payment creation
type CreateManualPaymentResponse struct {
	Payment   *Payment      `json:"payment"`
	Proof     *PaymentProof `json:"proof,omitempty"`
	UploadURL string        `json:"upload_url,omitempty"`
}

// VerifyManualPaymentRequest represents request for payment verification
type VerifyManualPaymentRequest struct {
	PaymentID         int       `json:"payment_id"`
	VerifierID        int       `json:"verifier_id"`
	Approved          bool      `json:"approved"`
	VerificationNotes string    `json:"verification_notes"`
	VerifiedAt        time.Time `json:"verified_at"`
}

// HandleMidtransCallbackRequest represents Midtrans callback request
type HandleMidtransCallbackRequest struct {
	OrderID           string         `json:"order_id"`
	StatusCode        string         `json:"status_code"`
	TransactionStatus string         `json:"transaction_status"`
	TransactionID     string         `json:"transaction_id"`
	PaymentType       string         `json:"payment_type"`
	GrossAmount       float64        `json:"gross_amount"`
	SignatureKey      string         `json:"signature_key"`
	TransactionTime   time.Time      `json:"transaction_time"`
	FraudStatus       string         `json:"fraud_status"`
	CallbackData      []CallbackItem `json:"callback_data"`
}

// GenerateInvoiceWithMidtransRequest represents request for generating invoice with Midtrans
type GenerateInvoiceWithMidtransRequest struct {
	BookingID      int                  `json:"booking_id"`
	TenantID       int                  `json:"tenant_id"`
	DueDate        time.Time            `json:"due_date"`
	Notes          string               `json:"notes"`
	Items          []InvoiceItem        `json:"items"`
	EnableMidtrans bool                 `json:"enable_midtrans"`
	PaymentType    string               `json:"payment_type"`
	MethodConfig   *PaymentMethodConfig `json:"method_config,omitempty"`
}

// GenerateInvoiceWithMidtransResponse represents response for invoice generation
type GenerateInvoiceWithMidtransResponse struct {
	Invoice             *Invoice     `json:"invoice"`
	MidtransToken       string       `json:"midtrans_token,omitempty"`
	MidtransRedirectURL string       `json:"midtrans_redirect_url,omitempty"`
	PaymentURL          string       `json:"payment_url,omitempty"`
	PaymentLink         *PaymentLink `json:"payment_link,omitempty"`
}

type MidtransSnapToken struct {
	TokenID     int        `json:"token_id" db:"token_id"`
	BookingID   int        `json:"booking_id" db:"booking_id"`
	InvoiceID   int        `json:"invoice_id" db:"invoice_id"`
	Token       string     `json:"token" db:"token"`
	RedirectURL string     `json:"redirect_url" db:"redirect_url"`
	ExpiryTime  *time.Time `json:"expiry_time" db:"expiry_time"`
	IsUsed      bool       `json:"is_used" db:"is_used"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// Enhanced payment entities for new functionality

// PaymentWithProof represents a payment with enhanced proof details

// EnhancedInvoice represents an invoice with complete tenant, booking, room, and payment information
type EnhancedInvoice struct {
	*Invoice                     // Embedded invoice
	TenantInfo    *Tenant        `json:"tenant_info,omitempty"`
	BookingInfo   *Booking       `json:"booking_info,omitempty"`
	RoomInfo      *Room          `json:"room_info,omitempty"`
	Payments      []Payment      `json:"payments,omitempty"`
	PaymentProofs []PaymentProof `json:"payment_proofs,omitempty"`
}

// ImageMetadata contains image-specific metadata
type ImageMetadata struct {
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Format    string `json:"format"`
	SizeBytes int    `json:"size_bytes"`
}

// PaymentProofMetadata contains metadata about payment proof images
type PaymentProofMetadata struct {
	ProofID       int            `json:"proof_id"`
	FileName      string         `json:"file_name"`
	FileType      string         `json:"file_type"`
	FileSizeBytes int            `json:"file_size_bytes"`
	ImageMetadata *ImageMetadata `json:"image_metadata,omitempty"`
	UploadedAt    time.Time      `json:"uploaded_at"`
	HasThumbnail  bool           `json:"has_thumbnail"`
	ThumbnailURL  string         `json:"thumbnail_url,omitempty"`
	FullImageURL  string         `json:"full_image_url,omitempty"`
}

// ManualPaymentVerificationResult represents the result of manual payment verification
type ManualPaymentVerificationResult struct {
	PaymentID        int           `json:"payment_id"`
	PreviousStatus   PaymentStatus `json:"previous_status"`
	NewStatus        PaymentStatus `json:"new_status"`
	VerifiedBy       int           `json:"verified_by"`
	VerifiedAt       time.Time     `json:"verified_at"`
	VerificationNote string        `json:"verification_note"`
	InvoiceUpdated   bool          `json:"invoice_updated"`
	InvoiceStatus    InvoiceStatus `json:"invoice_status,omitempty"`
}

// PaymentVerificationRequest represents a payment verification request
type PaymentVerificationRequest struct {
	PaymentID         int    `json:"payment_id"`
	Approved          bool   `json:"approved"`
	VerifierID        int    `json:"verifier_id"`
	VerificationNotes string `json:"verification_notes"`
}

// BulkPaymentVerificationRequest represents bulk payment verification
type BulkPaymentVerificationRequest struct {
	PaymentIDs        []int  `json:"payment_ids"`
	Approved          bool   `json:"approved"`
	VerifierID        int    `json:"verifier_id"`
	VerificationNotes string `json:"verification_notes"`
}

// PaymentStatistics represents manual payment statistics for admin dashboard
type PaymentStatistics struct {
	PendingCount           int       `json:"pending_count"`
	VerifiedCount          int       `json:"verified_count"`
	RejectedCount          int       `json:"rejected_count"`
	TotalVerifiedAmount    float64   `json:"total_verified_amount"`
	AverageProcessingHours float64   `json:"average_processing_hours"`
	DaysBack               int       `json:"days_back"`
	LastUpdated            time.Time `json:"last_updated"`
	// Additional fields for enhanced admin functionality
	TotalPayments         int                   `json:"total_payments"`
	ManualPaymentsCount   int                   `json:"manual_payments_count"`
	MidtransPaymentsCount int                   `json:"midtrans_payments_count"`
	TotalAmount           float64               `json:"total_amount"`
	VerifiedAmount        float64               `json:"verified_amount"`
	PendingAmount         float64               `json:"pending_amount"`
	FailedAmount          float64               `json:"failed_amount"`
	AverageAmount         float64               `json:"average_amount"`
	SuccessRate           float64               `json:"success_rate"`
	StatusBreakdown       map[PaymentStatus]int `json:"status_breakdown"`
	MethodBreakdown       map[string]int        `json:"method_breakdown"` // Changed to string to avoid map key type issue
	ChannelBreakdown      map[string]int        `json:"channel_breakdown"`
	DailyStats            []DailyPaymentStats   `json:"daily_stats"`
	DateRange             DateRange             `json:"date_range"`
}

// ManualPaymentStats represents statistics specifically for manual payments
type ManualPaymentStats struct {
	PendingCount           int       `json:"pending_count"`
	VerifiedCount          int       `json:"verified_count"`
	RejectedCount          int       `json:"rejected_count"`
	TotalVerifiedAmount    float64   `json:"total_verified_amount"`
	AverageProcessingHours float64   `json:"average_processing_hours"`
	DaysBack               int       `json:"days_back"`
	LastUpdated            time.Time `json:"last_updated"`
	OldestPendingDays      int       `json:"oldest_pending_days"`
	AverageWaitingDays     float64   `json:"average_waiting_days"`
	TotalWithProof         int       `json:"total_with_proof"`
	ProofUploadRate        float64   `json:"proof_upload_rate"`
	// Additional fields needed by admin usecase
	TotalCount            int       `json:"total_count"`
	AverageProcessingTime float64   `json:"average_processing_time"`
	VerificationRate      float64   `json:"verification_rate"`
	DateRange             DateRange `json:"date_range"`
}

// DailyPaymentStats represents daily payment statistics
type DailyPaymentStats struct {
	Date          time.Time `json:"date"`
	TotalPayments int       `json:"total_payments"`
	TotalAmount   float64   `json:"total_amount"`
	VerifiedCount int       `json:"verified_count"`
	PendingCount  int       `json:"pending_count"`
	FailedCount   int       `json:"failed_count"`
}

// BulkVerifyPaymentResult represents the result of a single payment verification in bulk operation
type BulkVerifyPaymentResult struct {
	PaymentID    int                              `json:"payment_id"`
	Success      bool                             `json:"success"`
	Error        string                           `json:"error,omitempty"`
	ErrorMessage string                           `json:"error_message,omitempty"` // Alias for Error
	Result       *ManualPaymentVerificationResult `json:"result,omitempty"`
	Payment      *Payment                         `json:"payment,omitempty"`
	Invoice      *Invoice                         `json:"invoice,omitempty"`
}

// DateRange represents a date range for queries
type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	From      time.Time `json:"from"` // Alias for StartDate
	To        time.Time `json:"to"`   // Alias for EndDate
}

// BulkVerifyResult represents the result of bulk payment verification
type BulkVerifyResult struct {
	SuccessCount   int                       `json:"success_count"`
	FailureCount   int                       `json:"failure_count"`
	TotalProcessed int                       `json:"total_processed"`
	Results        []BulkVerifyPaymentResult `json:"results"`
}

// PendingManualPayment represents a manual payment awaiting verification with enriched data
type PendingManualPayment struct {
	Payment       Payment               `json:"payment"`
	ProofMetadata *PaymentProofMetadata `json:"proof_metadata,omitempty"`
	Tenant        *Tenant               `json:"tenant,omitempty"`
	Booking       *Booking              `json:"booking,omitempty"`
	Invoice       *Invoice              `json:"invoice,omitempty"`
	DaysWaiting   int                   `json:"days_waiting"`
	Priority      string                `json:"priority"` // "high", "medium", "low"
}

// AdminPaymentDetails represents detailed payment information for admin view
type AdminPaymentDetails struct {
	Payment       Payment               `json:"payment"`
	ProofMetadata *PaymentProofMetadata `json:"proof_metadata,omitempty"`
	Tenant        *Tenant               `json:"tenant"`
	Booking       *Booking              `json:"booking,omitempty"`
	Invoice       *Invoice              `json:"invoice,omitempty"`
	Verifier      *User                 `json:"verifier,omitempty"`
}

// PaymentProofDetails represents detailed payment proof information
type PaymentProofDetails struct {
	Payment       Payment               `json:"payment"`
	Proof         *PaymentProof         `json:"proof"`
	ProofMetadata *PaymentProofMetadata `json:"proof_metadata"`
	ImageData     []byte                `json:"image_data,omitempty"`
	ThumbnailData []byte                `json:"thumbnail_data,omitempty"`
	Metadata      *PaymentProofMetadata `json:"metadata,omitempty"`     // Alias for backward compatibility
	FileContent   []byte                `json:"file_content,omitempty"` // Alias for image_data
	FileSize      int                   `json:"file_size,omitempty"`    // For file size information
}

// AdminInvoiceDetails represents detailed invoice information for admin view
type AdminInvoiceDetails struct {
	Invoice       *Invoice       `json:"invoice"`
	Tenant        *Tenant        `json:"tenant"`
	Booking       *Booking       `json:"booking,omitempty"`
	Payments      []Payment      `json:"payments"`
	PaymentProofs []PaymentProof `json:"payment_proofs,omitempty"`
	TotalPaid     float64        `json:"total_paid"`
	PendingAmount float64        `json:"pending_amount"`
}

// PaymentAuditEntry represents an audit log entry for payment operations

// AdminActionLog represents an admin action log entry
type AdminActionLog struct {
	ID           int                    `json:"id"`
	AdminID      int                    `json:"admin_id"`
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   int                    `json:"resource_id"`
	Details      map[string]interface{} `json:"details,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	AdminName    string                 `json:"admin_name,omitempty"`
}

// PaymentTrends represents payment trend data
type PaymentTrends struct {
	Period  string                  `json:"period"`
	Data    []PaymentTrendDataPoint `json:"data"`
	Summary PaymentTrendSummary     `json:"summary"`
}

// PaymentTrendDataPoint represents a single data point in payment trends
type PaymentTrendDataPoint struct {
	Date          time.Time `json:"date"`
	TotalPayments int       `json:"total_payments"`
	TotalAmount   float64   `json:"total_amount"`
	SuccessRate   float64   `json:"success_rate"`
}

// PaymentTrendSummary represents summary data for payment trends
type PaymentTrendSummary struct {
	TotalGrowth   float64 `json:"total_growth"`
	AmountGrowth  float64 `json:"amount_growth"`
	AverageAmount float64 `json:"average_amount"`
}

// PaymentReport represents a generated payment report
type PaymentReport struct {
	ReportID    string       `json:"report_id"`
	ReportType  string       `json:"report_type"`
	Parameters  ReportParams `json:"parameters"`
	Data        interface{}  `json:"data"`
	GeneratedAt time.Time    `json:"generated_at"`
	GeneratedBy int          `json:"generated_by"`
}

// ReportParams represents parameters for report generation
type ReportParams struct {
	StartDate     *time.Time `json:"start_date,omitempty"`
	EndDate       *time.Time `json:"end_date,omitempty"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	Status        string     `json:"status,omitempty"`
	TenantID      *int       `json:"tenant_id,omitempty"`
	Format        string     `json:"format,omitempty"`
}

// GetTenantPaymentsWithProofRequest represents request for getting tenant payments with proof
type GetTenantPaymentsWithProofRequest struct {
	TenantID              int        `json:"tenant_id"`
	Status                string     `json:"status,omitempty"`
	PaymentMethod         string     `json:"payment_method,omitempty"`
	PaymentChannel        string     `json:"payment_channel,omitempty"`
	DateFrom              *time.Time `json:"date_from,omitempty"`
	DateTo                *time.Time `json:"date_to,omitempty"`
	Page                  int        `json:"page"`
	Limit                 int        `json:"limit"`
	IncludeProofMetadata  bool       `json:"include_proof_metadata"`
	IncludeInvoiceDetails bool       `json:"include_invoice_details"`
	SortBy                string     `json:"sort_by,omitempty"`
	SortOrder             string     `json:"sort_order,omitempty"`
}

// GetTenantPaymentsWithProofResponse represents response for tenant payments with proof
type GetTenantPaymentsWithProofResponse struct {
	Payments              []PaymentWithProof `json:"payments"`
	TotalCount            int                `json:"total_count"`
	ManualPaymentsCount   int                `json:"manual_payments_count"`
	MidtransPaymentsCount int                `json:"midtrans_payments_count"`
	Summary               PaymentsSummary    `json:"summary"`
}

// PaymentsSummary represents summary statistics for payments
type PaymentsSummary struct {
	TotalPayments      int     `json:"total_payments"`
	SuccessfulPayments int     `json:"successful_payments"`
	PendingPayments    int     `json:"pending_payments"`
	FailedPayments     int     `json:"failed_payments"`
	TotalAmount        float64 `json:"total_amount"`
	PaidAmount         float64 `json:"paid_amount"`
	PendingAmount      float64 `json:"pending_amount"`
}

// Fix PaymentWithProof struct field name
type PaymentWithProof struct {
	Payment       Payment               `json:"payment"`
	ProofMetadata *PaymentProofMetadata `json:"proof_metadata,omitempty"` // Fixed: ProofMeta -> ProofMetadata
	Invoice       *Invoice              `json:"related_invoice,omitempty"`
	HasImageProof bool                  `json:"has_image_proof"`
	ThumbnailURL  string                `json:"thumbnail_url,omitempty"`
	FullImageURL  string                `json:"full_image_url,omitempty"`
}

// ToProto converts a Payment entity to a Payment proto message
// with optional image content inclusion for performance optimization
func (p *Payment) ToProtoWithImageContent(includeImageContent bool) *base.Payment {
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
		Notes:          p.Notes,
		CreatedAt:      timestamppb.New(p.CreatedAt),
		UpdatedAt:      timestamppb.New(p.UpdatedAt),
	}

	// Payment date field
	if p.PaymentDate != nil {
		protoPayment.PaidAt = timestamppb.New(*p.PaymentDate)
	}

	// Include payment proof with conditional image content
	if p.Proof != nil {
		protoPayment.PaymentProof = p.Proof.ToProtoWithImageContent(includeImageContent)
	}

	return protoPayment
}
