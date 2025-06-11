package entity

import (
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
	VerifiedBy     int           `json:"verified_by" db:"verified_by"`
	Notes          string        `json:"notes" db:"notes"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
	MidtransToken  string        `json:"midtrans_token,omitempty" db:"midtrans_token"`
	RedirectURL    string        `json:"redirect_url,omitempty" db:"midtrans_redirect_url"`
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
	ContentEncoding   string     `json:"content_encoding,omitempty" db:"content_encoding"`
	// Image optimization fields
	ImageFormat     string `json:"image_format,omitempty" db:"image_format"`
	ImageSizeBytes  int    `json:"image_size_bytes,omitempty" db:"image_size_bytes"`
	Base64Thumbnail string `json:"base64_thumbnail,omitempty" db:"base64_thumbnail"`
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

// PaymentMethodConfig represents configuration for payment methods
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

// Enhanced Invoice with additional fields
type EnhancedInvoice struct {
	*Invoice
	PaymentStatus string    `json:"payment_status"` // "success", "pending", "failed"
	PaymentID     *int      `json:"payment_id" db:"payment_id"`
	Payments      []Payment `json:"payments,omitempty"`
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
		// Remove PaymentUrl as it doesn't exist in proto
		Notes:     p.Notes,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}

	// Payment date field is named differently or doesn't exist in proto
	if p.PaymentDate != nil {
		protoPayment.PaidAt = timestamppb.New(*p.PaymentDate)
	}

	return protoPayment
}

// ToProto converts a PaymentProof entity to a PaymentProof proto message
func (pp *PaymentProof) ToProto() *base.PaymentProof {
	if pp == nil {
		return nil
	}

	protoProof := &base.PaymentProof{
		ProofId:   int32(pp.ID),
		PaymentId: int32(pp.PaymentID),
		FileUrl:   pp.FileURL,
		FileName:  pp.FileName,
		FileType:  pp.FileType,
		// Remove fields that don't exist in proto
		UploadedAt: timestamppb.New(pp.UploadedAt),
	}

	return protoProof
}

// ToProto converts an Invoice entity to an Invoice proto message
func (i *Invoice) ToProto() *base.Invoice {
	if i == nil {
		return nil
	}

	protoInvoice := &base.Invoice{
		InvoiceId:   int32(i.ID),
		BookingId:   int32(i.BookingID),
		TenantId:    int32(i.TenantID),
		InvoiceNo:   i.InvoiceNumber, // Changed field name to match proto
		TotalAmount: i.TotalAmount,
		Status:      string(i.Status),
		// IssueDate doesn't exist in proto
		DueDate:   timestamppb.New(i.DueDate),
		Notes:     i.Notes,
		CreatedAt: timestamppb.New(i.CreatedAt),
		UpdatedAt: timestamppb.New(i.UpdatedAt),
	}

	// Handle optional fields
	if i.PaidDate != nil {
		protoInvoice.PaidAt = timestamppb.New(*i.PaidDate)
	}

	if i.MidtransPaymentID != "" {
		protoInvoice.MidtransPaymentId = i.MidtransPaymentID
	}

	// ReceiptUrl doesn't exist in proto
	// if i.ReceiptURL != "" {
	//     protoInvoice.ReceiptUrl = i.ReceiptURL
	// }

	// Add relations
	if i.Booking != nil {
		protoInvoice.Booking = i.Booking.ToProto()
	}

	if i.Tenant != nil {
		protoInvoice.Tenant = i.Tenant.ToProto()
	}

	// Add invoice items
	if len(i.Items) > 0 {
		protoInvoice.Items = make([]*base.InvoiceItem, len(i.Items))
		for idx, item := range i.Items {
			protoInvoice.Items[idx] = item.ToProto()
		}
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
	protoInvoice.PaymentStatus = ei.PaymentStatus

	if ei.PaymentID != nil {
		protoInvoice.PaymentId = int32(*ei.PaymentID)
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
	PaymentMethodMidtransBCA     PaymentMethod = "midtrans_bca"
	PaymentMethodMidtransBNI     PaymentMethod = "midtrans_bni"
	PaymentMethodMidtransMandiri PaymentMethod = "midtrans_mandiri"
	PaymentMethodMidtransGopay   PaymentMethod = "midtrans_gopay"
	PaymentMethodMidtransQRIS    PaymentMethod = "midtrans_qris"
	PaymentMethodCreditCard      PaymentMethod = "credit_card"
	PaymentMethodBankTransfer    PaymentMethod = "bank_transfer"
	PaymentMethodCash            PaymentMethod = "cash"
	PaymentMethodManualUpload    PaymentMethod = "manual_upload"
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
