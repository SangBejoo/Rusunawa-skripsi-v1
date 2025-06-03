package jwt

import (
	"time"

	"github.com/golang-jwt/jwt"
)



// NewTenantClaims creates a new TenantClaims object
func NewTenantClaims(tenantID, email, tenantType, gender string, expiresAt time.Time) *TenantClaims {
	return &TenantClaims{
		TenantID:   tenantID,
		Email:      email,
		TenantType: tenantType,
		Gender:     gender,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expiresAt.Unix(),
		},
	}
}
