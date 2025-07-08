# Proses Manajemen Pembayaran (Payment Management)

## 1. Proses Pembayaran Manual

```mermaid
flowchart TD
    A[Booking Approved] --> B[Generate Invoice]
    B --> C[Send Payment Instructions]
    C --> D[Tenant Receives Invoice]
    D --> E[Tenant Makes Bank Transfer]
    E --> F[Tenant Uploads Payment Proof]
    F --> G[Admin Receives Notification]
    G --> H[Admin Reviews Payment Proof]
    H --> I{Payment Proof Valid?}
    
    I -->|Invalid| J[Request Better Proof]
    I -->|Valid| K[Forward to Wakil Direktorat]
    
    J --> L[Send Reupload Request]
    L --> F
    
    K --> M[Wakil Direktorat Review]
    M --> N{Approve Payment?}
    
    N -->|Reject| O[Payment Rejected]
    N -->|Approve| P[Payment Verified]
    
    O --> Q[Send Rejection Notification]
    O --> R[Update Status: Failed]
    
    P --> S[Update Status: Verified]
    P --> T[Update Booking Status]
    P --> U[Send Confirmation Email]
    P --> V[Generate Receipt]
    
    style P fill:#c8e6c9
    style O fill:#ffcdd2
    style J fill:#fff3e0
```

## 2. Proses Integrasi Midtrans

```mermaid
sequenceDiagram
    participant T as Tenant
    participant FE as Frontend
    participant BE as Backend
    participant MT as Midtrans
    participant DB as Database
    participant EMAIL as Email Service
    
    T->>FE: Choose Midtrans Payment
    FE->>BE: Request Payment Token
    BE->>MT: Create Transaction
    MT->>BE: Return Snap Token
    BE->>DB: Save Transaction Record
    BE->>FE: Return Snap Token
    FE->>MT: Open Midtrans Snap
    T->>MT: Complete Payment
    MT->>BE: Send Notification (Webhook)
    BE->>MT: Verify Transaction Status
    MT->>BE: Return Transaction Details
    BE->>DB: Update Payment Status
    BE->>DB: Update Booking Status
    BE->>EMAIL: Send Confirmation
    EMAIL->>T: Payment Success Email
    
    alt Payment Failed
        MT->>BE: Send Failed Notification
        BE->>DB: Update Status to Failed
        BE->>EMAIL: Send Failed Notification
        EMAIL->>T: Payment Failed Email
    end
```

## 3. RBAC untuk Payment Approval

```mermaid
flowchart TD
    A[Payment Approval Request] --> B[Check User Authentication]
    B --> C[Extract JWT Token]
    C --> D[Decode User Role]
    D --> E{Validate User Role}
    
    E -->|admin| F[View Only Access]
    E -->|wakil_direktorat| G[Full Approval Authority]
    E -->|super_admin| H[Override Authority]
    E -->|penyewa| I[Access Denied]
    
    F --> J[Can View Payment Details]
    F --> K[Can Add Review Notes]
    F --> L[Cannot Approve/Reject]
    F --> M[Forward to Wakil Direktorat]
    
    G --> N[Review Payment Proof]
    G --> O[Verify Bank Transaction]
    G --> P{Decision}
    P -->|Approve| Q[Update Status: Verified]
    P -->|Reject| R[Update Status: Failed]
    
    H --> S[Override Any Decision]
    H --> T[Bulk Approve Payments]
    H --> U[System Configuration]
    
    Q --> V[Create Approval Audit Record]
    R --> W[Create Rejection Audit Record]
    
    V --> X[Trigger Status Synchronization]
    W --> Y[Send Rejection Notification]
    
    I --> Z[Redirect to Login]
    
    style G fill:#4caf50
    style H fill:#ff9800
    style F fill:#2196f3
    style I fill:#f44336
```

## 4. Payment Status Synchronization

