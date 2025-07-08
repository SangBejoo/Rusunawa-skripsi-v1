# Proses Manajemen Kamar (Room Management)

## 1. Proses Pembuatan Kamar Baru

```mermaid
flowchart TD
    A[Admin Access Room Management] --> B[Click Create New Room]
    B --> C[Fill Room Basic Info]
    C --> D[Input Room Details]
    
    D --> E[Room Number]
    E --> F[Select Gender Classification]
    F --> G{Gender Type}
    
    G -->|Laki-laki| H[Set Male Room Configuration]
    G -->|Perempuan| I[Set Female Room Configuration]
    G -->|VIP| J[Set VIP Room Configuration]
    G -->|Ruang Rapat| K[Set Meeting Room Configuration]
    
    H --> L[Set Capacity: 1-4 people]
    I --> L
    J --> L
    K --> L
    
    L --> M[Upload Room Images]
    M --> N[Add Room Amenities]
    N --> O[Set Room Status: Available]
    O --> P[Validate All Fields]
    P --> Q{Validation OK?}
    
    Q -->|No| R[Show Validation Errors]
    R --> D
    
    Q -->|Yes| S[Save Room to Database]
    S --> T[Generate Dynamic Pricing]
    T --> U[Create Availability Calendar]
    U --> V[Send Notification to Team]
    V --> W[Room Created Successfully]
    
    style W fill:#c8e6c9
    style R fill:#ffcdd2
```

## 2. Sistem Dynamic Pricing

```mermaid
flowchart TD
    A[Booking Request Received] --> B[Get Room Classification]
    B --> C[Get Tenant Type]
    C --> D[Get Rental Type]
    D --> E{Calculate Dynamic Rate}
    
    E --> F{Room Classification}
    
    F -->|Laki-laki + Mahasiswa| G[Rate: Rp 300.000/bulan, Rp 100.000/hari]
    F -->|Perempuan + Mahasiswa| H[Rate: Rp 350.000/bulan, Rp 100.000/hari]
    F -->|Laki-laki + Non-Mahasiswa| I[Rate: Rp 500.000/bulan, Rp 150.000/hari]
    F -->|Perempuan + Non-Mahasiswa| J[Rate: Rp 500.000/bulan, Rp 150.000/hari]
    F -->|VIP + Any Type| K[Rate: Rp 500.000/bulan, Rp 150.000/hari]
    F -->|Ruang Rapat + Any Type| L[Rate: Rp 500.000/hari only]
    
    G --> M[Apply Rental Duration]
    H --> M
    I --> M
    J --> M
    K --> M
    L --> N[Meeting Room: Daily Rate Only]
    
    M --> O{Rental Type}
    O -->|Bulanan| P[Multiply by Number of Months]
    O -->|Harian| Q[Multiply by Number of Days]
    
    N --> Q
    
    P --> R[Calculate Total Cost]
    Q --> R
    R --> S[Add Administrative Fees]
    S --> T[Generate Invoice]
    T --> U[Return Pricing to User]
    
    style G fill:#e8f5e8
    style H fill:#e8f5e8
    style I fill:#fff3e0
    style J fill:#fff3e0
    style K fill:#f3e5f5
    style L fill:#e3f2fd
```

## 3. Proses Manajemen Fasilitas Kamar (Amenities)

```mermaid
sequenceDiagram
    participant A as Admin
    participant SYS as System
    participant DB as Database
    participant IMG as Image Storage
    participant NOTIFY as Notification Service
    
    A->>SYS: Access Room Amenities
    SYS->>DB: Get Current Amenities List
    DB->>SYS: Return Amenities Data
    SYS->>A: Display Amenities Management
    
    A->>SYS: Add New Amenity
    SYS->>A: Show Amenity Form
    A->>SYS: Fill Amenity Details (Name, Description, Icon)
    SYS->>IMG: Upload Amenity Icon
    IMG->>SYS: Return Image URL
    SYS->>DB: Save Amenity Record
    DB->>SYS: Amenity Created
    
    A->>SYS: Assign Amenity to Room
    SYS->>DB: Create Room-Amenity Relationship
    DB->>SYS: Relationship Created
    SYS->>NOTIFY: Notify Room Update
    NOTIFY->>SYS: Notification Sent
    SYS->>A: Amenity Assignment Successful
```

## 4. Proses Update Room Availability

```mermaid
stateDiagram-v2
    [*] --> Available: Room Created
    
    Available --> Maintenance: Admin Sets Maintenance
    Available --> Occupied: Booking Confirmed
    Available --> Reserved: Booking Pending
    
    Maintenance --> Available: Maintenance Complete
    
    Reserved --> Available: Booking Cancelled
    Reserved --> Occupied: Booking Confirmed
    Reserved --> [*]: Booking Expired
    
    Occupied --> Available: Checkout Complete
    Occupied --> Maintenance: Issue Reported
    
    state Available {
        [*] --> Ready
        Ready --> Cleaning: Daily Cleaning
        Cleaning --> Ready: Cleaning Complete
    }
    
    state Maintenance {
        [*] --> Scheduled
        Scheduled --> InProgress: Technician Assigned
        InProgress --> QualityCheck: Work Complete
        QualityCheck --> Complete: Approved
        QualityCheck --> InProgress: Rework Required
    }
```

