# Proses Manajemen Dokumen (Document Management)

## 1. Proses Upload & Review Dokumen

```mermaid
flowchart TD
    A[Penyewa Upload Documents] --> B[Validate File Format]
    B --> C{File Valid?}
    
    C -->|Invalid Format| D[Show Format Error]
    C -->|File Too Large| E[Show Size Error]
    C -->|Valid| F[Store Document]
    
    D --> G[Supported: PDF, JPG, PNG]
    E --> H[Max Size: 5MB per file]
    G --> A
    H --> A
    
    F --> I[Generate Thumbnail]
    I --> J[Extract Metadata]
    J --> K[Save to Database]
    K --> L[Notify Admin Team]
    
    L --> M[Admin Review Queue]
    M --> N[Admin Opens Document]
    N --> O[Check Document Quality]
    O --> P{Quality Assessment}
    
    P -->|Poor Quality| Q[Request Re-upload]
    P -->|Good Quality| R[Verify Document Content]
    
    Q --> S[Send Re-upload Notice]
    S --> T[Penyewa Receives Notification]
    T --> A
    
    R --> U[Check Document Completeness]
    U --> V{Content Valid?}
    
    V -->|Incomplete| W[Request Missing Info]
    V -->|Invalid Data| X[Request Correction]
    V -->|Valid| Y[Forward to Wakil Direktorat]
    
    W --> S
    X --> S
    
    Y --> Z[Wakil Direktorat Review]
    Z --> AA{Final Decision}
    
    AA -->|Approve| BB[Document Approved]
    AA -->|Reject| CC[Document Rejected]
    
    BB --> DD[Update Status: Approved]
    BB --> EE[Send Approval Notification]
    BB --> FF[Update Tenant Status]
    
    CC --> GG[Update Status: Rejected]
    CC --> HH[Send Rejection Notice]
    CC --> II[Allow Re-upload]
    
    style BB fill:#c8e6c9
    style CC fill:#ffcdd2
    style D fill:#ffcdd2
    style E fill:#ffcdd2
```

## 2. Batch Document Approval Process

```mermaid
sequenceDiagram
    participant WD as Wakil Direktorat
    participant SYS as System
    participant DB as Database
    participant QUEUE as Background Queue
    participant EMAIL as Email Service
    participant TENANT as Tenants
    
    WD->>SYS: Access Batch Approval
    SYS->>DB: Get Pending Documents
    DB->>SYS: Return Document List
    SYS->>WD: Display Pending Documents
    
    WD->>SYS: Select Documents for Batch Approval
    WD->>SYS: Add Approval Notes
    WD->>SYS: Confirm Batch Approval
    
    SYS->>DB: Validate User Permissions
    DB->>SYS: Permission Confirmed
    
    SYS->>QUEUE: Queue Batch Approval Job
    QUEUE->>DB: Process Each Document
    
    loop For Each Document
        QUEUE->>DB: Update Document Status
        QUEUE->>DB: Create Approval Record
        QUEUE->>DB: Update Tenant Status
        QUEUE->>EMAIL: Queue Approval Email
    end
    
    EMAIL->>TENANT: Send Approval Notifications
    QUEUE->>SYS: Report Completion
    SYS->>WD: Show Batch Results
```

## 3. Document Status Tracking

```mermaid
stateDiagram-v2
    [*] --> Uploaded: Document Uploaded
    
    Uploaded --> UnderReview: Admin Starts Review
    Uploaded --> AutoRejected: Invalid Format/Size
    
    UnderReview --> QualityCheck: Admin Reviews Quality
    QualityCheck --> ContentReview: Quality Approved
    QualityCheck --> ReuploadRequired: Quality Issues
    
    ContentReview --> PendingApproval: Content Valid
    ContentReview --> ReuploadRequired: Content Issues
    
    ReuploadRequired --> Uploaded: Re-upload Complete
    ReuploadRequired --> Expired: No Re-upload (7 days)
    
    PendingApproval --> Approved: Wakil Direktorat Approves
    PendingApproval --> Rejected: Wakil Direktorat Rejects
    
    Approved --> [*]: Process Complete
    Rejected --> ReuploadAllowed: Allow Re-upload
    Rejected --> [*]: Final Rejection
    AutoRejected --> [*]: Technical Rejection
    Expired --> [*]: Timeout
    
    ReuploadAllowed --> Uploaded: New Upload
    
    state UnderReview {
        [*] --> AdminAssigned
        AdminAssigned --> InProgress: Review Started
        InProgress --> QualityChecked: Initial Check Complete
    }
    
    state PendingApproval {
        [*] --> WaitingWD
        WaitingWD --> WDReviewing: WD Starts Review
        WDReviewing --> Decision: Review Complete
    }
```

