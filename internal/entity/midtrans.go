package entity

import "time"

// MidtransCallback represents a callback notification from Midtrans
type MidtransCallback struct {
	TransactionID     string    `json:"transaction_id"`
	OrderID           string    `json:"order_id"`
	StatusCode        string    `json:"status_code"`
	StatusMessage     string    `json:"status_message"`
	TransactionStatus string    `json:"transaction_status"`
	FraudStatus       string    `json:"fraud_status"`
	PaymentType       string    `json:"payment_type"`
	GrossAmount       float64   `json:"gross_amount"`
	TransactionTime   time.Time `json:"transaction_time"`
	SignatureKey      string    `json:"signature_key"`
}

// MidtransStatus represents the current status of a Midtrans transaction
type MidtransStatus struct {
	Status          string    `json:"status"`
	PaymentType     string    `json:"payment_type"`
	TransactionTime time.Time `json:"transaction_time"`
	GrossAmount     float64   `json:"gross_amount"`
	Bank            string    `json:"bank,omitempty"`
	VANumber        string    `json:"va_number,omitempty"`
	BillKey         string    `json:"bill_key,omitempty"`
	BillerCode      string    `json:"biller_code,omitempty"`
	CardType        string    `json:"card_type,omitempty"`
}
