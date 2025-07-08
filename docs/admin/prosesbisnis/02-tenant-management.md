# Proses Manajemen Penyewa (Tenant)

## 1. Proses Pendaftaran Penyewa Baru

```mermaid
flowchart TD
    A[Calon Penyewa Access Portal] --> B[Pilih Tipe Penyewa]
    B --> C{Tipe Penyewa}
    
    C -->|Mahasiswa| D[Form Registrasi Mahasiswa]
    C -->|Non-Mahasiswa| E[Form Registrasi Non-Mahasiswa]
    
    D --> F[Input Data: NIM, Universitas, Fakultas]
    E --> G[Input Data: Pekerjaan, Instansi]
    
    F --> H[Input Data Personal: Nama, Email, Gender, Alamat]
    G --> H
    
    H --> I[Input Lokasi Asal]
    I --> J[Calculate Distance to Rusunawa]
    J --> K[Submit Registrasi]
    K --> L{Validasi Data}
    
    L -->|Invalid| M[Show Validation Errors]
    M --> H
    
    L -->|Valid| N[Create Tenant Record]
    N --> O[Send Email Verification]
    O --> P[Penyewa Verify Email]
    P --> Q[Account Activated]
    Q --> R[Redirect to Document Upload]
    
    style A fill:#e1f5fe
    style Q fill:#c8e6c9
    style M fill:#ffcdd2
```

## 2. Proses Admin Review Pendaftar Baru

```mermaid
sequenceDiagram
    participant T as Tenant
    participant SYS as System
    participant A as Admin
    participant WD as Wakil Direktorat
    participant DB as Database
    participant EMAIL as Email Service
    
    T->>SYS: Complete Registration
    SYS->>DB: Store Tenant Data
    SYS->>EMAIL: Send Verification Email
    T->>SYS: Verify Email
    SYS->>DB: Mark Email as Verified
    SYS->>A: Notify New Registration
    A->>SYS: Review Tenant Profile
    A->>SYS: Check Completeness
    SYS->>A: Show Tenant Details & Documents
    A->>WD: Forward for Approval (if complete)
    WD->>SYS: Review & Approve/Reject
    SYS->>DB: Update Tenant Status
    SYS->>EMAIL: Send Status Notification
    EMAIL->>T: Account Approved/Rejected
```

## 3. Proses Verifikasi Dokumen Penyewa

```mermaid
flowchart TD
    A[Penyewa Upload Documents] --> B[System Validate File]
    B --> C{File Valid?}
    
    C -->|No| D[Show Upload Error]
    D --> A
    
    C -->|Yes| E[Store Document]
    E --> F[Notify Admin]
    F --> G[Admin Review Queue]
    
    G --> H[Admin Open Document]
    H --> I[Check Document Quality]
    I --> J{Document Quality}
    
    J -->|Poor Quality| K[Request Re-upload]
    J -->|Good Quality| L[Verify Document Content]
    
    L --> M{Content Valid?}
    M -->|Invalid| N[Reject with Notes]
    M -->|Valid| O[Forward to Wakil Direktorat]
    
    O --> P[Wakil Direktorat Review]
    P --> Q{Final Decision}
    
    Q -->|Approve| R[Mark Document Approved]
    Q -->|Reject| S[Mark Document Rejected]
    
    K --> T[Send Re-upload Request]
    N --> U[Send Rejection Notification]
    R --> V[Send Approval Notification]
    S --> W[Send Final Rejection]
    
    T --> A
    U --> X[Penyewa Can Re-upload]
    V --> Y[Document Verification Complete]
    W --> Z[Registration Rejected]
    
    style Y fill:#c8e6c9
    style Z fill:#ffcdd2
    style D fill:#ffcdd2
```

## 4. Waiting List Management