## 4. Document Image Optimization

```mermaid
flowchart TD
    A[Document Uploaded] --> B[Validate File Type]
    B --> C{File Type}
    
    C -->|PDF| D[Extract Pages as Images]
    C -->|Image| E[Process Image Directly]
    
    D --> F[Convert to High-Quality Images]
    E --> F
    
    F --> G[Generate Multiple Sizes]
    G --> H[Original Size: Full Quality]
    G --> I[Preview Size: 1024px width]
    G --> J[Thumbnail: 256px width]
    
    H --> K[Store Original]
    I --> L[Store Preview]
    J --> M[Store Thumbnail]
    
    K --> N[Optimize for Storage]
    L --> O[Optimize for Web Viewing]
    M --> P[Optimize for List Display]
    
    N --> Q[Use WebP Format]
    O --> Q
    P --> Q
    
    Q --> R[Update Database Metadata]
    R --> S[Generate Access URLs]
    S --> T[Document Ready for Review]
    
    style T fill:#c8e6c9
```

## 5. RBAC untuk Document Management

```mermaid
flowchart TD
    A[Document Action Request] --> B[Authenticate User]
    B --> C[Extract JWT Token]
    C --> D[Decode User Role & Permissions]
    D --> E{Check User Role}
    
    E -->|admin| F[Document Management Access]
    E -->|wakil_direktorat| G[Full Approval Authority]
    E -->|super_admin| H[Complete System Access]
    E -->|penyewa| I[Own Documents Only]
    
    F --> J[Can View All Documents]
    F --> K[Can Add Review Notes]
    F --> L[Cannot Approve/Reject]
    F --> M[Can Request Re-upload]
    
    G --> N[Can Approve Documents]
    G --> O[Can Reject Documents]
    G --> P[Can Batch Approve]
    G --> Q[Can View Approval Analytics]
    
    H --> R[Override Any Decision]
    H --> S[System Configuration]
    H --> T[Bulk Operations]
    H --> U[Advanced Analytics]
    
    I --> V[Upload Own Documents]
    I --> W[View Own Status]
    I --> X[Re-upload if Rejected]
    I --> Y[No Access to Others]
    
    style G fill:#4caf50
    style H fill:#ff9800
    style F fill:#2196f3
    style I fill:#9c27b0
```

## 6. Document Verification Workflow

```mermaid
flowchart TD
    A[Document Submitted] --> B[Auto-validation Checks]
    B --> C[OCR Text Extraction]
    C --> D[Data Point Extraction]
    D --> E[Cross-reference Validation]
    
    E --> F{Auto-validation Result}
    
    F -->|Pass| G[Fast-track Review]
    F -->|Partial Pass| H[Standard Review]
    F -->|Fail| I[Flag for Manual Review]
    
    G --> J[Admin Quick Check]
    J --> K[Send to Wakil Direktorat]
    
    H --> L[Detailed Admin Review]
    L --> M{Admin Assessment}
    M -->|Approve| K
    M -->|Reject| N[Request Re-upload]
    
    I --> O[Manual Investigation]
    O --> P[Fraud Detection Check]
    P --> Q{Fraud Assessment}
    Q -->|Clean| L
    Q -->|Suspicious| R[Security Review]
    
    K --> S[Wakil Direktorat Decision]
    S --> T{Final Decision}
    T -->|Approve| U[Document Approved]
    T -->|Reject| V[Document Rejected]
    
    R --> W[Security Team Review]
    W --> X{Security Decision}
    X -->|Approve| L
    X -->|Block| Y[Account Suspended]
    
    style U fill:#c8e6c9
    style V fill:#ffcdd2
    style Y fill:#f44336
```

## 7. Document Analytics Dashboard