```mermaid
flowchart TD
    A[Payment Status Change] --> B[Database Trigger Activated]
    B --> C[Update Related Records]
    
    C --> D[Update Booking Payment Status]
    C --> E[Update Invoice Status]
    C --> F[Update Transaction Log]
    
    D --> G[Check Status Consistency]
    E --> G
    F --> G
    
    G --> H{All Status Consistent?}
    
    H -->|No| I[Log Inconsistency Error]
    H -->|Yes| J[Broadcast Change Event]
    
    I --> K[Queue Manual Review]
    I --> L[Send Alert to Admin]
    
    J --> M[Update Admin Dashboard]
    J --> N[Send Real-time Notification]
    J --> O[Update Mobile App]
    J --> P[Log Audit Trail]
    
    P --> Q[Synchronization Complete]
    
    style Q fill:#c8e6c9
    style I fill:#ffcdd2
    
    subgraph "Trigger Sources"
        R[Payment Verified] --> A
        S[Payment Failed] --> A
        T[Payment Refunded] --> A
        U[Midtrans Callback] --> A
    end
```

## 5. Invoice Management Workflow

```mermaid
stateDiagram-v2
    [*] --> Draft: Create Invoice
    
    Draft --> Sent: Send to Tenant
    Sent --> PartiallyPaid: Partial Payment Received
    Sent --> Paid: Full Payment Received
    Sent --> Overdue: Payment Deadline Passed
    
    PartiallyPaid --> Paid: Remaining Payment Received
    PartiallyPaid --> Overdue: Deadline Passed
    
    Overdue --> Paid: Late Payment Received
    Overdue --> Cancelled: Cancel Invoice
    
    Paid --> Completed: Invoice Closed
    Cancelled --> [*]: Invoice Archived
    Completed --> [*]: Invoice Archived
    
    state Sent {
        [*] --> PaymentPending
        PaymentPending --> PaymentProcessing: Payment Detected
        PaymentProcessing --> PaymentVerified: Verification Complete
        PaymentVerified --> PaymentPending: Partial Payment
    }
    
    state Overdue {
        [*] --> FirstReminder
        FirstReminder --> SecondReminder: +24 hours
        SecondReminder --> FinalNotice: +48 hours
        FinalNotice --> CollectionProcess: +72 hours
    }
```

## 6. Payment Reconciliation Process

```mermaid
flowchart TD
    A[Daily Reconciliation Job] --> B[Fetch Bank Statement]
    B --> C[Fetch Midtrans Transactions]
    C --> D[Fetch Manual Payments]
    D --> E[Cross-reference Transactions]
    
    E --> F{Transaction Matching}
    
    F -->|Perfect Match| G[Mark as Reconciled]
    F -->|Partial Match| H[Flag for Review]
    F -->|No Match| I[Flag as Unmatched]
    
    G --> J[Update Reconciliation Status]
    H --> K[Generate Review Report]
    I --> L[Generate Exception Report]
    
    K --> M[Admin Review Required]
    L --> N[Manual Investigation]
    
    M --> O{Review Decision}
    O -->|Approve| P[Manual Reconciliation]
    O -->|Reject| Q[Return to Investigation]
    
    N --> R[Research Transaction]
    R --> S{Found Match?}
    S -->|Yes| T[Manual Matching]
    S -->|No| U[Escalate to Finance]
    
    P --> V[Update Records]
    T --> V
    
    V --> W[Generate Daily Report]
    W --> X[Send to Stakeholders]
    
    style G fill:#c8e6c9
    style H fill:#fff3e0
    style I fill:#ffcdd2
```

## 7. Payment Analytics Dashboard

```mermaid
graph TB
    A[Payment Management Dashboard] --> B[Revenue Metrics]
    A --> C[Payment Processing Stats]
    A --> D[Approval Analytics]
    A --> E[Forecasting Data]
    
    B --> B1[Total Revenue: Rp 125M]
    B --> B2[Monthly Growth: +18%]
    B --> B3[Average Payment: Rp 2.3M]
    B --> B4[Revenue by Channel]
    
    C --> C1[Midtrans Success: 94%]
    C --> C2[Manual Processing: 6%]
    C --> C3[Average Processing Time: 2.1 hours]
    C --> C4[Failed Payments: 3%]
    
    D --> D1[Pending Approvals: 8]
    D --> D2[Approval Time: 1.2 hours avg]
    D --> D3[Rejection Rate: 4%]
    D --> D4[Top Approval Officers]
    
    E --> E1[Next Month Projection: Rp 142M]
    E --> E2[Seasonal Trends]
    E --> E3[Payment Pattern Analysis]
    E --> E4[Risk Assessment]
    
    style B1 fill:#e8f5e8
    style C1 fill:#e3f2fd
    style D1 fill:#fff3e0
    style E1 fill:#fce4ec
```

