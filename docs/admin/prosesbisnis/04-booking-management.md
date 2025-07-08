# Proses Manajemen Booking

## 1. Proses Booking Baru dari Penyewa

```mermaid
flowchart TD
    A[Penyewa Login to Portal] --> B[Browse Available Rooms]
    B --> C[Apply Filters: Gender, Type, Price]
    C --> D[View Room Details & Images]
    D --> E[Select Check-in & Check-out Dates]
    E --> F[Choose Rental Type: Harian/Bulanan]
    F --> G[Calculate Total Cost]
    G --> H[Review Booking Summary]
    H --> I{Confirm Booking?}
    
    I -->|No| D
    I -->|Yes| J[Submit Booking Request]
    
    J --> K[Validate Room Availability]
    K --> L{Room Still Available?}
    
    L -->|No| M[Show Unavailable Message]
    M --> B
    
    L -->|Yes| N[Create Booking Record]
    N --> O[Generate Invoice]
    O --> P[Send Confirmation Email]
    P --> Q[Booking Status: Pending]
    Q --> R[Await Admin Review]
    
    style Q fill:#fff3e0
    style M fill:#ffcdd2
    style P fill:#e8f5e8
```

## 2. Admin Review & Approval Workflow

```mermaid
sequenceDiagram
    participant T as Tenant
    participant SYS as System
    participant A as Admin
    participant WD as Wakil Direktorat
    participant PAY as Payment System
    participant EMAIL as Email Service
    
    T->>SYS: Submit Booking Request
    SYS->>A: Notify New Booking
    A->>SYS: Review Booking Details
    A->>SYS: Check Tenant Documents Status
    SYS->>A: Show Tenant Profile & Documents
    
    alt Documents Not Approved
        A->>SYS: Reject Booking - Documents Required
        SYS->>EMAIL: Send Rejection Email
        EMAIL->>T: Documents Required
    else Documents Approved
        A->>WD: Forward for Approval
        WD->>SYS: Review Booking
        WD->>SYS: Approve/Reject Booking
        
        alt Booking Approved
            SYS->>PAY: Generate Payment Invoice
            PAY->>SYS: Invoice Created
            SYS->>EMAIL: Send Approval & Payment Instructions
            EMAIL->>T: Booking Approved - Payment Required
        else Booking Rejected
            SYS->>EMAIL: Send Rejection Email
            EMAIL->>T: Booking Rejected with Reason
        end
    end
```

## 3. RBAC untuk Booking Approval

```mermaid
flowchart TD
    A[Booking Approval Request] --> B[Extract JWT Token]
    B --> C[Decode User Role]
    C --> D{Check User Role}
    
    D -->|admin| E[Can Review Only]
    D -->|wakil_direktorat| F[Can Approve/Reject]
    D -->|super_admin| G[Full Approval Authority]
    D -->|penyewa| H[Access Denied]
    
    E --> I[View Booking Details]
    E --> J[Add Review Notes]
    E --> K[Forward to Wakil Direktorat]
    
    F --> L[Review Booking]
    F --> M{Decision}
    M -->|Approve| N[Update Status: Approved]
    M -->|Reject| O[Update Status: Rejected]
    
    G --> P[Override Any Decision]
    G --> Q[Bulk Approve Operations]
    G --> R[System Configuration Access]
    
    N --> S[Create Approval Audit Record]
    O --> T[Create Rejection Audit Record]
    
    S --> U[Generate Payment Invoice]
    T --> V[Send Rejection Notification]
    
    H --> W[Redirect to Login]
    
    style F fill:#4caf50
    style G fill:#ff9800
    style E fill:#2196f3
    style H fill:#f44336
```

## 4. Booking Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Pending: Booking Submitted
    
    Pending --> UnderReview: Admin Starts Review
    Pending --> Rejected: Auto-reject (Documents Missing)
    
    UnderReview --> Approved: Wakil Direktorat Approves
    UnderReview --> Rejected: Admin/WD Rejects
    UnderReview --> Pending: Request More Info
    
    Approved --> AwaitingPayment: Invoice Generated
    AwaitingPayment --> PaymentVerified: Payment Confirmed
    AwaitingPayment --> Expired: Payment Timeout
    AwaitingPayment --> Cancelled: Tenant Cancels
    
    PaymentVerified --> Confirmed: Booking Confirmed
    Confirmed --> CheckedIn: Tenant Arrives
    CheckedIn --> Active: Stay Begins
    Active --> CheckedOut: Stay Ends
    CheckedOut --> Completed: Process Complete
    
    Rejected --> [*]: Booking Closed
    Expired --> [*]: Booking Closed
    Cancelled --> [*]: Booking Closed
    Completed --> [*]: Booking Archived
    
    state AwaitingPayment {
        [*] --> PaymentPending
        PaymentPending --> PaymentProcessing: Payment Received
        PaymentProcessing --> PaymentVerified: Verification Complete
        PaymentProcessing --> PaymentFailed: Verification Failed
        PaymentFailed --> PaymentPending: Retry Payment
    }
