package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Tenant represents a tenant entity in the system
type Tenant struct {
	ID               string    `db:"id" json:"id"`
	UserID           string    `db:"user_id" json:"user_id"`
	Email            string    `db:"email" json:"email"`
	Name             string    `db:"name" json:"name"`
	TenantType       string    `db:"tenant_type" json:"tenant_type"` // mahasiswa_putri, mahasiswa_putra, non_mahasiswa
	Gender           string    `db:"gender" json:"gender"`           // 'L' or 'P'
	Phone            string    `db:"phone" json:"phone"`
	Address          string    `db:"address" json:"address"`
	HomeLatitude     float64   `db:"home_latitude" json:"home_latitude"`
	HomeLongitude    float64   `db:"home_longitude" json:"home_longitude"`
	DistanceToCampus float64   `db:"distance_to_campus" json:"distance_to_campus"`
	NIM              string    `db:"nim" json:"nim"`    // Student ID number
	Password         string    `db:"password" json:"-"` // Hashed password, not returned in API responses
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

// ToProto converts a Tenant entity to a Tenant proto message
func (t *Tenant) ToProto() *base.Tenant {
	if t == nil {
		return nil
	}

	return &base.Tenant{
		Id:               t.ID,
		UserId:           t.UserID,
		Email:            t.Email,
		Name:             t.Name,
		TenantType:       t.TenantType,
		Gender:           t.Gender,
		Phone:            t.Phone,
		Address:          t.Address,
		HomeLatitude:     t.HomeLatitude,
		HomeLongitude:    t.HomeLongitude,
		DistanceToCampus: t.DistanceToCampus,
		Nim:              t.NIM,
		CreatedAt:        timestamppb.New(t.CreatedAt),
		UpdatedAt:        timestamppb.New(t.UpdatedAt),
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
	t.Phone = proto.Phone
	t.Address = proto.Address
	t.HomeLatitude = proto.HomeLatitude
	t.HomeLongitude = proto.HomeLongitude
	t.DistanceToCampus = proto.DistanceToCampus
	t.NIM = proto.Nim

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
	Email         string
	Password      string
	Name          string
	TenantType    string // mahasiswa_putri, mahasiswa_putra, non_mahasiswa
	Gender        string // 'L' or 'P'
	Phone         string
	Address       string
	HomeLatitude  float64 // Added for location tracking
	HomeLongitude float64 // Added for location tracking
	NIM           string  // Added for student ID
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
