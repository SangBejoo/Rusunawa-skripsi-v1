package middleware

import (
	"context"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Context key types for admin authentication to avoid collisions
type contextKey string

const (
	adminUserIDKey contextKey = "admin_user_id"
	adminRoleKey   contextKey = "admin_role"
	adminEmailKey  contextKey = "admin_email"
	adminNameKey   contextKey = "admin_name"
)

// AdminAuthInterceptor handles role-based access control for admin operations
type AdminAuthInterceptor struct {
	jwtManager      *jwt.JWTManager
	rolePermissions map[string]RolePermissions
}

// RolePermissions defines what each role can do
type RolePermissions struct {
	CanManage  []string // What entities this role can manage (view, create, edit, delete)
	CanApprove []string // What entities this role can approve
	CanView    []string // What entities this role can view (read-only)
}

// NewAdminAuthInterceptor creates a new admin auth interceptor with role-based permissions
func NewAdminAuthInterceptor(jwtManager *jwt.JWTManager) *AdminAuthInterceptor {
	// Define role-based permissions according to requirements
	rolePermissions := map[string]RolePermissions{
		"super_admin": {
			CanManage:  []string{"users", "tenants", "rooms", "bookings", "payments", "documents", "issues", "analytics", "system"},
			CanApprove: []string{"bookings", "payments", "documents"}, // Super admin can approve everything
			CanView:    []string{"all"},
		},
		"wakil_direktorat": {
			CanManage:  []string{"tenants", "rooms", "bookings", "payments", "documents", "issues", "analytics"}, // Can manage but cannot create users
			CanApprove: []string{"bookings", "payments", "documents"},                                            // ONLY wakil_direktorat can approve these
			CanView:    []string{"all"},
		},
		"admin": {
			CanManage:  []string{"tenants", "rooms", "bookings", "payments", "documents", "issues", "analytics"}, // Can manage everything
			CanApprove: []string{},                                                                               // CANNOT approve anything - this is the key restriction
			CanView:    []string{"all"},
		},
		"penyewa": {
			CanManage:  []string{}, // Tenants cannot manage admin functions
			CanApprove: []string{},
			CanView:    []string{"own_data"}, // Only their own data
		},
	}

	return &AdminAuthInterceptor{
		jwtManager:      jwtManager,
		rolePermissions: rolePermissions,
	}
}

// Unary returns a server interceptor function for admin authentication and authorization
func (interceptor *AdminAuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Skip auth for public endpoints
		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		// Authenticate the admin user
		claims, err := interceptor.authenticateAdmin(ctx)
		if err != nil {
			return nil, err
		}

		// Check role-based permissions
		if err := interceptor.checkPermissions(info.FullMethod, claims.Role); err != nil {
			return nil, err
		}
		// Add admin user info to context
		ctx = context.WithValue(ctx, adminUserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, adminRoleKey, claims.Role)
		ctx = context.WithValue(ctx, adminEmailKey, claims.Email)
		ctx = context.WithValue(ctx, adminNameKey, claims.Name)

		return handler(ctx, req)
	}
}

// authenticateAdmin extracts and verifies the admin JWT token
func (interceptor *AdminAuthInterceptor) authenticateAdmin(ctx context.Context) (*jwt.UserClaims, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	accessToken := values[0]
	if !strings.HasPrefix(accessToken, "Bearer ") {
		return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}

	tokenStr := strings.TrimPrefix(accessToken, "Bearer ")
	claims, err := interceptor.jwtManager.VerifyUserToken(tokenStr) // Verify admin/user token, not tenant token
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid admin token: %v", err)
	}

	// Ensure the user has admin privileges
	if !isAdminRole(claims.Role) {
		return nil, status.Errorf(codes.PermissionDenied, "insufficient privileges: admin access required")
	}

	return claims, nil
}

