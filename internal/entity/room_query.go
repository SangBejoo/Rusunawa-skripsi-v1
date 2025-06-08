package entity

// RoomQueryParams represents parameters for querying rooms
type RoomQueryParams struct {
	Page             int
	Limit            int
	Classification   string
	RentalType       string
	Gender           string
	MinRate          float64
	MaxRate          float64
	Capacity         int
	OrderBy          string
	OrderDir         string
	Search           string
	IncludeOccupants *bool
}
