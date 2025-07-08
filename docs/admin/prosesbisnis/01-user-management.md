# Proses Manajemen Pengguna Admin

## 1. Proses Login & Autentikasi Admin

```mermaid
flowchart TD
    A[Admin Access Login Page] --> B[Input Email & Password]
    B --> C[Submit Login Form]
    C --> D{Validate Credentials}
    D -->|Invalid| E[Show Error Message]
    E --> B
    D -->|Valid| F[Generate JWT Token]
    F --> G[Store Token in Browser]
    G --> H[Redirect to Dashboard]
    H --> I[Load User Role & Permissions]
    I --> J[Display Role-based Menu]
    
    style A fill:#e1f5fe
    style J fill:#c8e6c9
    style E fill:#ffcdd2
```

## 2. Role-based Access Control (RBAC)

```mermaid
flowchart TD
    A[User Login Success] --> B[Extract JWT Token]
    B --> C[Decode User Role]
    C --> D{Check User Role}
    
    D -->|super_admin| E[Full System Access]
    D -->|wakil_direktorat| F[Approval Authority]
    D -->|admin| G[Management Access Only]
    D -->|penyewa| H[Tenant Portal Access]
    
    E --> I[Can Manage Users]
    E --> J[Can Approve All]
    E --> K[System Configuration]
    
    F --> L[Can Approve Bookings]
    F --> M[Can Approve Payments]
    F --> N[Can Approve Documents]
    
    G --> O[View & Manage Data]
    G --> P[Cannot Approve]
    G --> Q[Limited Analytics]
    
    H --> R[Tenant Dashboard]
    H --> S[Personal Bookings]
    H --> T[Document Upload]
    
    style E fill:#4caf50
    style F fill:#ff9800
    style G fill:#2196f3
    style H fill:#9c27b0
```

## 3. Proses Registrasi Admin Baru

```mermaid
sequenceDiagram
    participant SA as Super Admin
    participant SYS as System
    participant DB as Database
    participant EMAIL as Email Service
    participant NA as New Admin
    
    SA->>SYS: Access User Management
    SA->>SYS: Create New Admin
    SYS->>SA: Show Registration Form
    SA->>SYS: Fill Admin Details (Name, Email, Role)
    SYS->>DB: Validate Email Uniqueness
    DB->>SYS: Email Available
    SYS->>DB: Create User Record
    DB->>SYS: User Created with ID
    SYS->>EMAIL: Send Welcome Email with Temp Password
    EMAIL->>NA: Receive Welcome Email
    NA->>SYS: First Login with Temp Password
    SYS->>NA: Force Password Change
    NA->>SYS: Set New Password
    SYS->>DB: Update Password Hash
    DB->>SYS: Password Updated
    SYS->>NA: Login Success with New Password
```

## 4. Proses Manajemen Role & Permission

```mermaid
flowchart TD
    A[Super Admin Dashboard] --> B[Access User Management]
    B --> C[Select User to Modify]
    C --> D[View Current Role & Permissions]
    D --> E{Action Required}
    
    E -->|Change Role| F[Select New Role]
    E -->|Deactivate User| G[Confirm Deactivation]
    E -->|Reset Password| H[Generate Temp Password]
    E -->|Update Profile| I[Modify User Details]
    
    F --> J[Update Role in Database]
    G --> K[Set User Status to Inactive]
    H --> L[Send New Password via Email]
    I --> M[Update User Profile]
    
    J --> N[Role Change Audit Log]
    K --> O[Deactivation Audit Log]
    L --> P[Password Reset Audit Log]
    M --> Q[Profile Update Audit Log]
    
    N --> R[Notify User of Role Change]
    O --> S[System Access Revoked]
    P --> T[User Must Change Password]
    Q --> U[Changes Applied Successfully]
    
    style A fill:#e1f5fe
    style R fill:#c8e6c9
    style S fill:#ffcdd2
    style T fill:#fff3e0
    style U fill:#c8e6c9
```

## 5. Audit Trail untuk User Management

```mermaid
erDiagram
    USER_AUDIT_LOG {
        audit_id SERIAL PK
        user_id INTEGER FK
        action_type TEXT "login, logout, role_change, password_reset"
        performed_by INTEGER FK "admin who performed action"
        old_value TEXT "previous state"
        new_value TEXT "new state"
        ip_address INET
        user_agent TEXT
        created_at TIMESTAMPTZ
        details JSONB "additional context"
    }
    
    USERS {
        user_id SERIAL PK
        email TEXT UNIQUE
        password_hash TEXT
        role user_role "admin, wakil_direktorat, super_admin"
        is_active BOOLEAN
        last_login TIMESTAMPTZ
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
    }
    
    USER_SESSIONS {
        session_id UUID PK
        user_id INTEGER FK
        jwt_token_hash TEXT
        expires_at TIMESTAMPTZ
        ip_address INET
        user_agent TEXT
        is_active BOOLEAN
        created_at TIMESTAMPTZ
    }
    
    USERS ||--o{ USER_AUDIT_LOG : has
    USERS ||--o{ USER_SESSIONS : has
    USERS ||--o{ USER_AUDIT_LOG : performed_by
```

## Key Features

### Security
- **JWT Authentication**: Stateless token-based authentication
- **Password Hashing**: bcrypt dengan salt rounds
- **Session Management**: Active session tracking
- **Audit Logging**: Complete audit trail untuk semua user actions

### Authorization
- **Role-based Access**: Hierarchical permission system
- **Route Protection**: Frontend dan backend route guards
- **API Security**: gRPC interceptors untuk authorization
- **Resource Access**: Fine-grained permission control

### User Experience
- **Auto-logout**: Session timeout otomatis
- **Password Policy**: Strong password requirements
- **Email Notifications**: Welcome emails dan password resets
- **Role Indicators**: Clear visual role indicators di UI

## Error Handling

### Common Scenarios
1. **Invalid Credentials**: Clear error messages
2. **Session Expired**: Automatic redirect to login
3. **Insufficient Permissions**: Access denied dengan explanation
4. **Network Issues**: Retry mechanisms dan offline indicators

### Recovery Procedures
1. **Forgotten Password**: Self-service password reset
2. **Account Lockout**: Admin unlock procedures
3. **Role Confusion**: Clear role description dan capabilities
4. **System Maintenance**: Graceful degradation messaging
