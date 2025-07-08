# Role-Based Access Control (RBAC) Implementation Summary

## Overview
This document summarizes the complete Role-Based Access Control (RBAC) implementation for the Rusunawa multi-tenant system, ensuring that only authorized roles can perform approval actions while maintaining proper audit trails.

## Role Definitions and Permissions

### 1. **wakil_direktorat** (Vice Director)
- **Approval Rights**: ✅ Full approval authority
  - Approve/reject bookings (`ApproveBooking`)
  - Verify/reject manual payments (`VerifyManualPayment`)
  - Approve/reject documents (`ReviewDocument`, `BatchApproveDocuments`)
- **Management Rights**: ✅ Full management access
  - View, create, edit, delete all entities
- **Access Level**: Highest operational authority

### 2. **admin** (Administrator)
- **Approval Rights**: ❌ **NO APPROVAL AUTHORITY**
  - Cannot approve bookings, payments, or documents
- **Management Rights**: ✅ Full management access
  - View, create, edit, delete all entities
  - Access all management interfaces
- **Access Level**: Management only, no approval power

### 3. **super_admin** (System Administrator)
- **Approval Rights**: ✅ Full approval authority (system level)
- **Management Rights**: ✅ Full system access including user management
- **Access Level**: Complete system control

### 4. **penyewa** (Tenant)
- **Approval Rights**: ❌ No admin approval rights
- **Management Rights**: ❌ No admin management access
- **Access Level**: Own data only

## Critical Security Implementation

### Key Security Principle
> **Only `wakil_direktorat` can approve bookings, payments, and documents in operational context.**

### Backend Implementation

#### 1. RBAC Middleware (`admin_auth_middleware.go`)
```go
// Role-based permissions validation
"wakil_direktorat": {
    CanApprove: []string{"bookings", "payments", "documents"}, // ✅ CAN APPROVE
    CanManage:  []string{"tenants", "rooms", "bookings", "payments", "documents"},
}
"admin": {
    CanApprove: []string{}, // ❌ CANNOT APPROVE - KEY RESTRICTION
    CanManage:  []string{"tenants", "rooms", "bookings", "payments", "documents"},
}
```

#### 2. Approval Service (`approval_service.go`)
```go
func (s *ApprovalService) CanApprove(ctx context.Context, entityType string) error {
    role := GetRoleFromContext(ctx)
    
    // CRITICAL: Only wakil_direktorat and super_admin can approve
    if role != "wakil_direktorat" && role != "super_admin" {
        return status.Errorf(codes.PermissionDenied, 
            "insufficient privileges: only wakil_direktorat can approve %s. Current role: %s", 
            entityType, role)
    }
    return nil
}
```

#### 3. Handler Implementations

**Booking Approval Handler:**
```go
func (h *BookingHandler) ApproveBooking(ctx context.Context, req *base.ApproveBookingRequest) (*base.ApproveBookingResponse, error) {
    // SECURITY CHECK: Only wakil_direktorat can approve
    if err := h.approvalService.CanApproveBooking(ctx); err != nil {
        return &base.ApproveBookingResponse{
            Status: &base.MessageStatusResponse{
                Status:  "error",
                Message: fmt.Sprintf("Approval permission denied: %v", err),
            },
        }, nil
    }
    
    // Extract actual approver from context (not from request)
    approverID, approverRole, err := h.approvalService.GetApprovalInfo(ctx)
    // ... rest of implementation
}
```

**Payment Verification Handler:**
```go
func (h *PaymentGRPCHandler) VerifyManualPayment(ctx context.Context, req *proto.VerifyManualPaymentRequest) (*proto.VerifyManualPaymentResponse, error) {
    // SECURITY CHECK: Only wakil_direktorat can verify payments
    if err := h.approvalService.CanApprovePayment(ctx); err != nil {
        return &proto.VerifyManualPaymentResponse{
            Status: &proto.MessageStatusResponse{
                Status:  "error",
                Message: fmt.Sprintf("Payment verification permission denied: %v", err),
            },
        }, nil
    }
    // ... rest of implementation
}
```

**Document Review Handler:**
```go
func (h *DocumentHandler) ReviewDocument(ctx context.Context, req *base.ReviewDocumentRequest) (*base.ReviewDocumentResponse, error) {
    // SECURITY CHECK: Only wakil_direktorat can approve documents
    if err := h.approvalService.CanApproveDocument(ctx); err != nil {
        return &base.ReviewDocumentResponse{
            Status: &base.MessageStatusResponse{
                Status:  "error",
                Message: fmt.Sprintf("Document review permission denied: %v", err),
            },
        }, nil
    }
    // ... rest of implementation
}
```

### Frontend Implementation

#### 1. Role-Based Route Protection (`ProtectedRoute.jsx`)
```jsx
const RoleProtectedRoute = ({ children, requiredRole, requireApprovalPermission = false }) => {
    const { user, isAuthenticated } = useAuth();
    
    if (requireApprovalPermission && user?.role !== 'wakil_direktorat' && user?.role !== 'super_admin') {
        return <div>Access Denied: Only wakil_direktorat can approve</div>;
    }
    // ... rest of implementation
};
```

