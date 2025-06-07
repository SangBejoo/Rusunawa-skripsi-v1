package entity

import (
	"fmt"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Tenant represents a tenant entity in the system
type Tenant struct {
	ID                int       `db:"tenant_id" json:"id"`
	UserID            int       `db:"user_id" json:"user_id"`
	TypeID            int       `db:"type_id" json:"type_id"`
	Email             string    `db:"email" json:"email"`             // From users table
	Name              string    `db:"name" json:"name"`               // From users table (full_name)
	TenantType        string    `db:"tenant_type" json:"tenant_type"` // mahasiswa, non_mahasiswa
	Gender            string    `db:"gender" json:"gender"`           // 'L' or 'P'
	Phone             string    `db:"phone" json:"phone"`
	Address           string    `db:"address" json:"address"`
	HomeLatitude      float64   `db:"home_latitude" json:"home_latitude"`
	HomeLongitude     float64   `db:"home_longitude" json:"home_longitude"`
	DistanceToCampus  float64   `db:"distance_to_campus" json:"distance_to_campus"`
	NIM               string    `db:"nim" json:"nim"`                 // Student ID number
	Password          string    `db:"password" json:"-"`              // Hashed password, not returned in API responses
	IsVerified        bool      `db:"is_verified" json:"is_verified"` // Whether the email is verified
	VerificationToken string    `db:"verification_token" json:"-"`    // Email verification token
	TokenExpiresAt    time.Time `db:"token_expires_at" json:"-"`      // When the verification token expires
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`

	// User-related fields (added)
	RoleID        int       `db:"role_id" json:"role_id"`
	RoleName      string    `db:"role_name" json:"role_name"`
	UserCreatedAt time.Time `db:"user_created_at" json:"user_created_at"`
	UserUpdatedAt time.Time `db:"user_updated_at" json:"user_updated_at"`
}

// ToProto converts a Tenant entity to a Tenant proto message
func (t *Tenant) ToProto() *base.Tenant {
	if t == nil {
		fmt.Println("ToProto called with nil tenant")
		return nil
	}

	// Debug logging
	fmt.Printf("Converting tenant to proto - ID: %d, Name: %s, Type: %s, RoleID: %d, RoleName: %s\n",
		t.ID, t.Name, t.TenantType, t.RoleID, t.RoleName)

	// No need to convert IDs since they're already integers
	tenantId := int32(t.ID)
	userId := int32(t.UserID)

	// Simplified tenant type mapping
	typeId := int32(t.TypeID)
	if typeId == 0 {
		switch t.TenantType {
		case "mahasiswa":
			typeId = 1
		case "non_mahasiswa":
			typeId = 2
		default:
			typeId = 0 // Unknown type
		}
	}

	// Ensure we have valid timestamps
	createdAt := t.CreatedAt
	updatedAt := t.UpdatedAt
	userCreatedAt := t.UserCreatedAt
	userUpdatedAt := t.UserUpdatedAt

	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	if updatedAt.IsZero() {
		updatedAt = time.Now()
	}
	if userCreatedAt.IsZero() {
		userCreatedAt = time.Now()
	}
	if userUpdatedAt.IsZero() {
		userUpdatedAt = time.Now()
	}

	// Create user object with complete information
	user := &base.User{
		UserId:   userId,
		RoleId:   int32(t.RoleID),
		FullName: t.Name,
		Email:    t.Email,
		// Don't include password hash in responses
		CreatedAt: timestamppb.New(userCreatedAt),
		UpdatedAt: timestamppb.New(userUpdatedAt),
		Role: &base.Role{
			RoleId: int32(t.RoleID),
			Name:   t.RoleName,
		},
	}

	protoTenant := &base.Tenant{
		TenantId:         tenantId,
		UserId:           userId,
		TypeId:           typeId,
		Gender:           t.Gender,
		Phone:            t.Phone,
		Address:          t.Address,
		HomeLatitude:     t.HomeLatitude,
		HomeLongitude:    t.HomeLongitude,
		DistanceToCampus: t.DistanceToCampus,
		Nim:              t.NIM,
		CreatedAt:        timestamppb.New(createdAt),
		UpdatedAt:        timestamppb.New(updatedAt),
		// Populate nested objects
		TenantType: &base.TenantType{
			TypeId: typeId,
			Name:   t.TenantType,
		},
		User: user,
	}

	fmt.Printf("Successfully converted tenant ID %d to proto with tenant_id %d\n", t.ID, tenantId)
	return protoTenant
}

// FromProto populates a Tenant entity from a Tenant proto message
func (t *Tenant) FromProto(proto *base.Tenant) {
	if proto == nil {
		return
	}

	// Convert proto fields directly to Go struct fields
	t.ID = int(proto.TenantId)
	t.UserID = int(proto.UserId)
	t.TypeID = int(proto.TypeId)

	// Simplified tenant type mapping
	if proto.TenantType != nil && proto.TenantType.Name != "" {
		t.TenantType = proto.TenantType.Name
	} else {
		// Just map directly from type ID
		switch proto.TypeId {
		case 1:
			t.TenantType = "mahasiswa"
		case 2:
			t.TenantType = "non_mahasiswa"
		default:
			t.TenantType = "unknown" // Default value for invalid types
		}
	}

	// Get Name and Email from the User object if available
	if proto.User != nil {
		t.Email = proto.User.Email
		t.Name = proto.User.FullName
		t.RoleID = int(proto.User.RoleId)

		if proto.User.Role != nil {
			t.RoleName = proto.User.Role.Name
		}

		if proto.User.CreatedAt != nil {
			t.UserCreatedAt = proto.User.CreatedAt.AsTime()
		}

		if proto.User.UpdatedAt != nil {
			t.UserUpdatedAt = proto.User.UpdatedAt.AsTime()
		}
	}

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

	fmt.Printf("Converting tenant list with %d tenants to proto\n", len(tl))

	tenants := make([]*base.Tenant, 0, len(tl))
	for i, tenant := range tl {
		fmt.Printf("Converting tenant %d: %d - %s\n", i, tenant.ID, tenant.Name)
		protoTenant := tenant.ToProto()
		if protoTenant != nil {
			tenants = append(tenants, protoTenant)
		} else {
			fmt.Printf("WARNING: tenant.ToProto() returned nil for tenant %d: %d\n", i, tenant.ID)
		}
	}

	fmt.Printf("Returning %d proto tenants\n", len(tenants))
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
	TenantType    string // mahasiswa, non_mahasiswa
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
	TenantID  int
	Token     string
	ExpiresAt time.Time
	Used      bool
}