## 8. Refund Management Process

```mermaid
flowchart TD
    A[Refund Request Initiated] --> B[Validate Refund Eligibility]
    B --> C{Eligible for Refund?}
    
    C -->|No| D[Send Rejection Notification]
    C -->|Yes| E[Calculate Refund Amount]
    
    E --> F[Apply Refund Policy]
    F --> G{Refund Type}
    
    G -->|Cancellation Before Check-in| H[80% Refund]
    G -->|Cancellation After Check-in| I[50% Refund]
    G -->|System Error| J[100% Refund]
    G -->|Service Issue| K[Negotiate Refund]
    
    H --> L[Admin Review Required]
    I --> L
    J --> M[Auto-approve Refund]
    K --> N[Management Review]
    
    L --> O{Admin Decision}
    O -->|Approve| P[Process Refund]
    O -->|Reject| Q[Send Rejection]
    
    N --> R{Management Decision}
    R -->|Approve| P
    R -->|Reject| Q
    
    M --> P
    
    P --> S{Refund Method}
    S -->|Midtrans| T[Process Midtrans Refund]
    S -->|Manual Payment| U[Manual Bank Transfer]
    
    T --> V[Update Transaction Status]
    U --> W[Generate Transfer Instructions]
    
    V --> X[Send Refund Confirmation]
    W --> Y[Process Manual Transfer]
    Y --> X
    
    Q --> Z[Log Rejection Reason]
    D --> Z
    
    style P fill:#c8e6c9
    style Q fill:#ffcdd2
    style D fill:#ffcdd2
```

## 9. Payment Security & Fraud Detection

```mermaid
flowchart TD
    A[Payment Received] --> B[Security Validation]
    B --> C[Check Payment Amount]
    C --> D[Validate Bank Details]
    D --> E[Verify Time Stamps]
    E --> F[Cross-check IP Address]
    F --> G{Security Checks Pass?}
    
    G -->|Fail| H[Flag as Suspicious]
    G -->|Pass| I[Proceed to Verification]
    
    H --> J[Automatic Hold]
    J --> K[Notify Security Team]
    K --> L[Manual Investigation]
    
    L --> M{Investigation Result}
    M -->|Legitimate| N[Release Hold]
    M -->|Fraudulent| O[Reject Payment]
    M -->|Suspicious| P[Request Additional Verification]
    
    N --> I
    O --> Q[Report to Authorities]
    P --> R[Request Additional Documents]
    
    I --> S[Normal Processing Flow]
    
    style H fill:#ff5722
    style O fill:#f44336
    style S fill:#4caf50
    
    subgraph "Fraud Detection Rules"
        T[Amount >Rp 10M] --> H
        U[Multiple Payments Same Day] --> H
        V[Different Bank Different Name] --> H
        W[Unusual Hour Transaction] --> H
    end
```

## Database Schema untuk Payment Management

