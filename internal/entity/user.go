package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// User represents a user entity in the system
type User struct {
	ID        int       `db:"user_id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Name      string    `db:"full_name" json:"name"`  // Maps to full_name in database
	Role      string    `db:"name" json:"role"`       // Maps to roles.name via JOIN
	RoleID    int       `db:"role_id" json:"role_id"` // Maps to role_id in database
	Password  string    `db:"password_hash" json:"-"` // Maps to password_hash in database
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ToProto converts a User entity to a User proto message
func (u *User) ToProto() *base.User {
	if u == nil {
		return nil
	}

	// No need for string conversion - directly use the integer ID
	return &base.User{
		UserId:   int32(u.ID),
		RoleId:   int32(u.RoleID),
		FullName: u.Name,
		Email:    u.Email,
		// Don't include password hash in responses
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
		Role: &base.Role{
			RoleId: int32(u.RoleID),
			Name:   u.Role,
		},
	}
}

// FromProto populates a User entity from a User proto message
func (u *User) FromProto(proto *base.User) {
	if proto == nil {
		return
	}

	// Directly convert int32 to int
	u.ID = int(proto.UserId)
	u.RoleID = int(proto.RoleId)
	u.Email = proto.Email
	u.Name = proto.FullName

	if proto.Role != nil {
		u.Role = proto.Role.Name
	}

	if proto.CreatedAt != nil {
		u.CreatedAt = proto.CreatedAt.AsTime()
	}

	if proto.UpdatedAt != nil {
		u.UpdatedAt = proto.UpdatedAt.AsTime()
	}
}

// UserList represents a list of users
type UserList []*User

// ToProto converts a UserList to a slice of proto User messages
func (ul UserList) ToProto() []*base.User {
	if ul == nil {
		return nil
	}

	users := make([]*base.User, len(ul))
	for i, user := range ul {
		users[i] = user.ToProto()
	}

	return users
}
