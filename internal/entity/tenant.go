package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Tenant represents a tenant entity in the system
type Tenant struct {
	ID         string    `db:"id" json:"id"`
	UserID     string    `db:"user_id" json:"user_id"`
	Email      string    `db:"email" json:"email"`
	Name       string    `db:"name" json:"name"`
	TenantType string    `db:"tenant_type" json:"tenant_type"` // mahasiswa_putri, mahasiswa_putra, non_mahasiswa
	Gender     string    `db:"gender" json:"gender"`           // 'L' or 'P'
	NIM        string    `db:"nim" json:"nim,omitempty"`       // Can be null for non-students
	Phone      string    `db:"phone" json:"phone"`
	Address    string    `db:"address" json:"address"`
	Password   string    `db:"password" json:"-"` // Hashed password, not returned in API responses
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

// ToProto converts a Tenant entity to a Tenant proto message
func (t *Tenant) ToProto() *base.Tenant {
	if t == nil {
		return nil
	}

	return &base.Tenant{
		Id:         t.ID,
		UserId:     t.UserID,
		Email:      t.Email,
		Name:       t.Name,
		TenantType: t.TenantType,
		Gender:     t.Gender,
		Nim:        t.NIM,
		Phone:      t.Phone,
		Address:    t.Address,
		CreatedAt:  timestamppb.New(t.CreatedAt),
		UpdatedAt:  timestamppb.New(t.UpdatedAt),
	}
}

// FromProto populates a Tenant entity from a Tenant proto message
func (t *Tenant) FromProto(proto *base.Tenant) {
	if proto == nil {
		return
	}

	t.ID = proto.Id
	t.UserID = proto.UserId
	t.Email = proto.Email
	t.Name = proto.Name
	t.TenantType = proto.TenantType
	t.Gender = proto.Gender
	t.NIM = proto.Nim
	t.Phone = proto.Phone
	t.Address = proto.Address

	if proto.CreatedAt != nil {
		t.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		t.UpdatedAt = proto.UpdatedAt.AsTime()
	}
}

// TenantList represents a list of tenants
type TenantList []*Tenant

// ToProto converts a TenantList to a slice of proto Tenant messages
func (tl TenantList) ToProto() []*base.Tenant {
	if tl == nil {
		return nil
	}

	tenants := make([]*base.Tenant, len(tl))
	for i, tenant := range tl {
		tenants[i] = tenant.ToProto()
	}

	return tenants
}

// TenantLoginCredentials represents login credentials for a tenant
type TenantLoginCredentials struct {
	Email    string
	Password string
}

// TenantRegistrationData represents registration data for a new tenant
type TenantRegistrationData struct {
	Email      string
	Password   string
	Name       string
	TenantType string // mahasiswa_putri, mahasiswa_putra, non_mahasiswa
	Gender     string // 'L' or 'P'
	NIM        string // Student ID, required for students
	Phone      string
	Address    string
}

// TenantResetPasswordData represents password reset data for a tenant
type TenantResetPasswordData struct {
	Token       string
	NewPassword string
}

// TenantPasswordReset represents a password reset request for a tenant
type TenantPasswordReset struct {
	TenantID  string
	Token     string
	ExpiresAt time.Time
	Used      bool
}
