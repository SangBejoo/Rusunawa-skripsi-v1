package entity

import (
	"time"
)

// TenantEmailVerification represents an email verification request
type TenantEmailVerification struct {
	ID         int       `db:"id" json:"id"`
	TenantID   int       `db:"tenant_id" json:"tenant_id"`
	Email      string    `db:"email" json:"email"`
	Token      string    `db:"token" json:"token"`
	ExpiresAt  time.Time `db:"expires_at" json:"expires_at"`
	IsVerified bool      `db:"is_verified" json:"is_verified"`
	VerifiedAt time.Time `db:"verified_at" json:"verified_at"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// IsExpired checks if the verification token has expired
func (v *TenantEmailVerification) IsExpired() bool {
	return time.Now().After(v.ExpiresAt)
}
