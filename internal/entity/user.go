package entity

import (
	"fmt"
	"strconv"
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// User represents a user entity in the system
type User struct {
	ID        string    `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	Name      string    `db:"full_name" json:"name"`  // Maps to full_name in database
	Role      string    `db:"name" json:"role"`       // Maps to roles.name via JOIN
	RoleID    int       `db:"role_id" json:"role_id"` // Add this field for role ID
	Password  string    `db:"password_hash" json:"-"` // Maps to password_hash in database
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ToProto converts a User entity to a User proto message
func (u *User) ToProto() *base.User {
	if u == nil {
		return nil
	}

	// Parse user_id to int32 - or set to 0 if it doesn't parse
	var userId int32
	if id, err := strconv.ParseInt(u.ID, 10, 32); err == nil {
		userId = int32(id)
	}

	return &base.User{
		UserId:    userId, // Using the correct field name UserId
		Email:     u.Email,
		FullName:  u.Name,                   // Using the correct field name FullName
		Role:      &base.Role{Name: u.Role}, // Role is a struct with name field
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

// FromProto populates a User entity from a User proto message
func (u *User) FromProto(proto *base.User) {
	if proto == nil {
		return
	}

	// Convert int32 user_id to string
	u.ID = fmt.Sprintf("%d", proto.UserId) // Using the correct field name UserId
	u.Email = proto.Email
	u.Name = proto.FullName // Using the correct field name FullName

	if proto.Role != nil {
		u.Role = proto.Role.Name // Role is now a struct with name field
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