```mermaid
graph TB
    A[Document Management Dashboard] --> B[Processing Statistics]
    A --> C[Quality Metrics]
    A --> D[Approval Analytics]
    A --> E[Performance Indicators]
    
    B --> B1[Documents Uploaded Today: 45]
    B --> B2[Pending Review: 23]
    B --> B3[Approved Today: 31]
    B --> B4[Average Processing Time: 4.2 hours]
    
    C --> C1[Re-upload Rate: 12%]
    C --> C2[Quality Score: 8.7/10]
    C --> C3[Auto-validation Success: 78%]
    C --> C4[Common Issues: Blur, Incomplete]
    
    D --> D1[Approval Rate: 89%]
    D --> D2[Rejection Reasons Analysis]
    D --> D3[Approver Performance]
    D --> D4[Batch Approval Usage: 65%]
    
    E --> E1[SLA Compliance: 94%]
    E --> E2[Tenant Satisfaction: 4.3/5]
    E --> E3[System Uptime: 99.8%]
    E --> E4[Storage Usage: 2.3TB]
    
    style B1 fill:#e8f5e8
    style C1 fill:#fff3e0
    style D1 fill:#e3f2fd
    style E1 fill:#fce4ec
```

## 8. Document Lifecycle Management

```mermaid
flowchart TD
    A[Document Uploaded] --> B[Active Review Period]
    B --> C{Review Outcome}
    
    C -->|Approved| D[Archive as Approved]
    C -->|Rejected| E[Archive as Rejected]
    C -->|Expired| F[Archive as Expired]
    
    D --> G[Approved Documents Storage]
    E --> H[Rejected Documents Storage]
    F --> I[Expired Documents Storage]
    
    G --> J[Keep for 7 Years]
    H --> K[Keep for 2 Years]
    I --> L[Keep for 1 Year]
    
    J --> M{Retention Expired?}
    K --> N{Retention Expired?}
    L --> O{Retention Expired?}
    
    M -->|Yes| P[Move to Cold Storage]
    M -->|No| Q[Continue Active Storage]
    
    N -->|Yes| R[Secure Delete]
    N -->|No| S[Continue Storage]
    
    O -->|Yes| R
    O -->|No| T[Continue Storage]
    
    P --> U[Compressed Archive]
    U --> V[Final Deletion After 10 Years]
    
    style D fill:#c8e6c9
    style E fill:#ffcdd2
    style F fill:#ffc107
    style R fill:#f44336
```

## 9. Document Security & Compliance

```mermaid
flowchart TD
    A[Document Upload] --> B[Security Scan]
    B --> C[Virus/Malware Check]
    C --> D[Content Security Scan]
    D --> E[Privacy Data Detection]
    E --> F{Security Assessment}
    
    F -->|Safe| G[Proceed to Processing]
    F -->|Suspicious| H[Quarantine Document]
    F -->|Malicious| I[Block & Alert Security]
    
    G --> J[Encrypt at Rest]
    J --> K[Apply Access Controls]
    K --> L[Log Access Attempts]
    L --> M[Monitor Usage Patterns]
    
    H --> N[Security Team Review]
    N --> O{Manual Assessment}
    O -->|Safe| P[Release from Quarantine]
    O -->|Unsafe| Q[Permanent Block]
    
    I --> R[Generate Security Alert]
    R --> S[Block User Account]
    S --> T[Report to Authorities]
    
    P --> G
    
    M --> U[Compliance Reporting]
    U --> V[GDPR/Privacy Compliance]
    V --> W[Data Retention Policy]
    W --> X[Audit Trail Maintenance]
    
    style G fill:#c8e6c9
    style H fill:#ff9800
    style I fill:#f44336
    style Q fill:#f44336
```

## Database Schema untuk Document Management