// checkPermissions validates if the user's role can access the requested method
func (interceptor *AdminAuthInterceptor) checkPermissions(method string, role string) error {
	permissions, exists := interceptor.rolePermissions[role]
	if !exists {
		return status.Errorf(codes.PermissionDenied, "unknown role: %s", role)
	}

	// Check if this is an approval operation (CRITICAL SECURITY CHECK)
	if isApprovalMethod(method) {
		if !contains(permissions.CanApprove, getEntityFromMethod(method)) {
			return status.Errorf(codes.PermissionDenied,
				"role '%s' cannot approve %s. Only wakil_direktorat can approve bookings, payments, and documents",
				role, getEntityFromMethod(method))
		}
		return nil
	}

	// Check if this is a management operation
	if isManagementMethod(method) {
		if !contains(permissions.CanManage, getEntityFromMethod(method)) {
			return status.Errorf(codes.PermissionDenied,
				"role '%s' cannot manage %s", role, getEntityFromMethod(method))
		}
		return nil
	}

	// Check if this is a view operation
	if isViewMethod(method) {
		entity := getEntityFromMethod(method)
		if !contains(permissions.CanView, entity) && !contains(permissions.CanView, "all") {
			return status.Errorf(codes.PermissionDenied,
				"role '%s' cannot view %s", role, entity)
		}
		return nil
	}

	// If method doesn't match any category, assume it's a general admin operation
	// For admin users, allow all non-approval operations
	if role == "admin" || role == "wakil_direktorat" || role == "super_admin" {
		return nil
	}

	// Default deny for other roles
	return status.Errorf(codes.PermissionDenied, "insufficient privileges: admin access required")
}

// isApprovalMethod checks if the method is an approval operation
func isApprovalMethod(method string) bool {
	approvalMethods := []string{
		"/base.BookingService/ApproveBooking",
		"/base.PaymentService/VerifyManualPayment",
		"/base.PaymentService/ApprovePayment",
		"/base.TenantDocumentService/ReviewDocument",
		"/base.TenantDocumentService/BatchApproveDocuments",
	}

	for _, approvalMethod := range approvalMethods {
		if strings.Contains(method, approvalMethod) {
			return true
		}
	}
	return false
}

// isManagementMethod checks if the method is a management operation (create, update, delete)
func isManagementMethod(method string) bool {
	managementKeywords := []string{"Create", "Update", "Delete", "Add", "Remove", "Assign"}

	for _, keyword := range managementKeywords {
		if strings.Contains(method, keyword) {
			return true
		}
	}
	return false
}

// isViewMethod checks if the method is a view operation (get, list)
func isViewMethod(method string) bool {
	viewKeywords := []string{"Get", "List", "View", "Search", "Find"}

	for _, keyword := range viewKeywords {
		if strings.Contains(method, keyword) {
			return true
		}
	}
	return false
}

// getEntityFromMethod extracts the entity type from the method name
func getEntityFromMethod(method string) string {
	if strings.Contains(method, "Booking") {
		return "bookings"
	}
	if strings.Contains(method, "Payment") {
		return "payments"
	}
	if strings.Contains(method, "Document") {
		return "documents"
	}
	if strings.Contains(method, "Tenant") {
		return "tenants"
	}
	if strings.Contains(method, "Room") {
		return "rooms"
	}
	if strings.Contains(method, "User") {
		return "users"
	}
	if strings.Contains(method, "Issue") {
		return "issues"
	}
	if strings.Contains(method, "Analytics") {
		return "analytics"
	}
	return "unknown"
}

// isAdminRole checks if the role has admin privileges
func isAdminRole(role string) bool {
	adminRoles := []string{"admin", "super_admin", "wakil_direktorat"}
	for _, adminRole := range adminRoles {
		if role == adminRole {
			return true
		}
	}
	return false
}

// isPublicMethod checks if the method is publicly accessible
func isPublicMethod(method string) bool {
	publicMethods := []string{
		"/base.Auth/Login",
		"/base.Auth/Register",
		"/base.Auth/ForgotPassword",
		"/base.Auth/ResetPassword",
		"/base.Base/HealthCheck",
		"/base.TenantAuth/TenantLogin",
		"/base.TenantAuth/TenantRegister",
		"/base.TenantAuth/VerifyEmail",             // Email verification should be public
		"/base.TenantAuth/ResendVerificationEmail", // Resend verification should be public
	}

	for _, publicMethod := range publicMethods {
		if strings.Contains(method, publicMethod) {
			return true
		}
	}
	return false
}

// contains checks if a slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