#### 2. Role-Based UI Controls
- Approval buttons only visible to `wakil_direktorat`
- Management interfaces accessible to `admin` and `wakil_direktorat`
- Clear role indicators in UI

## Protocol Buffer Definitions

### Approval Method Signatures
```protobuf
// Booking approval
message ApproveBookingRequest {
    int32 booking_id = 1;
    int32 approver_id = 2;      // Extracted from JWT context
    bool approved = 3;
    string comments = 4;
}

// Payment verification
message VerifyManualPaymentRequest {
    int32 payment_id = 1;
    int32 verifier_id = 2;      // Extracted from JWT context
    bool approved = 3;
    string verification_notes = 4;
}

// Document review
message ReviewDocumentRequest {
    int32 document_id = 1;
    int32 reviewer_id = 2;      // Extracted from JWT context
    bool approved = 3;
    string notes = 4;
}
```

## Database Schema (Audit Trail)

### Approval Tracking Tables
```sql
-- Booking approvals
CREATE TABLE booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    approved_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    approved_by_role TEXT NOT NULL,
    approved BOOLEAN NOT NULL,
    comments TEXT,
    acted_at TIMESTAMPTZ DEFAULT NOW()
);

-- Payment verifications  
CREATE TABLE payment_verifications (
    verification_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id),
    verified_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    verified_by_role TEXT NOT NULL,
    approved BOOLEAN NOT NULL,
    verification_notes TEXT,
    verified_at TIMESTAMPTZ DEFAULT NOW()
);

-- Document reviews
CREATE TABLE document_reviews (
    review_id SERIAL PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES tenant_documents(doc_id),
    reviewed_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    reviewed_by_role TEXT NOT NULL,
    approved BOOLEAN NOT NULL,
    review_notes TEXT,
    reviewed_at TIMESTAMPTZ DEFAULT NOW()
);

-- Comprehensive audit log
CREATE TABLE approval_audit_log (
    log_id SERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL,
    entity_id INTEGER NOT NULL,
    action_type TEXT NOT NULL,
    performed_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    performed_by_role TEXT NOT NULL,
    old_status TEXT,
    new_status TEXT,
    reason TEXT,
    additional_notes TEXT,
    performed_at TIMESTAMPTZ DEFAULT NOW()
);
```

## Security Guarantees

### 1. Authentication Layer
- JWT token validation for all admin operations
- Role extraction from verified JWT claims
- Context propagation through middleware chain

### 2. Authorization Layer
- Method-level permission checks in middleware
- Handler-level double-validation for approval operations
- Role-based method routing

### 3. Audit Layer
- Complete audit trail for all approval actions
- User identification and role tracking
- Timestamped action logs with reasons

## Testing and Validation

### RBAC Validation Test (`rbac_validation_test.ps1`)
Comprehensive test suite that validates:

1. **Authentication**: All roles can log in with correct credentials
2. **Approval Permissions**: Only `wakil_direktorat` can approve
3. **Management Permissions**: Both `admin` and `wakil_direktorat` can manage
4. **Access Denial**: `penyewa` has no admin access

### Test Scenarios
- ✅ `wakil_direktorat` approves booking → Success
- ❌ `admin` approves booking → Denied
- ✅ `admin` views bookings → Success
- ❌ `penyewa` accesses admin panel → Denied

## Implementation Files

### Backend Files
- `internal/middleware/admin_auth_middleware.go` - RBAC middleware
- `internal/service/rbac/approval_service.go` - Approval logic
- `internal/handler/booking/booking_handler.go` - Booking approvals
- `internal/handler/payment/payment_handler.go` - Payment verifications
- `internal/handler/document/document_handler.go` - Document reviews
- `internal/util/jwt/jwt.go` - JWT handling with user claims

### Frontend Files
- `web/src/user/components/auth/ProtectedRoute.jsx` - Route protection
- `web/src/user/userRoutes.jsx` - Role-based routing

### Database Files
- `migration/db/script/OPTIMIZED_SCHEMA.sql` - Audit tables

### Testing Files
- `testing/rbac_validation_test.ps1` - Comprehensive RBAC test

## Security Best Practices Implemented

1. **Principle of Least Privilege**: Each role has minimal necessary permissions
2. **Defense in Depth**: Multiple validation layers (middleware + handler + service)
3. **Audit Trail**: Complete logging of all approval actions
4. **Context Security**: User information extracted from verified JWT, not request
5. **Role Separation**: Clear distinction between management and approval authorities

## Conclusion

The RBAC implementation ensures that:

- **Only `wakil_direktorat` can approve** bookings, payments, and documents
- **`admin` can manage but not approve** - providing operational separation
- **Complete audit trails** are maintained for compliance
- **Security is enforced** at multiple layers
- **Testing validates** the implementation works correctly

This design provides robust security while maintaining operational flexibility and compliance requirements for the multi-tenant Rusunawa system.
