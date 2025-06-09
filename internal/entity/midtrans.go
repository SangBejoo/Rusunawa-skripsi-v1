package entity

import (
	"context"
	"time"
)

// MidtransTransactionStatus represents the status of a Midtrans transaction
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

// PaymentLink represents a configured Midtrans payment link
type PaymentLink struct {
	ID          int       `json:"link_id" db:"link_id"`
	TenantType  string    `json:"tenant_type" db:"tenant_type"`
	RentalType  string    `json:"rental_type" db:"rental_type"`
	PaymentLink string    `json:"payment_link" db:"payment_link"`
	LinkCode    string    `json:"link_code" db:"link_code"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// MidtransTransaction represents a transaction record from Midtrans
type MidtransTransaction struct {
	ID                int                       `json:"id" db:"id"`
	OrderID           string                    `json:"order_id" db:"order_id"`
	TransactionID     string                    `json:"transaction_id" db:"transaction_id"`
	PaymentID         int                       `json:"payment_id" db:"payment_id"`
	StatusCode        string                    `json:"status_code" db:"status_code"`
	TransactionStatus MidtransTransactionStatus `json:"transaction_status" db:"transaction_status"`
	FraudStatus       string                    `json:"fraud_status" db:"fraud_status"`
	PaymentType       string                    `json:"payment_type" db:"payment_type"`
	GrossAmount       float64                   `json:"gross_amount" db:"gross_amount"`
	TransactionTime   time.Time                 `json:"transaction_time" db:"transaction_time"`
	SignatureKey      string                    `json:"-" db:"signature_key"`
	StatusMessage     string                    `json:"status_message" db:"status_message"`
	RawResponse       map[string]interface{}    `json:"raw_response" db:"raw_response"`
	CreatedAt         time.Time                 `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at" db:"updated_at"`
}

// MidtransCallbackLog represents a log entry for Midtrans callbacks
type MidtransCallbackLog struct {
	LogID           int                    `json:"log_id" db:"log_id"`
	RequestPayload  map[string]interface{} `json:"request_payload" db:"request_payload"`
	ResponsePayload map[string]interface{} `json:"response_payload" db:"response_payload"`
	IsSuccessful    bool                   `json:"is_successful" db:"is_successful"`
	ErrorMessage    string                 `json:"error_message" db:"error_message"`
	IPAddress       string                 `json:"ip_address" db:"ip_address"`
	RequestTime     time.Time              `json:"request_time" db:"request_time"`
}

// MidtransSnapToken represents a Snap token for frontend integration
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

// PaymentItem represents an item in a Midtrans payment request
type PaymentItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

// CustomerDetails represents customer information for Midtrans
type CustomerDetails struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	City       string `json:"city"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// MidtransRepository defines data access methods for Midtrans
type MidtransRepository interface {
	// Payment links
	CreatePaymentLink(ctx context.Context, link *PaymentLink) (*PaymentLink, error)
	GetPaymentLinks(ctx context.Context, tenantType, rentalType string) ([]PaymentLink, error)
	UpdatePaymentLink(ctx context.Context, link *PaymentLink) (*PaymentLink, error)
	DeletePaymentLink(ctx context.Context, id int) error

	// Transactions
	SaveTransaction(ctx context.Context, transaction *MidtransTransaction) error
	UpdateTransaction(ctx context.Context, transaction *MidtransTransaction) error
	GetTransactionByOrderID(ctx context.Context, orderID string) (*MidtransTransaction, error)
	GetTransactionByTransactionID(ctx context.Context, transactionID string) (*MidtransTransaction, error)
	GetTransactionsByPaymentID(ctx context.Context, paymentID int) ([]MidtransTransaction, error)

	// Callbacks
	LogCallback(ctx context.Context, log *MidtransCallbackLog) error

	// Snap tokens
	SaveSnapToken(ctx context.Context, token *MidtransSnapToken) error
	GetSnapToken(ctx context.Context, token string) (*MidtransSnapToken, error)
	MarkTokenAsUsed(ctx context.Context, tokenID int) error
	GetSnapTokenByBookingOrInvoice(ctx context.Context, bookingID, invoiceID int) (*MidtransSnapToken, error)
}

// MidtransService defines business logic for Midtrans integration
type MidtransService interface {
	// Core Midtrans operations
	InitiatePayment(bookingID, invoiceID int, amount float64, paymentType string,
		customerDetails interface{}, orderID string, items []PaymentItem) (*Payment, error)
	HandleCallback(transactionID, orderID, statusCode, transactionStatus, paymentType string,
		grossAmount float64, transactionTime time.Time, signatureKey string) (*Payment, error)
	CheckPaymentStatus(orderID string) (*MidtransTransaction, error)
	GenerateSnapToken(bookingID, invoiceID int, customerDetails *CustomerDetails) (*MidtransSnapToken, error)

	// Payment link operations
	GetPaymentLinks(tenantType, rentalType string) ([]PaymentLink, error)
	CreatePaymentLink(tenantType, rentalType, paymentURL, linkCode string) (*PaymentLink, error)
	UpdatePaymentLink(id int, tenantType, rentalType, paymentURL, linkCode string) (*PaymentLink, error)

	// Helper methods
	GenerateOrderID() string
	ValidateCallback(data map[string]interface{}) bool
}

// MidtransConfig stores Midtrans configuration settings
type MidtransConfig struct {
	ServerKey             string
	ClientKey             string
	Environment           string // "sandbox" or "production"
	EnabledPaymentMethods []string
	NotificationURL       string
	RedirectURL           string
	CallbackToken         string // For verification
}
