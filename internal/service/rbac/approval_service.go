package rbac

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Context key types for admin authentication (matching middleware)
type contextKey string

const (
	adminUserIDKey contextKey = "admin_user_id"
	adminRoleKey   contextKey = "admin_role"
	adminEmailKey  contextKey = "admin_email"
	adminNameKey   contextKey = "admin_name"
)

// ApprovalService handles role-based approval logic
type ApprovalService struct {
	jwtManager *jwt.JWTManager
}

// NewApprovalService creates a new approval service
func NewApprovalService() *ApprovalService { // Get JWT secret from environment or use default
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-super-secret-key" // Must match the default used in auth generation
	}

	jwtManager := jwt.NewJWTManager(jwtSecret, 24*time.Hour)
	return &ApprovalService{
		jwtManager: jwtManager,
	}
}

// CanApprove checks if the user can perform approval actions
func (s *ApprovalService) CanApprove(ctx context.Context, entityType string) error {
	role := GetRoleFromContext(ctx)
	userID := GetUserIDFromContext(ctx)

	if userID == 0 {
		return status.Errorf(codes.Unauthenticated, "user not authenticated")
	}

	// Only wakil_direktorat and super_admin can approve
	if role != "wakil_direktorat" && role != "super_admin" {
		return status.Errorf(codes.PermissionDenied,
			"insufficient privileges: only wakil_direktorat can approve %s. Current role: %s",
			entityType, role)
	}

	return nil
}

// CanManage checks if the user can perform management actions (CRUD)
func (s *ApprovalService) CanManage(ctx context.Context, entityType string) error {
	role := GetRoleFromContext(ctx)
	userID := GetUserIDFromContext(ctx)

	if userID == 0 {
		return status.Errorf(codes.Unauthenticated, "user not authenticated")
	}

	// admin, wakil_direktorat, and super_admin can manage
	allowedRoles := []string{"admin", "wakil_direktorat", "super_admin"}
	for _, allowedRole := range allowedRoles {
		if role == allowedRole {
			return nil
		}
	}

	return status.Errorf(codes.PermissionDenied,
		"insufficient privileges: role '%s' cannot manage %s", role, entityType)
}

// CanView checks if the user can view entities
func (s *ApprovalService) CanView(ctx context.Context, entityType string) error {
	role := GetRoleFromContext(ctx)
	userID := GetUserIDFromContext(ctx)

	if userID == 0 {
		return status.Errorf(codes.Unauthenticated, "user not authenticated")
	}

	// All admin roles can view
	allowedRoles := []string{"admin", "wakil_direktorat", "super_admin"}
	for _, allowedRole := range allowedRoles {
		if role == allowedRole {
			return nil
		}
	}

	return status.Errorf(codes.PermissionDenied,
		"insufficient privileges: role '%s' cannot view %s", role, entityType)
}

// GetApprovalInfo extracts approval information from context
func (s *ApprovalService) GetApprovalInfo(ctx context.Context) (userID int, role string, err error) {
	userID = GetUserIDFromContext(ctx)
	role = GetRoleFromContext(ctx)

	if userID == 0 || role == "" {
		return 0, "", status.Errorf(codes.Unauthenticated, "approval information not found in context")
	}

	// Verify this role can perform approvals
	if err := s.CanApprove(ctx, "any"); err != nil {
		return 0, "", err
	}

	return userID, role, nil
}

// LogApprovalAction logs approval actions for audit trail
func (s *ApprovalService) LogApprovalAction(ctx context.Context, entityType string, entityID int, action string, oldStatus string, newStatus string, reason string, notes string) error {
	userID := GetUserIDFromContext(ctx)
	role := GetRoleFromContext(ctx)

	// This would typically insert into approval_audit_log table
	// For now, we'll log to application logs
	fmt.Printf("APPROVAL AUDIT: User %d (role: %s) performed %s on %s %d: %s -> %s. Reason: %s, Notes: %s\n",
		userID, role, action, entityType, entityID, oldStatus, newStatus, reason, notes)

	return nil
}

// Helper functions to extract values from context
func GetUserIDFromContext(ctx context.Context) int {
	if userID, ok := ctx.Value(adminUserIDKey).(int); ok {
		return userID
	}

	// Try to extract from JWT if not in context
	if userID, _, _, _ := extractJWTFromContext(ctx); userID != 0 {
		return userID
	}

	return 0
}

func GetRoleFromContext(ctx context.Context) string {
	if role, ok := ctx.Value(adminRoleKey).(string); ok {
		return role
	}

	// Try to extract from JWT if not in context
	if _, role, _, _ := extractJWTFromContext(ctx); role != "" {
		return role
	}

	return ""
}

func GetEmailFromContext(ctx context.Context) string {
	if email, ok := ctx.Value(adminEmailKey).(string); ok {
		return email
	}

	// Try to extract from JWT if not in context
	if _, _, email, _ := extractJWTFromContext(ctx); email != "" {
		return email
	}

	return ""
}