```

## 5. Real-time Status Synchronization

```mermaid
flowchart TD
    A[Payment Status Update] --> B[Database Trigger Fires]
    B --> C[Update Booking Payment Status]
    C --> D[Check Status Consistency]
    D --> E{Status Valid?}
    
    E -->|No| F[Log Validation Error]
    E -->|Yes| G[Broadcast Status Change]
    
    G --> H[Update Admin Dashboard]
    G --> I[Notify Tenant via Email]
    G --> J[Update Mobile App]
    G --> K[Log Audit Trail]
    
    F --> L[Manual Review Required]
    
    K --> M[Status Sync Complete]
    
    style M fill:#c8e6c9
    style F fill:#ffcdd2
    
    subgraph "Trigger Events"
        N[Payment Verified] --> B
        O[Invoice Paid] --> B
        P[Payment Failed] --> B
        Q[Payment Refunded] --> B
    end
```

## 6. Booking Calendar Management

```mermaid
flowchart TD
    A[Admin Access Calendar View] --> B[Select Date Range]
    B --> C[Choose View Type]
    C --> D{Calendar View}
    
    D -->|Monthly| E[Show Month Grid]
    D -->|Weekly| F[Show Week Details]
    D -->|Daily| G[Show Day Schedule]
    
    E --> H[Room Occupancy Overview]
    F --> I[Detailed Booking Timeline]
    G --> J[Hour-by-hour Schedule]
    
    H --> K[Color-coded Status]
    I --> K
    J --> K
    
    K --> L[Available: Green]
    K --> M[Booked: Blue]
    K --> N[Pending: Yellow]
    K --> O[Maintenance: Red]
    
    L --> P[Click to Create Booking]
    M --> Q[Click to View Details]
    N --> R[Click to Review]
    O --> S[Click to Manage Maintenance]
    
    P --> T[New Booking Form]
    Q --> U[Booking Details Modal]
    R --> V[Approval Interface]
    S --> W[Maintenance Log]
    
    style L fill:#c8e6c9
    style M fill:#bbdefb
    style N fill:#fff3e0
    style O fill:#ffcdd2
```

## 7. Conflict Resolution & Overbooking Prevention

```mermaid
sequenceDiagram
    participant T1 as Tenant 1
    participant T2 as Tenant 2
    participant SYS as System
    participant DB as Database
    participant LOCK as Lock Manager
    participant ADMIN as Admin
    
    par Simultaneous Booking Attempts
        T1->>SYS: Request Room A (Date X)
        T2->>SYS: Request Room A (Date X)
    end
    
    SYS->>LOCK: Acquire Lock for Room A
    LOCK->>SYS: Lock Granted to Request 1
    
    SYS->>DB: Check Room A Availability
    DB->>SYS: Room Available
    SYS->>DB: Create Booking for T1
    DB->>SYS: Booking Created
    
    SYS->>LOCK: Release Lock
    LOCK->>SYS: Lock Released
    
    SYS->>LOCK: Acquire Lock for Room A
    LOCK->>SYS: Lock Granted to Request 2
    
    SYS->>DB: Check Room A Availability
    DB->>SYS: Room Unavailable (Conflict)
    SYS->>T2: Room No Longer Available
    
    SYS->>T2: Suggest Alternative Rooms
    T2->>SYS: Select Alternative Room B
    SYS->>DB: Create Booking for T2 (Room B)
    DB->>SYS: Booking Created
    
    SYS->>ADMIN: Log Potential Conflict Attempt
```

## 8. Booking Analytics Dashboard

```mermaid
graph TB
    A[Booking Management Dashboard] --> B[Booking Statistics]
    A --> C[Revenue Metrics]
    A --> D[Approval Analytics]
    A --> E[Occupancy Trends]
    
    B --> B1[Total Bookings: 156]
    B --> B2[Pending Approvals: 12]
    B --> B3[Success Rate: 89%]
    B --> B4[Average Booking Value: Rp 2.1M]
    
    C --> C1[Monthly Revenue: Rp 45M]
    C --> C2[Revenue Growth: +15%]
    C --> C3[Top Revenue Rooms]
    C --> C4[Revenue by Tenant Type]
    
    D --> D1[Approval Time: 1.5 days avg]
    D --> D2[Rejection Rate: 8%]
    D --> D3[Top Rejection Reasons]
    D --> D4[Approver Performance]
    
    E --> E1[Current Occupancy: 78%]
    E --> E2[Projected Occupancy]
    E --> E3[Seasonal Patterns]
    E --> E4[Peak Booking Hours]
    
    style B1 fill:#e8f5e8
    style C1 fill:#fff3e0
    style D1 fill:#fce4ec
    style E1 fill:#e3f2fd