## 5. Room Image Management

```mermaid
flowchart TD
    A[Admin Upload Room Images] --> B[Validate Image Files]
    B --> C{File Validation}
    
    C -->|Invalid Format| D[Show Format Error]
    C -->|Too Large| E[Show Size Error]
    C -->|Valid| F[Process Image]
    
    F --> G[Generate Thumbnails]
    G --> H[Optimize for Web]
    H --> I[Store in File System]
    I --> J[Save Image Metadata]
    J --> K[Link to Room Record]
    K --> L[Update Room Gallery]
    L --> M[Notify Success]
    
    D --> N[Support: JPG, PNG, WEBP]
    E --> O[Max Size: 5MB per image]
    
    N --> A
    O --> A
    
    M --> P{Additional Actions}
    P -->|Set as Primary| Q[Update Primary Image]
    P -->|Delete Image| R[Remove from Storage]
    P -->|Reorder Images| S[Update Display Order]
    
    style M fill:#c8e6c9
    style D fill:#ffcdd2
    style E fill:#ffcdd2
```

## 6. Room Occupancy Analytics

```mermaid
graph TB
    A[Room Management Analytics] --> B[Occupancy Statistics]
    A --> C[Revenue Analytics]
    A --> D[Maintenance Tracking]
    A --> E[Availability Forecast]
    
    B --> B1[Current Occupancy: 85%]
    B --> B2[Average Stay Duration: 6 months]
    B --> B3[Turnover Rate: 15%]
    B --> B4[Most Popular Room Types]
    
    C --> C1[Monthly Revenue by Room]
    C --> C2[Dynamic Pricing Performance]
    C --> C3[Revenue per Room Type]
    C --> C4[Seasonal Revenue Trends]
    
    D --> D1[Maintenance Costs per Room]
    D --> D2[Average Downtime]
    D --> D3[Issue Frequency]
    D --> D4[Maintenance Schedule]
    
    E --> E1[Predicted Availability]
    E --> E2[Demand Forecasting]
    E --> E3[Optimal Pricing Windows]
    E --> E4[Maintenance Planning]
    
    style B1 fill:#e8f5e8
    style C1 fill:#fff3e0
    style D1 fill:#fce4ec
    style E1 fill:#e3f2fd
```

## 7. Room Assignment Algorithm

```mermaid
flowchart TD
    A[Booking Request Received] --> B[Get Tenant Profile]
    B --> C[Extract Tenant Requirements]
    C --> D[Gender, Type, Duration, Budget]
    
    D --> E[Filter Available Rooms]
    E --> F{Apply Gender Rules}
    
    F -->|Male Tenant| G[Filter: Laki-laki, VIP, Ruang Rapat]
    F -->|Female Tenant| H[Filter: Perempuan, VIP, Ruang Rapat]
    
    G --> I[Apply Tenant Type Rules]
    H --> I
    
    I --> J{Tenant Type}
    J -->|Mahasiswa| K[Prefer: Standard Rooms, Lower Rates]
    J -->|Non-Mahasiswa| L[Can Access: All Room Types]
    
    K --> M[Apply Budget Filter]
    L --> M
    
    M --> N[Apply Date Availability]
    N --> O[Calculate Total Cost]
    O --> P[Sort by Preference Score]
    
    P --> Q[Preference Algorithm]
    Q --> R[Distance from Campus: 30%]
    R --> S[Room Amenities Match: 25%]
    S --> T[Price Competitiveness: 25%]
    T --> U[Room Condition Score: 20%]
    
    U --> V[Generate Room Recommendations]
    V --> W[Present Top 5 Options]
    W --> X[Tenant Selects Room]
    X --> Y[Process Booking]
    
    style Y fill:#c8e6c9
```

## 8. Maintenance Workflow

```mermaid
sequenceDiagram
    participant T as Tenant/Staff
    participant SYS as System
    participant A as Admin
    participant MAINT as Maintenance Team
    participant DB as Database
    
    T->>SYS: Report Room Issue
    SYS->>DB: Create Issue Ticket
    DB->>SYS: Issue ID Generated
    SYS->>A: Notify New Issue
    A->>SYS: Review Issue Details
    A->>SYS: Assess Priority Level
    SYS->>DB: Update Issue Priority
    A->>MAINT: Assign Maintenance Task
    MAINT->>SYS: Accept Assignment
    SYS->>DB: Update Issue Status
    MAINT->>SYS: Start Work
    SYS->>DB: Log Work Start Time
    MAINT->>SYS: Complete Work
    SYS->>A: Request Quality Check
    A->>SYS: Inspect Work Quality
    A->>SYS: Approve/Request Rework
    SYS->>DB: Update Issue Status
    SYS->>T: Notify Issue Resolution
```