```mermaid
flowchart TD
    A[All Rooms Full] --> B[Penyewa Request Waiting List]
    B --> C[Check Eligibility]
    C --> D{Eligible for Waiting List?}
    
    D -->|No| E[Show Eligibility Requirements]
    D -->|Yes| F[Add to Waiting List]
    
    F --> G[Calculate Priority Score]
    G --> H[Distance from Rusunawa]
    H --> I[Registration Date]
    I --> J[Tenant Type Priority]
    J --> K[Sort Waiting List]
    
    K --> L[Room Becomes Available]
    L --> M[Get Next Priority Tenant]
    M --> N[Send Room Offer Notification]
    N --> O{Tenant Response}
    
    O -->|Accept within 24h| P[Reserve Room]
    O -->|Decline/No Response| Q[Offer to Next Tenant]
    
    P --> R[Remove from Waiting List]
    P --> S[Proceed to Booking]
    
    Q --> M
    
    style P fill:#c8e6c9
    style E fill:#ffcdd2
```

## 5. Proses Admin Monitoring Tenant Status

```mermaid
stateDiagram-v2
    [*] --> Registered: Email Registration
    
    Registered --> EmailVerified: Verify Email
    EmailVerified --> DocumentsPending: Upload Documents
    
    DocumentsPending --> DocumentsUnderReview: Admin Review Starts
    DocumentsUnderReview --> DocumentsApproved: Wakil Direktorat Approves
    DocumentsUnderReview --> DocumentsRejected: Admin/WD Rejects
    DocumentsUnderReview --> DocumentsReuploadRequired: Request Re-upload
    
    DocumentsRejected --> [*]: Registration Failed
    DocumentsReuploadRequired --> DocumentsPending: Re-upload Documents
    
    DocumentsApproved --> Approved: Full Approval
    Approved --> WaitingList: No Available Rooms
    Approved --> Booking: Room Available
    
    WaitingList --> RoomOffered: Room Becomes Available
    RoomOffered --> Booking: Accepts Room Offer
    RoomOffered --> WaitingList: Declines/No Response
    
    Booking --> ActiveTenant: Booking Confirmed
    ActiveTenant --> [*]: Checkout/End Contract
```

## 6. Dashboard Analytics untuk Tenant Management

```mermaid
graph TB
    A[Tenant Management Dashboard] --> B[Registration Statistics]
    A --> C[Document Status Overview]
    A --> D[Waiting List Analytics]
    A --> E[Tenant Demographics]
    
    B --> B1[Daily Registrations]
    B --> B2[Monthly Trends]
    B --> B3[Approval Rates]
    
    C --> C1[Pending Reviews: 15]
    C --> C2[Approved Today: 8]
    C --> C3[Rejection Rate: 5%]
    
    D --> D1[Current Waiting List: 23]
    D --> D2[Average Wait Time: 14 days]
    D --> D3[Priority Distribution]
    
    E --> E1[Mahasiswa vs Non-Mahasiswa]
    E --> E2[Gender Distribution]
    E --> E3[Distance from Campus]
    
    style B1 fill:#e3f2fd
    style C1 fill:#fff3e0
    style D1 fill:#fce4ec
    style E1 fill:#f3e5f5
```

## 7. Batch Operations untuk Tenant Management

```mermaid
flowchart TD
    A[Admin Select Multiple Tenants] --> B{Batch Operation Type}
    
    B -->|Approve Documents| C[Batch Document Approval]
    B -->|Send Notifications| D[Batch Email Sending]
    B -->|Update Status| E[Batch Status Update]
    B -->|Export Data| F[Batch Data Export]
    
    C --> G[Validate Admin Permissions]
    G --> H{Has Approval Authority?}
    H -->|No| I[Show Permission Error]
    H -->|Yes| J[Process Each Tenant]
    
    J --> K[Create Approval Records]
    K --> L[Update Tenant Status]
    L --> M[Send Approval Notifications]
    M --> N[Log Batch Operation]
    
    D --> O[Validate Email Templates]
    O --> P[Queue Email Jobs]
    P --> Q[Send Notifications]
    Q --> R[Track Delivery Status]
    
    E --> S[Validate Status Transitions]
    S --> T[Update Database Records]
    T --> U[Create Audit Trail]
    
    F --> V[Generate Export Query]
    V --> W[Format Data (CSV/Excel)]
    W --> X[Download File]
    
    style I fill:#ffcdd2
    style N fill:#c8e6c9
    style R fill:#c8e6c9
    style U fill:#c8e6c9
    style X fill:#c8e6c9
```