```mermaid
erDiagram
    DOCUMENT_TYPES {
        doc_type_id SERIAL PK
        name TEXT UNIQUE "ktp, surat_perjanjian"
        description TEXT
        required_for_approval BOOLEAN
        max_file_size INTEGER
        allowed_formats TEXT[]
        validation_rules JSONB
    }
    
    TENANT_DOCUMENTS {
        doc_id SERIAL PK
        tenant_id INTEGER FK
        doc_type_id INTEGER FK
        file_name TEXT
        file_path TEXT
        file_size INTEGER
        mime_type TEXT
        status document_status "pending, approved, rejected"
        upload_attempt INTEGER
        uploaded_at TIMESTAMPTZ
        reviewed_at TIMESTAMPTZ
        reviewed_by INTEGER FK
        approved_by INTEGER FK
        approved_at TIMESTAMPTZ
        review_notes TEXT
        rejection_reason TEXT
        quality_score DECIMAL
        auto_validation_result JSONB
        thumbnail_path TEXT
        preview_path TEXT
    }
    
    DOCUMENT_REVIEWS {
        review_id SERIAL PK
        doc_id INTEGER FK
        reviewer_id INTEGER FK
        review_type TEXT "quality_check, content_review, final_approval"
        status TEXT "passed, failed, needs_attention"
        review_notes TEXT
        quality_metrics JSONB
        review_duration_minutes INTEGER
        reviewed_at TIMESTAMPTZ
    }
    
    DOCUMENT_APPROVALS {
        approval_id SERIAL PK
        doc_id INTEGER FK
        approver_id INTEGER FK
        approval_type TEXT "individual, batch"
        batch_id TEXT "for batch approvals"
        status TEXT "approved, rejected"
        approval_notes TEXT
        approved_at TIMESTAMPTZ
        ip_address INET
        user_agent TEXT
    }
    
    DOCUMENT_AUDIT_LOG {
        audit_id SERIAL PK
        doc_id INTEGER FK
        action_type TEXT "upload, review, approve, reject, delete"
        performed_by INTEGER FK
        old_status TEXT
        new_status TEXT
        change_reason TEXT
        additional_data JSONB
        ip_address INET
        user_agent TEXT
        created_at TIMESTAMPTZ
    }
    
    DOCUMENT_BATCH_OPERATIONS {
        batch_id TEXT PK
        operation_type TEXT "batch_approve, batch_reject"
        performed_by INTEGER FK
        total_documents INTEGER
        successful_operations INTEGER
        failed_operations INTEGER
        operation_notes TEXT
        started_at TIMESTAMPTZ
        completed_at TIMESTAMPTZ
        status TEXT "in_progress, completed, failed"
    }
    
    TENANT_DOCUMENTS ||--o{ DOCUMENT_REVIEWS : has
    TENANT_DOCUMENTS ||--o{ DOCUMENT_APPROVALS : has
    TENANT_DOCUMENTS ||--o{ DOCUMENT_AUDIT_LOG : tracks
    DOCUMENT_TYPES ||--o{ TENANT_DOCUMENTS : categorizes
```

## Key Features

### Intelligent Processing
- **OCR Integration**: Automatic text extraction dari dokumen
- **Auto-validation**: Smart validation rules untuk common document types
- **Quality Assessment**: Automated image quality scoring
- **Fraud Detection**: AI-powered fraud detection untuk suspicious documents

### Streamlined Approval
- **Batch Operations**: Mass approval capabilities untuk authorized users
- **Fast-track Review**: High-quality documents get expedited processing
- **Smart Routing**: Documents routed based on complexity dan risk level
- **Mobile Approval**: Mobile-friendly approval interface

### Advanced Security
- **Encryption at Rest**: All documents encrypted in storage
- **Access Logging**: Complete audit trail untuk document access
- **Virus Scanning**: Real-time malware detection
- **Privacy Protection**: Automatic PII detection dan masking

### Rich Analytics
- **Processing Metrics**: Detailed KPIs untuk document processing
- **Quality Trends**: Document quality improvement tracking
- **Approver Performance**: Individual approver performance metrics
- **Predictive Analytics**: Machine learning untuk processing time prediction

## Business Rules

### Document Requirements
1. **Mandatory Documents**: KTP dan Surat Perjanjian required untuk semua tenants
2. **File Format**: PDF, JPG, PNG only
3. **File Size**: Maximum 5MB per document
4. **Quality Standards**: Minimum 300 DPI untuk image documents

### Approval Authority
1. **Admin Review**: Initial quality dan content review
2. **Wakil Direktorat**: Final approval authority
3. **Batch Limits**: Maximum 50 documents per batch operation
4. **Time Limits**: 48 hours SLA untuk document processing

### Re-upload Policy
1. **Maximum Attempts**: 3 re-upload attempts per document type
2. **Quality Issues**: Unlimited re-uploads untuk quality problems
3. **Content Issues**: Limited re-uploads untuk content problems
4. **Final Rejection**: After 3 failed attempts, manual review required

### Data Retention
1. **Approved Documents**: Retained for 7 years
2. **Rejected Documents**: Retained for 2 years
3. **Expired Documents**: Retained for 1 year
4. **Cold Storage**: Archived after retention period expires
