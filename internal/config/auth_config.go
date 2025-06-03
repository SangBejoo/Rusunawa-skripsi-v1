package config

// AuthConfig defines the authorization configuration for the application
type AuthConfig struct {
	AccessibleRoles map[string][]string
}

// NewAuthConfig creates a new authorization configuration
func NewAuthConfig() *AuthConfig {
	return &AuthConfig{
		AccessibleRoles: map[string][]string{
			// Define which roles can access which methods
			"/base.RoomService/UpdateRoomAvailability": {"admin", "wakil_direktorat"},
			"/base.RoomService/CreateRoom":             {"admin", "wakil_direktorat"},
			"/base.RoomService/UpdateRoom":             {"admin", "wakil_direktorat"},
			"/base.RoomService/DeleteRoom":             {"admin", "wakil_direktorat"},

			// TenantService methods
			"/base.TenantService/GetTenant":    {"admin", "wakil_direktorat", "penyewa"},
			"/base.TenantService/GetTenants":   {"admin", "wakil_direktorat"},
			"/base.TenantService/UpdateTenant": {"admin", "penyewa"},

			// Booking methods
			"/base.BookingService/ApproveBooking": {"admin", "wakil_direktorat"},

			// Everyone can access public methods (not specified here)
		},
	}
}