func GetNameFromContext(ctx context.Context) string {
	if name, ok := ctx.Value(adminNameKey).(string); ok {
		return name
	}

	// Try to extract from JWT if not in context
	if _, _, _, name := extractJWTFromContext(ctx); name != "" {
		return name
	}

	return ""
}

// extractJWTFromContext extracts JWT token from gRPC metadata and returns user info
func extractJWTFromContext(ctx context.Context) (userID int, role string, email string, name string) {
	// Extract metadata from gRPC context
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		fmt.Printf("DEBUG: No metadata found in context\n")
		return 0, "", "", ""
	}

	// Debug: Print all metadata keys
	fmt.Printf("DEBUG: Available metadata keys: ")
	for key := range md {
		fmt.Printf("%s ", key)
	}
	fmt.Printf("\n")

	// Look for authorization header - gRPC gateway converts HTTP headers to lowercase
	// and may use different formats
	var authHeader string

	// Try multiple possible header formats
	authHeaderKeys := []string{"authorization", "Authorization", "grpcgateway-authorization"}

	for _, key := range authHeaderKeys {
		if authHeaders := md.Get(key); len(authHeaders) > 0 {
			authHeader = authHeaders[0]
			fmt.Printf("DEBUG: Found auth header with key '%s': %s\n", key, authHeader[:min(len(authHeader), 20)])
			break
		}
	}

	if authHeader == "" {
		fmt.Printf("DEBUG: No authorization header found\n")
		return 0, "", "", ""
	}

	if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		fmt.Printf("DEBUG: Authorization header doesn't start with 'Bearer ': %s\n", authHeader[:min(len(authHeader), 20)])
		return 0, "", "", ""
	}

	// Extract token
	tokenString := authHeader[7:] // Remove "Bearer " prefix
	fmt.Printf("DEBUG: Extracted token: %s...\n", tokenString[:min(len(tokenString), 20)])
	// Get JWT secret from environment or use default
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-super-secret-key" // Must match the default used in auth generation
	}
	// Initialize JWT manager for token verification
	jwtManager := jwt.NewJWTManager(jwtSecret, 24*time.Hour)

	// Verify and parse token - use VerifyUserToken for admin tokens
	claims, err := jwtManager.VerifyUserToken(tokenString)
	if err != nil {
		fmt.Printf("DEBUG: Token verification failed: %v\n", err)
		return 0, "", "", ""
	}

	// UserClaims has UserID as int, no conversion needed
	fmt.Printf("DEBUG: Successfully extracted user info - ID: %d, Role: %s, Email: %s\n", claims.UserID, claims.Role, claims.Email)
	return claims.UserID, claims.Role, claims.Email, claims.Name
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Role-based permission constants
const (
	EntityBooking  = "booking"
	EntityPayment  = "payment"
	EntityDocument = "document"
	EntityTenant   = "tenant"
	EntityRoom     = "room"
	EntityUser     = "user"
	EntityIssue    = "issue"

	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionCreate  = "create"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionView    = "view"
)

// Role constants
const (
	RoleAdmin           = "admin"
	RoleWakilDirektorat = "wakil_direktorat"
	RoleSuperAdmin      = "super_admin"
	RolePenyewa         = "penyewa"
)

// Permission validation functions for specific entities
func (s *ApprovalService) CanApproveBooking(ctx context.Context) error {
	return s.CanApprove(ctx, EntityBooking)
}

func (s *ApprovalService) CanApprovePayment(ctx context.Context) error {
	return s.CanApprove(ctx, EntityPayment)
}

func (s *ApprovalService) CanApproveDocument(ctx context.Context) error {
	return s.CanApprove(ctx, EntityDocument)
}

func (s *ApprovalService) CanManageBooking(ctx context.Context) error {
	return s.CanManage(ctx, EntityBooking)
}

func (s *ApprovalService) CanManagePayment(ctx context.Context) error {
	return s.CanManage(ctx, EntityPayment)
}

func (s *ApprovalService) CanManageDocument(ctx context.Context) error {
	return s.CanManage(ctx, EntityDocument)
}

func (s *ApprovalService) CanManageTenant(ctx context.Context) error {
	return s.CanManage(ctx, EntityTenant)
}

func (s *ApprovalService) CanManageRoom(ctx context.Context) error {
	return s.CanManage(ctx, EntityRoom)
}

func (s *ApprovalService) CanManageUser(ctx context.Context) error {
	role := GetRoleFromContext(ctx)
	// Only super_admin can manage users
	if role != RoleSuperAdmin {
		return status.Errorf(codes.PermissionDenied,
			"insufficient privileges: only super_admin can manage users. Current role: %s", role)
	}
	return nil
}
