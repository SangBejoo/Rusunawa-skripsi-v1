package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PaymentStatus represents the status of a payment
type PaymentStatus string

// Define payment statuses
const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusVerified PaymentStatus = "verified"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
	PaymentStatusExpired  PaymentStatus = "expired"
)

// PaymentMethod represents the payment method
type PaymentMethod string

// Define payment methods
const (
	PaymentMethodManual   PaymentMethod = "manual"
	PaymentMethodMidtrans PaymentMethod = "midtrans"
)

// Payment represents a payment transaction
type Payment struct {
	PaymentID      int           `db:"payment_id"`
	BookingID      int           `db:"booking_id"`
	TenantID       int           `db:"tenant_id"`
	InvoiceID      *int          `db:"invoice_id"` // Can be null
	Amount         float64       `db:"amount"`
	Status         PaymentStatus `db:"status"`
	PaymentMethod  PaymentMethod `db:"payment_method"`
	PaymentChannel string        `db:"payment_channel"` // bank_transfer, credit_card, gopay, etc.
	TransactionID  string        `db:"transaction_id"`  // External transaction ID (e.g., Midtrans)
	PaymentURL     string        `db:"payment_url"`     // Payment URL for Midtrans
	PaymentDate    *time.Time    `db:"payment_date"`    // When payment was made
	VerifiedAt     *time.Time    `db:"verified_at"`     // When payment was verified
	VerifiedBy     *int          `db:"verified_by"`     // User ID who verified the payment
	Notes          string        `db:"notes"`
	CreatedAt      time.Time     `db:"created_at"`
	UpdatedAt      time.Time     `db:"updated_at"`

	// Relations
	Proof    *PaymentProof `db:"-"`
	Invoice  *Invoice      `db:"-"`
	Booking  *Booking      `db:"-"`
	Tenant   *Tenant       `db:"-"`
	Verifier *User         `db:"-"`
}