```

## 9. Automated Booking Reminders

```mermaid
flowchart TD
    A[Booking System Scheduler] --> B[Daily Reminder Check]
    B --> C[Query Upcoming Events]
    C --> D{Event Types}
    
    D -->|Check-in Tomorrow| E[Send Check-in Reminder]
    D -->|Payment Due| F[Send Payment Reminder]
    D -->|Booking Expires| G[Send Expiry Warning]
    D -->|Check-out Tomorrow| H[Send Check-out Reminder]
    
    E --> I[Include: Room Details, Contact Info]
    F --> J[Include: Payment Link, Amount Due]
    G --> K[Include: Extension Options]
    H --> L[Include: Check-out Procedures]
    
    I --> M[Send Email + SMS]
    J --> M
    K --> M
    L --> M
    
    M --> N[Log Notification Sent]
    N --> O{Delivery Status}
    
    O -->|Success| P[Mark as Sent]
    O -->|Failed| Q[Retry Delivery]
    
    Q --> R[Escalate to Admin if 3 Failures]
    
    style P fill:#c8e6c9
    style R fill:#ffcdd2
```

## Database Schema untuk Booking Management

```mermaid
erDiagram
    BOOKINGS {
        booking_id SERIAL PK
        tenant_id INTEGER FK
        room_id INTEGER FK
        rental_type_id INTEGER FK
        check_in_date DATE
        check_out_date DATE
        total_amount DECIMAL
        status booking_status "pending, approved, rejected, cancelled"
        payment_status payment_status "pending, verified, failed"
        booking_notes TEXT
        rejection_reason TEXT
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
        approved_by INTEGER FK
        approved_at TIMESTAMPTZ
    }
    
    BOOKING_APPROVALS {
        approval_id SERIAL PK
        booking_id INTEGER FK
        approver_id INTEGER FK
        approval_type TEXT "admin_review, wakil_direktorat_approval"
        status TEXT "approved, rejected"
        notes TEXT
        approved_at TIMESTAMPTZ
        ip_address INET
        user_agent TEXT
    }
    
    BOOKING_STATUS_HISTORY {
        history_id SERIAL PK
        booking_id INTEGER FK
        old_status TEXT
        new_status TEXT
        changed_by INTEGER FK
        change_reason TEXT
        changed_at TIMESTAMPTZ
        additional_data JSONB
    }
    
    BOOKING_CONFLICTS {
        conflict_id SERIAL PK
        room_id INTEGER FK
        conflict_date DATE
        booking1_id INTEGER FK
        booking2_id INTEGER FK
        resolved_by INTEGER FK
        resolution_notes TEXT
        resolved_at TIMESTAMPTZ
    }
    
    BOOKING_REMINDERS {
        reminder_id SERIAL PK
        booking_id INTEGER FK
        reminder_type TEXT "checkin, payment, expiry, checkout"
        scheduled_at TIMESTAMPTZ
        sent_at TIMESTAMPTZ
        delivery_status TEXT "pending, sent, failed"
        retry_count INTEGER
    }
    
    BOOKINGS ||--o{ BOOKING_APPROVALS : has
    BOOKINGS ||--o{ BOOKING_STATUS_HISTORY : tracks
    BOOKINGS ||--o{ BOOKING_CONFLICTS : may_have
    BOOKINGS ||--o{ BOOKING_REMINDERS : has
```

## Key Features

### Smart Approval Workflow
- **Role-based Approval**: Only wakil_direktorat dan super_admin dapat approve
- **Document Validation**: Automatic check untuk document status
- **Audit Trail**: Complete tracking untuk semua approval actions
- **Bulk Operations**: Mass approval untuk qualified bookings

### Real-time Synchronization
- **Status Updates**: Automatic sync between payment dan booking status
- **Conflict Prevention**: Database locks prevent overbooking
- **Live Updates**: Real-time dashboard updates
- **Mobile Sync**: Push notifications untuk status changes

### Advanced Analytics
- **Performance Metrics**: Detailed approval dan rejection analytics
- **Revenue Tracking**: Real-time revenue monitoring
- **Predictive Analytics**: Occupancy forecasting
- **Trend Analysis**: Historical pattern analysis

### Automated Communications
- **Email Notifications**: Automated emails untuk status changes
- **SMS Reminders**: Critical reminders via SMS
- **Push Notifications**: Mobile app notifications
- **Scheduled Reminders**: Automatic reminder system

## Business Rules

### Booking Validation Rules
1. **Document Requirement**: Tenants must have approved documents
2. **Gender Compliance**: Room gender must match tenant gender
3. **Capacity Limits**: Booking cannot exceed room capacity
4. **Date Validation**: Check-in must be before check-out

### Approval Authority Rules
1. **Admin Role**: Can review and add notes only
2. **Wakil Direktorat**: Can approve/reject after admin review
3. **Super Admin**: Can override any decision
4. **Audit Requirement**: All approvals must be logged

### Payment Integration Rules
1. **Payment Timeout**: Bookings expire after 24 hours without payment
2. **Refund Policy**: Cancellations before check-in get 80% refund
3. **Late Payment**: Grace period of 2 hours for payment completion
4. **Failed Payment**: Automatic retry mechanism with notification

### Status Transition Rules
1. **Linear Progression**: Status must follow defined lifecycle
2. **No Backward Movement**: Cannot revert to previous status (except cancellation)
3. **Admin Override**: Super admin can force status changes
4. **Audit Logging**: All status changes must be logged with reason
