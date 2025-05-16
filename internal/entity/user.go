package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// User represents a user entity in the system
type User struct {
	ID        string    `db:"id"`
	Email     string    `db:"email"`
	Name      string    `db:"name"`
	Password  string    `db:"password"` // Hashed password, not returned in API responses
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// ToProto converts a User entity to a User proto message
func (u *User) ToProto() *base.User {
	if u == nil {
		return nil
	}
	
	return &base.User{
		Id:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

// FromProto populates a User entity from a User proto message
func (u *User) FromProto(proto *base.User) {
	if proto == nil {
		return
	}
	
	u.ID = proto.Id
	u.Email = proto.Email
	u.Name = proto.Name
	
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