## Database Schema untuk Tenant Management

```mermaid
erDiagram
    TENANTS {
        tenant_id SERIAL PK
        user_id INTEGER FK
        tenant_type tenant_type "mahasiswa, non_mahasiswa"
        nim TEXT "for mahasiswa only"
        universitas TEXT "for mahasiswa only"
        fakultas TEXT "for mahasiswa only"
        pekerjaan TEXT "for non_mahasiswa only"
        instansi TEXT "for non_mahasiswa only"
        nama_lengkap TEXT
        email TEXT UNIQUE
        no_telepon TEXT
        gender gender_type "L, P"
        tempat_lahir TEXT
        tanggal_lahir DATE
        alamat_asal TEXT
        koordinat_asal POINT
        distance_km DECIMAL
        is_email_verified BOOLEAN
        status TEXT "pending, approved, rejected"
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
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
        uploaded_at TIMESTAMPTZ
        reviewed_at TIMESTAMPTZ
        reviewed_by INTEGER FK
        review_notes TEXT
        rejection_reason TEXT
    }
    
    WAITING_LIST {
        waiting_id SERIAL PK
        tenant_id INTEGER FK
        priority_score DECIMAL
        requested_at TIMESTAMPTZ
        position INTEGER
        is_active BOOLEAN
        offered_room_id INTEGER "when room offered"
        offer_expires_at TIMESTAMPTZ
        offer_response TEXT "accepted, declined, expired"
        response_at TIMESTAMPTZ
    }
    
    TENANT_EMAIL_VERIFICATIONS {
        id SERIAL PK
        tenant_id INTEGER FK
        token TEXT UNIQUE
        expires_at TIMESTAMPTZ
        is_verified BOOLEAN
        verified_at TIMESTAMPTZ
        created_at TIMESTAMPTZ
    }
    
    TENANTS ||--o{ TENANT_DOCUMENTS : has
    TENANTS ||--o{ WAITING_LIST : can_be_in
    TENANTS ||--o{ TENANT_EMAIL_VERIFICATIONS : has
```

## Key Features

### Automated Processes
- **Email Verification**: Automatic verification link generation
- **Distance Calculation**: Real-time distance calculation dari alamat asal
- **Priority Scoring**: Automatic waiting list priority calculation
- **Status Synchronization**: Real-time status updates across system

### Admin Tools
- **Bulk Operations**: Mass approval/rejection untuk documents
- **Advanced Filtering**: Filter by status, type, registration date
- **Export Capabilities**: CSV/Excel export untuk reporting
- **Audit Trail**: Complete history tracking untuk all tenant actions

### Communication
- **Email Notifications**: Automated notifications untuk status changes
- **Internal Messaging**: Admin notes dan communication threads
- **Mobile Notifications**: Push notifications untuk important updates
- **SMS Integration**: Critical notifications via SMS

## Business Rules

### Eligibility Requirements
1. **Age Requirement**: Minimum 17 tahun
2. **Document Completeness**: KTP dan Surat Perjanjian mandatory
3. **Email Verification**: Must verify email before document upload
4. **Geographic Restriction**: Distance maximum 50km for waiting list priority

### Approval Workflow
1. **Admin Review**: Initial document quality check
2. **Wakil Direktorat Approval**: Final approval authority
3. **Auto-rejection**: After 3 failed document uploads
4. **Time Limits**: 7 days untuk admin review, 3 days untuk WD approval
