package entity

import "time"

// MidtransPaymentLink represents a payment link configuration for Midtrans
type MidtransPaymentLink struct {
	LinkID        int       `db:"link_id"`
	OrderID       string    `db:"order_id"`
	TransactionID string    `db:"transaction_id"`
	PaymentID     int       `db:"payment_id"`
	BookingID     int       `db:"booking_id"`
	TenantID      int       `db:"tenant_id"`
	Amount        float64   `db:"amount"`
	CustomerName  string    `db:"customer_name"`
	CustomerEmail string    `db:"customer_email"`
	Description   string    `db:"description"`
	PaymentURL    string    `db:"payment_url"`
	TenantType    string    `db:"tenant_type"` // mahasiswa_putra, mahasiswa_putri, non_mahasiswa, ruang_rapat
	RentalType    string    `db:"rental_type"` // harian, bulanan
	LinkCode      string    `db:"link_code"`   // e.g., INV-HRS-2, INV-BLS-1
	Status        string    `db:"status"`      // active, expired, paid
	ExpiryTime    time.Time `db:"expiry_time"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

// MidtransPaymentLinkRequest represents a request for a payment link
type MidtransPaymentLinkRequest struct {
	BookingID     int     `json:"booking_id"`
	TenantID      int     `json:"tenant_id"`
	Amount        float64 `json:"amount"`
	CustomerName  string  `json:"customer_name"`
	CustomerEmail string  `json:"customer_email"`
	Description   string  `json:"description"`
	TenantType    string  `json:"tenant_type"`
	RentalPeriod  string  `json:"rental_period"`
}

// MidtransPaymentLinkResponse represents the response from creating a payment link
type MidtransPaymentLinkResponse struct {
	OrderID    string    `json:"order_id"`
	PaymentURL string    `json:"payment_url"`
	Status     string    `json:"status"`
	ExpiryTime time.Time `json:"expiry_time"`
}