// ToProto converts a Payment entity to a Payment proto message
func (p *Payment) ToProto() *base.Payment {
	if p == nil {
		return nil
	}

	protoPayment := &base.Payment{
		PaymentId:      int32(p.PaymentID),
		BookingId:      int32(p.BookingID),
		TenantId:       int32(p.TenantID),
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

	// Handle nullable fields
	if p.InvoiceID != nil {
		protoPayment.InvoiceId = int32(*p.InvoiceID)
	}

	if p.PaymentDate != nil {
		protoPayment.PaymentDate = timestamppb.New(*p.PaymentDate)
	}

	if p.VerifiedAt != nil {
		protoPayment.VerifiedAt = timestamppb.New(*p.VerifiedAt)
	}

	if p.VerifiedBy != nil {
		protoPayment.VerifiedBy = int32(*p.VerifiedBy)
	}

	// Add related entities if available
	if p.Proof != nil {
		protoPayment.Proof = p.Proof.ToProto()
	}

	if p.Invoice != nil {
		protoPayment.Invoice = p.Invoice.ToProto()
	}

	if p.Booking != nil {
		protoPayment.Booking = p.Booking.ToProto()
	}

	if p.Tenant != nil {
		protoPayment.Tenant = p.Tenant.ToProto()
	}

	if p.Verifier != nil {
		protoPayment.Verifier = p.Verifier.ToProto()
	}

	return protoPayment
}

// FromProto populates a Payment entity from a Payment proto message
func (p *Payment) FromProto(proto *base.Payment) {
	if proto == nil {
		return
	}

	p.PaymentID = int(proto.PaymentId)
	p.BookingID = int(proto.BookingId)
	p.TenantID = int(proto.TenantId)
	p.Amount = proto.Amount
	p.Status = PaymentStatus(proto.Status)
	p.PaymentMethod = PaymentMethod(proto.PaymentMethod)
	p.PaymentChannel = proto.PaymentChannel
	p.TransactionID = proto.TransactionId
	p.PaymentURL = proto.PaymentUrl
	p.Notes = proto.Notes

	// Handle invoice ID if present
	if proto.InvoiceId > 0 {
		invoiceID := int(proto.InvoiceId)
		p.InvoiceID = &invoiceID
	}

	// Handle timestamps
	if proto.CreatedAt != nil {
		p.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		p.UpdatedAt = proto.UpdatedAt.AsTime()
	}

	if proto.PaymentDate != nil {
		paymentDate := proto.PaymentDate.AsTime()
		p.PaymentDate = &paymentDate
	}

	if proto.VerifiedAt != nil {
		verifiedAt := proto.VerifiedAt.AsTime()
		p.VerifiedAt = &verifiedAt
	}

	// Handle verified by if present
	if proto.VerifiedBy > 0 {
		verifiedBy := int(proto.VerifiedBy)
		p.VerifiedBy = &verifiedBy
	}
}

// PaymentProof represents a proof of payment for manual payments
type PaymentProof struct {
	ProofID           int        `db:"proof_id"`
	PaymentID         int        `db:"payment_id"`
	FileURL           string     `db:"file_url"`
	FileName          string     `db:"file_name"`
	FileType          string     `db:"file_type"`
	ImageContent      []byte     `db:"image_content"` // Base64 encoded image content
	ThumbnailURL      string     `db:"thumbnail_url"`
	BankName          string     `db:"bank_name"`
	AccountNumber     string     `db:"account_number"`
	AccountHolderName string     `db:"account_holder_name"`
	TransferDate      *time.Time `db:"transfer_date"`
	Notes             string     `db:"notes"`
	UploadedAt        time.Time  `db:"uploaded_at"`

	// Relations
	Payment *Payment `db:"-"`
}

// ToProto converts a PaymentProof entity to a PaymentProof proto message
func (pp *PaymentProof) ToProto() *base.PaymentProof {
	if pp == nil {
		return nil
	}

	protoProof := &base.PaymentProof{
		ProofId:           int32(pp.ProofID),
		PaymentId:         int32(pp.PaymentID),
		FileUrl:           pp.FileURL,
		FileName:          pp.FileName,
		FileType:          pp.FileType,
		ImageContent:      pp.ImageContent,
		ThumbnailUrl:      pp.ThumbnailURL,
		BankName:          pp.BankName,
		AccountNumber:     pp.AccountNumber,
		AccountHolderName: pp.AccountHolderName,
		Notes:             pp.Notes,
		UploadedAt:        timestamppb.New(pp.UploadedAt),
	}

	if pp.TransferDate != nil {
		protoProof.TransferDate = timestamppb.New(*pp.TransferDate)
	}

	return protoProof
}

// FromProto populates a PaymentProof entity from a PaymentProof proto message
func (pp *PaymentProof) FromProto(proto *base.PaymentProof) {
	if proto == nil {
		return
	}

	pp.ProofID = int(proto.ProofId)
	pp.PaymentID = int(proto.PaymentId)
	pp.FileURL = proto.FileUrl
	pp.FileName = proto.FileName
	pp.FileType = proto.FileType
	pp.ImageContent = proto.ImageContent
	pp.ThumbnailURL = proto.ThumbnailUrl
	pp.BankName = proto.BankName
	pp.AccountNumber = proto.AccountNumber
	pp.AccountHolderName = proto.AccountHolderName
	pp.Notes = proto.Notes

	if proto.TransferDate != nil {
		transferDate := proto.TransferDate.AsTime()
		pp.TransferDate = &transferDate
	}

	if proto.UploadedAt != nil {
		pp.UploadedAt = proto.UploadedAt.AsTime()
	}
}

// InvoiceStatus represents the status of an invoice
type InvoiceStatus string

// Define invoice statuses
const (
	InvoiceStatusUnpaid        InvoiceStatus = "unpaid"
	InvoiceStatusPartiallyPaid InvoiceStatus = "partially_paid"
	InvoiceStatusPaid          InvoiceStatus = "paid"
)

// Invoice represents an invoice for a booking
type Invoice struct {
	InvoiceID         int           `db:"invoice_id"`
	BookingID         int           `db:"booking_id"`
	TenantID          int           `db:"tenant_id"`
	InvoiceNumber     string        `db:"invoice_number"`
	InvoiceNo         string        `db:"invoice_no"` // Compatibility field
	TotalAmount       float64       `db:"total_amount"`
	Amount            float64       `db:"amount"` // Compatibility field
	Status            InvoiceStatus `db:"status"`
	IssueDate         time.Time     `db:"issue_date"`
	IssuedAt          time.Time     `db:"issued_at"` // Compatibility field
	DueDate           time.Time     `db:"due_date"`
	PaidDate          *time.Time    `db:"paid_date"`
	PaidAt            *time.Time    `db:"paid_at"` // Compatibility field
	Notes             string        `db:"notes"`
	CreatedAt         time.Time     `db:"created_at"`
	UpdatedAt         time.Time     `db:"updated_at"`          // Added UpdatedAt field
	PaymentMethod     string        `db:"payment_method"`      // Added PaymentMethod field
	MidtransPaymentID string        `db:"midtrans_payment_id"` // Added MidtransPaymentID field
	ReceiptURL        string        `db:"receipt_url"`         // Added ReceiptURL field

	// Relations
	Items   []*InvoiceItem `db:"-"`
	Booking *Booking       `db:"-"`
	Tenant  *Tenant        `db:"-"`
}

// ToProto converts an Invoice entity to an Invoice proto message
func (i *Invoice) ToProto() *base.Invoice {
	if i == nil {
		return nil
	}

	protoInvoice := &base.Invoice{
		InvoiceId:     int32(i.InvoiceID),
		BookingId:     int32(i.BookingID),
		TenantId:      int32(i.TenantID),
		InvoiceNumber: i.InvoiceNumber,
		TotalAmount:   i.TotalAmount,
		Status:        string(i.Status),
		IssueDate:     timestamppb.New(i.IssueDate),
		DueDate:       timestamppb.New(i.DueDate),
		Notes:         i.Notes,
		CreatedAt:     timestamppb.New(i.CreatedAt),
	}

	if i.PaidDate != nil {
		protoInvoice.PaidDate = timestamppb.New(*i.PaidDate)
	}

	// Add invoice items if available
	if len(i.Items) > 0 {
		protoItems := make([]*base.InvoiceItem, len(i.Items))
		for idx, item := range i.Items {
			protoItems[idx] = item.ToProto()
		}
		protoInvoice.Items = protoItems
	}

	// Add related entities if available
	if i.Booking != nil {
		protoInvoice.Booking = i.Booking.ToProto()
	}

	if i.Tenant != nil {
		protoInvoice.Tenant = i.Tenant.ToProto()
	}

	return protoInvoice
}

// FromProto populates an Invoice entity from an Invoice proto message
func (i *Invoice) FromProto(proto *base.Invoice) {
	if proto == nil {
		return
	}

	i.InvoiceID = int(proto.InvoiceId)
	i.BookingID = int(proto.BookingId)
	i.TenantID = int(proto.TenantId)
	i.InvoiceNumber = proto.InvoiceNumber
	i.TotalAmount = proto.TotalAmount
	i.Status = InvoiceStatus(proto.Status)
	i.Notes = proto.Notes

	// Handle timestamps
	if proto.IssueDate != nil {
		i.IssueDate = proto.IssueDate.AsTime()
	}

	if proto.DueDate != nil {
		i.DueDate = proto.DueDate.AsTime()
	}

	if proto.CreatedAt != nil {
		i.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.PaidDate != nil {
		paidDate := proto.PaidDate.AsTime()
		i.PaidDate = &paidDate
	}

	// Handle invoice items if present
	if len(proto.Items) > 0 {
		i.Items = make([]*InvoiceItem, len(proto.Items))
		for idx, protoItem := range proto.Items {
			item := &InvoiceItem{}
			item.FromProto(protoItem)
			i.Items[idx] = item
		}
	}
}

// InvoiceItem represents an item on an invoice
type InvoiceItem struct {
	ItemID      int     `db:"item_id"`
	InvoiceID   int     `db:"invoice_id"`
	Description string  `db:"description"`
	Quantity    int     `db:"quantity"`
	UnitPrice   float64 `db:"unit_price"`
	Total       float64 `db:"total"`

	// Relations
	Invoice *Invoice `db:"-"`
}

// ToProto converts an InvoiceItem entity to an InvoiceItem proto message
func (ii *InvoiceItem) ToProto() *base.InvoiceItem {
	if ii == nil {
		return nil
	}

	return &base.InvoiceItem{
		ItemId:      int32(ii.ItemID),
		InvoiceId:   int32(ii.InvoiceID),
		Description: ii.Description,
		Quantity:    int32(ii.Quantity),
		UnitPrice:   ii.UnitPrice,
		Total:       ii.Total,
	}
}

// FromProto populates an InvoiceItem entity from an InvoiceItem proto message
func (ii *InvoiceItem) FromProto(proto *base.InvoiceItem) {
	if proto == nil {
		return
	}

	ii.ItemID = int(proto.ItemId)
	ii.InvoiceID = int(proto.InvoiceId)
	ii.Description = proto.Description
	ii.Quantity = int(proto.Quantity)
	ii.UnitPrice = proto.UnitPrice
	ii.Total = proto.Total
}

// MidtransPaymentDetail represents details of a Midtrans payment
type MidtransPaymentDetail struct {
	PaymentType string `json:"payment_type"`
	Bank        string `json:"bank"`        // For bank transfers
	VANumber    string `json:"va_number"`   // Virtual account number
	BillKey     string `json:"bill_key"`    // For certain payment methods
	BillerCode  string `json:"biller_code"` // For certain payment methods
	CardType    string `json:"card_type"`   // For credit card payments
}

// ToProto converts a MidtransPaymentDetail entity to a MidtransPaymentDetail proto message
func (mpd *MidtransPaymentDetail) ToProto() *base.MidtransPaymentDetail {
	if mpd == nil {
		return nil
	}

	return &base.MidtransPaymentDetail{
		PaymentType: mpd.PaymentType,
		Bank:        mpd.Bank,
		VaNumber:    mpd.VANumber,
		BillKey:     mpd.BillKey,
		BillerCode:  mpd.BillerCode,
		CardType:    mpd.CardType,
	}
}

// FromProto populates a MidtransPaymentDetail entity from a MidtransPaymentDetail proto message
func (mpd *MidtransPaymentDetail) FromProto(proto *base.MidtransPaymentDetail) {
	if proto == nil {
		return
	}

	mpd.PaymentType = proto.PaymentType
	mpd.Bank = proto.Bank
	mpd.VANumber = proto.VaNumber
	mpd.BillKey = proto.BillKey
	mpd.BillerCode = proto.BillerCode
	mpd.CardType = proto.CardType
}

// PaymentStatisticData holds aggregated payment statistics over a time period.
type PaymentStatisticData struct {
	// Period is the interval identifier (e.g., "2025-06-01", "2025-06", etc.)
	Period           string  `json:"period"`
	TotalAmount      float64 `json:"total_amount"`
	VerifiedAmount   float64 `json:"verified_amount"`
	PendingAmount    float64 `json:"pending_amount"`
	TransactionCount int     `json:"transaction_count"`
	PaymentMethod    string  `json:"payment_method"`
}

// ToProto converts a PaymentStatisticData entity to a PaymentStatisticData proto message
func (psd *PaymentStatisticData) ToProto() *base.PaymentStatisticData {
	if psd == nil {
		return nil
	}

	return &base.PaymentStatisticData{
		Period:           psd.Period,
		TotalAmount:      psd.TotalAmount,
		VerifiedAmount:   psd.VerifiedAmount,
		PendingAmount:    psd.PendingAmount,
		TransactionCount: int32(psd.TransactionCount),
		PaymentMethod:    psd.PaymentMethod,
	}
}

// FromProto populates a PaymentStatisticData entity from a PaymentStatisticData proto message
func (psd *PaymentStatisticData) FromProto(proto *base.PaymentStatisticData) {
	if proto == nil {
		return
	}

	psd.Period = proto.Period
	psd.TotalAmount = proto.TotalAmount
	psd.VerifiedAmount = proto.VerifiedAmount
	psd.PendingAmount = proto.PendingAmount
	psd.TransactionCount = int(proto.TransactionCount)
	psd.PaymentMethod = proto.PaymentMethod
}

// PaymentList represents a list of payments
type PaymentList []*Payment

// ToProto converts a PaymentList to a slice of proto Payment messages
func (pl PaymentList) ToProto() []*base.Payment {
	if pl == nil {
		return nil
	}

	payments := make([]*base.Payment, len(pl))
	for i, payment := range pl {
		payments[i] = payment.ToProto()
	}

	return payments
}

// PaymentFilter represents filters that can be applied to payment queries
type PaymentFilter struct {
	Status        string     `json:"status"`
	PaymentMethod string     `json:"payment_method"`
	StartDate     *time.Time `json:"start_date,omitempty"`
	EndDate       *time.Time `json:"end_date,omitempty"`
}

// GetStartDate returns the start date for filtering or a zero value if not specified
func (f *PaymentFilter) GetStartDate() time.Time {
	if f.StartDate != nil {
		return *f.StartDate
	}
	return time.Time{} // Zero value for time.Time
}

// GetEndDate returns the end date for filtering or current time if not specified
func (f *PaymentFilter) GetEndDate() time.Time {
	if f.EndDate != nil {
		return *f.EndDate
	}
	return time.Now() // Default to current time
}