## Database Schema untuk Room Management

```mermaid
erDiagram
    ROOMS {
        room_id SERIAL PK
        room_number TEXT UNIQUE
        classification_id INTEGER FK "perempuan, laki_laki, VIP, ruang_rapat"
        capacity INTEGER NOT_NULL "1-4 people"
        area_sqm DECIMAL
        floor_number INTEGER
        description TEXT
        status TEXT "available, occupied, maintenance, reserved"
        created_at TIMESTAMPTZ
        updated_at TIMESTAMPTZ
    }
    
    ROOM_CLASSIFICATIONS {
        classification_id SERIAL PK
        name TEXT UNIQUE "perempuan, laki_laki, VIP, ruang_rapat"
        description TEXT
        base_rate_monthly DECIMAL "deprecated - using dynamic rates"
        base_rate_daily DECIMAL "deprecated - using dynamic rates"
    }
    
    ROOM_AMENITIES {
        amenity_id SERIAL PK
        name TEXT UNIQUE
        description TEXT
        icon_url TEXT
        category TEXT "furniture, electronics, bathroom, kitchen"
        is_active BOOLEAN
    }
    
    ROOM_AMENITY_ASSIGNMENTS {
        assignment_id SERIAL PK
        room_id INTEGER FK
        amenity_id INTEGER FK
        quantity INTEGER
        condition_score INTEGER "1-10"
        notes TEXT
        assigned_at TIMESTAMPTZ
    }
    
    ROOM_IMAGES {
        image_id SERIAL PK
        room_id INTEGER FK
        file_name TEXT
        file_path TEXT
        file_size INTEGER
        mime_type TEXT
        is_primary BOOLEAN
        display_order INTEGER
        uploaded_at TIMESTAMPTZ
        uploaded_by INTEGER FK
    }
    
    ROOM_MAINTENANCE_LOGS {
        log_id SERIAL PK
        room_id INTEGER FK
        issue_type TEXT
        description TEXT
        priority TEXT "low, medium, high, urgent"
        status TEXT "reported, assigned, in_progress, completed, verified"
        reported_by INTEGER FK
        assigned_to INTEGER FK
        started_at TIMESTAMPTZ
        completed_at TIMESTAMPTZ
        verified_by INTEGER FK
        cost DECIMAL
        notes TEXT
    }
    
    ROOMS ||--o{ ROOM_AMENITY_ASSIGNMENTS : has
    ROOM_AMENITIES ||--o{ ROOM_AMENITY_ASSIGNMENTS : assigned_to
    ROOMS ||--o{ ROOM_IMAGES : has
    ROOMS ||--o{ ROOM_MAINTENANCE_LOGS : has
    ROOM_CLASSIFICATIONS ||--o{ ROOMS : classifies
```

## Key Features

### Dynamic Pricing System
- **No Fixed Rates**: All pricing calculated dynamically based on tenant type and room classification
- **Real-time Calculation**: Rates calculated at booking time
- **Flexible Pricing**: Easy to adjust rates through configuration
- **Transparent Pricing**: Clear breakdown shown to tenants

### Smart Room Assignment
- **Gender Compliance**: Automatic gender-based room filtering
- **Preference Matching**: Algorithm considers tenant preferences and budget
- **Availability Optimization**: Real-time availability checking
- **Cost Optimization**: Best value recommendations for tenants

### Comprehensive Maintenance
- **Proactive Monitoring**: Regular condition assessments
- **Issue Tracking**: Complete maintenance history
- **Cost Tracking**: Maintenance cost analytics
- **Quality Assurance**: Multi-level approval process

### Visual Management
- **Rich Image Gallery**: Multiple high-quality images per room
- **Virtual Tours**: 360-degree room views (future enhancement)
- **Amenity Visualization**: Clear amenity icons and descriptions
- **Real-time Status**: Live availability and condition indicators

## Business Rules

### Room Creation Rules
1. **Unique Room Numbers**: No duplicate room numbers allowed
2. **Capacity Limits**: Minimum 1, maximum 4 people per room
3. **Gender Classification**: Must be set and cannot be changed after booking exists
4. **Image Requirements**: Minimum 3 images required before room can be marked available

### Pricing Rules
1. **Mahasiswa Discount**: Mahasiswa tenants get lower rates on standard rooms
2. **VIP Premium**: VIP rooms have premium pricing regardless of tenant type
3. **Meeting Room Restrictions**: Ruang rapat only available for daily rental
4. **No Hidden Fees**: All costs calculated and displayed upfront

### Maintenance Rules
1. **24/7 Emergency**: Urgent issues must be addressed within 4 hours
2. **Preventive Schedule**: Monthly preventive maintenance for all rooms
3. **Quality Standards**: All maintenance must pass admin quality check
4. **Cost Approval**: Maintenance costs >Rp 500.000 need admin approval
