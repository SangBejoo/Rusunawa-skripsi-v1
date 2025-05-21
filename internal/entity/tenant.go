package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Tenant represents a tenant entity in the system
type Tenant struct {
	ID        string    `db:"id"`
	Email     string    `db:"email"`
	Name      string    `db:"name"`
	Phone     string    `db:"phone"`
	Address   string    `db:"address"`
	Password  string    `db:"password"` // Hashed password, not returned in API responses
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// ToProto converts a Tenant entity to a Tenant proto message
func (t *Tenant) ToProto() *base.Tenant {
	if t == nil {
		return nil
	}

	return &base.Tenant{
		Id:        t.ID,
		Email:     t.Email,
		Name:      t.Name,
		Phone:     t.Phone,
		Address:   t.Address,
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
	}
}

// FromProto populates a Tenant entity from a Tenant proto message
func (t *Tenant) FromProto(proto *base.Tenant) {
	if proto == nil {
		return
	}

	t.ID = proto.Id
	t.Email = proto.Email
	t.Name = proto.Name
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