```mermaid
erDiagram
    PAYMENTS {
        payment_id SERIAL PK
        booking_id INTEGER FK
        invoice_id INTEGER FK
        amount DECIMAL
        payment_method payment_method "manual, midtrans"
        status payment_status "pending, verified, failed, refunded"
        payment_proof_path TEXT "for manual payments"
        transaction_id TEXT "midtrans transaction ID"
        bank_reference TEXT "bank transfer reference"
        payment_date TIMESTAMPTZ
        verified_by INTEGER FK
        verified_at TIMESTAMPTZ
        verification_notes TEXT
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
    }
    
    PAYMENT_APPROVALS {
        approval_id SERIAL PK
        payment_id INTEGER FK
        approver_id INTEGER FK
        status TEXT "approved, rejected"
        approval_notes TEXT
        approved_at TIMESTAMPTZ
        ip_address INET
        user_agent TEXT
    }
    
    INVOICES {
        invoice_id SERIAL PK
        booking_id INTEGER FK
        invoice_number TEXT UNIQUE
        total_amount DECIMAL
        tax_amount DECIMAL
        admin_fee DECIMAL
        status invoice_status "unpaid, partially_paid, paid"
        due_date DATE
        payment_terms TEXT
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
    }
    
    MIDTRANS_TRANSACTIONS {
        transaction_id TEXT PK
        payment_id INTEGER FK
        order_id TEXT
        gross_amount DECIMAL
        transaction_status TEXT
        transaction_time TIMESTAMPTZ
        settlement_time TIMESTAMPTZ
        payment_type TEXT
        fraud_status TEXT
        status_code TEXT
        status_message TEXT
        webhook_received_at TIMESTAMPTZ
        raw_response JSONB
    }
    
    PAYMENT_RECONCILIATION {
        reconciliation_id SERIAL PK
        payment_id INTEGER FK
        bank_transaction_id TEXT
        reconciliation_date DATE
        reconciled_by INTEGER FK
        reconciliation_status TEXT "matched, unmatched, disputed"
        reconciliation_notes TEXT
        amount_difference DECIMAL
        created_at TIMESTAMPTZ
    }
    
    REFUNDS {
        refund_id SERIAL PK
        payment_id INTEGER FK
        refund_amount DECIMAL
        refund_reason TEXT
        refund_method TEXT "midtrans, manual"
        status TEXT "pending, processed, failed"
        requested_by INTEGER FK
        approved_by INTEGER FK
        processed_at TIMESTAMPTZ
        refund_reference TEXT
        created_at TIMESTAMPTZ
    }
    
    PAYMENTS ||--o{ PAYMENT_APPROVALS : has
    PAYMENTS ||--o{ MIDTRANS_TRANSACTIONS : may_have
    PAYMENTS ||--o{ PAYMENT_RECONCILIATION : may_have
    PAYMENTS ||--o{ REFUNDS : may_have
    INVOICES ||--o{ PAYMENTS : receives
```

## Key Features

### Dual Payment Channels
- **Manual Payments**: Bank transfer dengan upload bukti pembayaran
- **Midtrans Integration**: Real-time payment processing dengan multiple methods
- **Automatic Reconciliation**: Daily matching antara bank statement dan system records
- **Unified Dashboard**: Single view untuk semua payment channels

### Advanced Security
- **Fraud Detection**: AI-powered fraud detection untuk suspicious transactions
- **Role-based Approval**: Only wakil_direktorat dan super_admin dapat approve payments
- **Audit Trail**: Complete logging untuk semua payment activities
- **Secure File Storage**: Encrypted storage untuk payment proofs

### Real-time Synchronization
- **Status Broadcasting**: Real-time updates across all connected systems
- **Database Triggers**: Automatic status synchronization
- **Webhook Handling**: Reliable Midtrans webhook processing
- **Mobile Push**: Instant notifications untuk payment status changes

### Comprehensive Analytics
- **Revenue Forecasting**: ML-powered revenue predictions
- **Payment Pattern Analysis**: Identify trends dan anomalies
- **Performance Metrics**: Detailed KPIs untuk payment processing
- **Reconciliation Reports**: Automated daily reconciliation reports

## Business Rules

### Payment Processing Rules
1. **Payment Timeout**: Invoices expire after 24 hours
2. **Minimum Amount**: Minimum payment Rp 100.000
3. **Maximum Amount**: Single payment limit Rp 50.000.000
4. **Currency**: All transactions in Indonesian Rupiah (IDR)

### Approval Authority Rules
1. **Admin Review**: Can review dan add notes only
2. **Wakil Direktorat**: Full approval authority untuk manual payments
3. **Auto-approval**: Midtrans payments auto-approved if successful
4. **Escalation**: Payments >Rp 10M require super_admin approval

### Refund Policy Rules
1. **Cancellation Window**: 80% refund if cancelled 24h before check-in
2. **Service Issues**: 100% refund untuk system errors
3. **Processing Time**: Refunds processed within 3-5 business days
4. **Refund Method**: Same method as original payment

### Security & Compliance Rules
1. **PCI Compliance**: All card data handled by Midtrans
2. **Data Encryption**: Payment proofs encrypted at rest
3. **Access Logging**: All payment access logged dengan IP tracking
4. **Retention Policy**: Payment records retained for 7 years
