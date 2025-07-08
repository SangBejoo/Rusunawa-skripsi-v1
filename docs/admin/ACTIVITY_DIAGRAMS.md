# Activity Diagrams - Rusunawa Admin System

This document provides comprehensive activity diagrams for the Rusunawa (Rumah Susun Mahasiswa) admin management system, covering **Admin** and **Wakil Direktorat** role-based workflows across different functional sections.

## Table of Contents
1. [Admin Authentication & Dashboard](#1-admin-authentication--dashboard)
   - [1.1 User Registration (Admin Creates Users)](#11-user-registration-admin-creates-users)
   - [1.2 Admin Login Section](#12-admin-login-section)
   - [1.3 Dashboard Overview](#13-dashboard-overview)
   - [1.4 Analytics Section](#14-analytics-section)

2. [Core Management Sections](#2-core-management-sections)
   - [2.1 Tenant Management Section](#21-tenant-management-section)
   - [2.2 Room Management Section](#22-room-management-section)
   - [2.3 Booking Management Section (Role-Based)](#23-booking-management-section-role-based)
   - [2.4 Payment Management Section (Role-Based)](#24-payment-management-section-role-based)
   - [2.5 Document Management Section (Role-Based)](#25-document-management-section-role-based)
   - [2.6 Issue Management Section](#26-issue-management-section)

---

## 1. Admin Authentication & Dashboard

### 1.1 User Registration (Admin Creates Users)

```mermaid
flowchart TD
    A[Admin Access User Creation] --> B[Select User Type<br/>- Admin<br/>- Wakil Direktorat]
    B --> C[Fill User Registration Form<br/>- Full Name<br/>- Email<br/>- Password<br/>- Role Assignment<br/>- Access Permissions]
    
    C --> D[Submit User Creation]
    D --> E{Validation Check}
    E -->|Invalid Data| F[Show Error Message<br/>- Email already exists<br/>- Invalid format<br/>- Missing required fields]
    F --> G[Return to Form]
    G --> C
    
    E -->|Valid Data| H[Create User Account<br/>Status: Active<br/>Email Verified: True]
    H --> I[Assign Role Permissions<br/>Based on Selected Role]
    I --> J[Send Welcome Email<br/>With Login Credentials]
    J --> K[Show Success Message<br/>'User created successfully']
    K --> L[Redirect to User List]
    
    style A fill:#e3f2fd
    style L fill:#c8e6c9
    style F fill:#ffcdd2
```

### 1.2 Admin Login Section

```mermaid
flowchart TD
    A[Admin Access Login Page] --> B[Enter Admin Credentials<br/>- Email<br/>- Password]
    B --> C[Submit Login]
    C --> D{Credential Validation}
    
    D -->|Invalid| E[Show Error<br/>'Invalid credentials']
    E --> F[Return to Login]
    F --> B
    
    D -->|Valid| G{Check Admin Role}
    G -->|Not Admin Role| H[Show Access Denied<br/>'Insufficient permissions']
    H --> I[Redirect to User Portal]
    
    G -->|Valid Admin| J[Generate Admin JWT Token]
    J --> K[Set Admin Session]
    K --> L{Admin Role Type}
    
    L -->|admin| M[Load Admin Dashboard<br/>- View Only Access<br/>- Basic Management<br/>- No Approval Authority]
    
    L -->|wakil_direktorat| N[Load Director Dashboard<br/>- Full Management Access<br/>- Approval Authority<br/>- Advanced Analytics]
    
    style A fill:#e3f2fd
    style M fill:#c8e6c9
    style N fill:#c8e6c9
    style E fill:#ffcdd2
    style H fill:#ffcdd2
```

### 1.3 Dashboard Overview

```mermaid
flowchart TD
    A[Admin Access Dashboard] --> B[Load Role-Based Dashboard]
    B --> C{Admin Role Check}
    
    C -->|admin| D[Display Admin Dashboard<br/>- Tenant Overview Cards<br/>- Room Occupancy Stats<br/>- Recent Bookings List<br/>- Pending Issues Count]
    
    C -->|wakil_direktorat| E[Display Director Dashboard<br/>- Executive Summary Cards<br/>- Financial Overview<br/>- Approval Queue Counts<br/>- Performance Metrics]
    
    D --> G[Navigate to Sections<br/>- Tenant Management<br/>- Room Management<br/>- Issue Management]
    
    E --> H[Navigate to Sections<br/>- All Management Sections<br/>- Approval Workflows<br/>- Analytics & Reports]
    
    G --> J[Section Access Granted]
    H --> K[Full Access Granted]
    
    style A fill:#e3f2fd
    style J fill:#c8e6c9
    style K fill:#c8e6c9
```

### 1.4 Analytics Section

```mermaid
flowchart TD
    A[Admin Access Analytics] --> B{Role Permission Check}
    B -->|admin| C[Basic Analytics View<br/>- Tenant Count<br/>- Room Occupancy<br/>- Basic Charts]
    
    B -->|wakil_direktorat| D[Advanced Analytics Dashboard<br/>- Revenue Analytics<br/>- Occupancy Trends<br/>- Payment Analytics<br/>- Tenant Behavior]
    
    C --> F[View Basic Reports<br/>- Monthly Summary<br/>- Room Status<br/>- Issue Reports]
    
    D --> G[Generate Advanced Reports<br/>- Revenue Reports<br/>- Occupancy Analytics<br/>- Payment Trends<br/>- Tenant Demographics]
    
    G --> I[Export Reports<br/>- PDF Format<br/>- Excel Format<br/>- CSV Format]
    
    F --> J[View Report]
    I --> K[Download Complete]
    J --> L[Analysis Complete]
    K --> L
    
    style A fill:#e3f2fd
    style L fill:#c8e6c9
```

---

## 2. Core Management Sections

### 2.1 Tenant Management Section

```mermaid
flowchart TD
    A[Admin Access Tenant Management] --> B[Display Tenant List<br/>- Search & Filter Options<br/>- Tenant Type Filter<br/>- Status Filter<br/>- Pagination]
    
    B --> C[Select Tenant Action]
    C -->|View Tenant Details| D[Display Tenant Profile<br/>- Personal Information<br/>- Contact Details<br/>- Document Status<br/>- Account Status]
    
    D --> E[View Tenant History Tabs]
    E --> F{Select History Type}
    
    F -->|Booking History| G[Display Booking Records<br/>- Past Bookings<br/>- Current Bookings<br/>- Future Bookings<br/>- Booking Status<br/>- Room Details<br/>- Dates & Duration]
    
    F -->|Payment History| H[Display Payment Records<br/>- Payment Transactions<br/>- Payment Methods<br/>- Payment Status<br/>- Amount & Dates<br/>- Verification Status<br/>- Related Bookings]
    
    F -->|Document History| I[Display Document Records<br/>- Uploaded Documents<br/>- Document Types<br/>- Upload Dates<br/>- Approval Status<br/>- Approval History<br/>- Rejection Reasons]
    
    G --> J[Export Booking Report<br/>- PDF/Excel Format]
    H --> K[Export Payment Report<br/>- PDF/Excel Format]
    I --> L[View Document Files<br/>- Download Option]
    
    C -->|Edit Tenant| M[Modify Tenant Information<br/>- Contact Details<br/>- Emergency Contact<br/>- Address Information]
    M --> N[Save Changes]
    N --> O[Show Success<br/>'Tenant updated successfully']
    
    C -->|Suspend/Activate| P{Current Status}
    P -->|Active| Q[Suspend Account<br/>Enter Reason]
    P -->|Suspended| R[Activate Account]
    Q --> S[Update Status & Notify]
    R --> S
    S --> T[Show Success<br/>'Status updated']
    
    style A fill:#e3f2fd
    style J fill:#c8e6c9
    style K fill:#c8e6c9
    style L fill:#c8e6c9
    style O fill:#c8e6c9
    style T fill:#c8e6c9
```

### 2.2 Room Management Section

```mermaid
flowchart TD
    A[Admin Access Room Management] --> B[Display Room Dashboard<br/>- Room Grid View<br/>- Filter Options<br/>- Search Function<br/>- Status Overview]
    
    B --> C{Select Room Action}
    C -->|Add New Room| D[Open Add Room Form<br/>- Room Number<br/>- Floor<br/>- Classification<br/>- Capacity<br/>- Description]
    
    D --> E[Add Room Amenities<br/>- WiFi<br/>- AC<br/>- Private Bathroom<br/>- Shared Kitchen<br/>- Other Facilities]
    
    E --> F[Upload Room Images<br/>- Multiple Images<br/>- Set Primary Image<br/>- Image Descriptions]
    
    F --> G[Preview Room Data]
    G --> H[Save Room]
    H --> I[Show Success<br/>'Room created successfully']
    
    C -->|Edit Room| J[Select Room to Edit]
    J --> K[Load Current Room Data<br/>- Basic Information<br/>- Amenities<br/>- Images]
    K --> L[Modify Room Details]
    L --> M[Update Images if needed]
    M --> N[Save Changes]
    N --> O[Show Success<br/>'Room updated successfully']
    
    C -->|View Room Details| P[Select Room]
    P --> Q[Display Full Room Information<br/>- Room Specifications<br/>- Amenities List<br/>- Image Gallery<br/>- Current Status]
    
    Q --> R[View Current Occupant Info<br/>- Tenant Details<br/>- Booking Information<br/>- Check-in/Check-out Dates<br/>- Payment Status]
    
    Q --> S[View Room History<br/>- Previous Occupants<br/>- Booking Timeline<br/>- Maintenance Records<br/>- Revenue Data]
    
    C -->|Delete Room| T[Select Room to Delete]
    T --> U{Check Room Status}
    U -->|Occupied/Booked| V[Show Error<br/>'Cannot delete occupied room']
    U -->|Available| W[Confirm Deletion<br/>Warning Message]
    W --> X[Soft Delete Room<br/>Keep Historical Data]
    X --> Y[Show Success<br/>'Room deleted successfully']
    
    style A fill:#e3f2fd
    style I fill:#c8e6c9
    style O fill:#c8e6c9
    style Y fill:#c8e6c9
    style V fill:#ffcdd2
```

### 2.3 Booking Management Section (Role-Based)

```mermaid
flowchart TD
    A[Admin Access Booking Management] --> B{Role Permission Check}
    
    B -->|admin| C[View Only Access<br/>- Display Booking List<br/>- Filter & Search<br/>- View Details Only<br/>- No Approval Rights]
    
    B -->|wakil_direktorat| D[Full Management Access<br/>- Display Booking List<br/>- Filter & Search<br/>- View Details<br/>- Approval Authority]
    
    C --> E[Select Booking to View]
    E --> F[Display Booking Details<br/>- Tenant Information<br/>- Room Details<br/>- Booking Dates<br/>- Payment Status<br/>- Current Status]
    F --> G[View Only Mode<br/>Cannot Make Changes]
    
    D --> H[Select Booking Action]
    H -->|View Details| I[Display Comprehensive Info<br/>- Tenant Profile<br/>- Room Information<br/>- Booking Timeline<br/>- Payment Details<br/>- Document Status]
    
    H -->|Review for Approval| J{Check Prerequisites}
    J -->|Documents Pending| K[Show Warning<br/>'Documents need approval first']
    J -->|Payment Pending| L[Show Warning<br/>'Payment verification required']
    J -->|All Requirements Met| M{Approval Decision}
    
    M -->|Approve Booking| N[Confirm Approval Action<br/>Add Approval Comments]
    N --> O[Update Booking Status<br/>'Approved']
    O --> P[Create Approval Record<br/>- Approved By: wakil_direktorat<br/>- Timestamp<br/>- Comments]
    P --> Q[Send Approval Notification<br/>- Email to Tenant<br/>- Internal Notification]
    Q --> R[Show Success<br/>'Booking approved successfully']
    
    M -->|Reject Booking| S[Enter Rejection Reason<br/>- Clear explanation<br/>- Next steps for tenant]
    S --> T[Update Booking Status<br/>'Rejected']
    T --> U[Send Rejection Notification<br/>- Email with reason<br/>- Appeal process info]
    U --> V[Process Refund if Paid]
    V --> W[Show Success<br/>'Booking rejected with reason']
    
    style A fill:#e3f2fd
    style G fill:#fff3e0
    style R fill:#c8e6c9
    style W fill:#c8e6c9
    style K fill:#ffeb3b
    style L fill:#ffeb3b
```

### 2.4 Payment Management Section (Role-Based)

```mermaid
flowchart TD
    A[Admin Access Payment Management] --> B{Role Permission Check}
    
    B -->|admin| C[View Only Access<br/>- Display Payment List<br/>- Filter by Status/Date<br/>- View Payment Details<br/>- No Verification Rights]
    
    B -->|wakil_direktorat| D[Full Verification Access<br/>- Display Payment List<br/>- Filter & Search<br/>- View Payment Details<br/>- Verification Authority]
    
    C --> E[Select Payment to View]
    E --> F[Display Payment Information<br/>- Transaction Details<br/>- Payment Method<br/>- Amount & Date<br/>- Status<br/>- Related Booking]
    F --> G[View Only Mode<br/>No Action Available]
    
    D --> H[Select Payment Action]
    H -->|View Details| I[Display Full Payment Info<br/>- Tenant Information<br/>- Booking Details<br/>- Payment Proof<br/>- Transaction History]
    
    H -->|Verify Payment| J{Payment Method Check}
    J -->|Manual Transfer| K[Review Payment Proof<br/>- Bank Receipt<br/>- Transfer Details<br/>- Amount Verification<br/>- Date Confirmation]
    
    K --> L[Cross-verify Details<br/>- Bank Statement<br/>- Expected Amount<br/>- Transfer Timing<br/>- Account Details]
    
    L --> M{Verification Decision}
    M -->|Verify Payment| N[Update Payment Status<br/>'Verified']
    N --> O[Update Related Booking<br/>Payment Status: 'verified']
    O --> P[Trigger Auto-approval<br/>If all requirements met]
    P --> Q[Send Verification Email<br/>to Tenant]
    Q --> R[Show Success<br/>'Payment verified successfully']
    
    M -->|Reject Payment| S[Enter Rejection Reason<br/>- Amount mismatch<br/>- Invalid proof<br/>- Wrong account<br/>- Timing issues]
    S --> T[Update Payment Status<br/>'Failed']
    T --> U[Send Rejection Notice<br/>- Detailed feedback<br/>- Resubmission steps]
    U --> V[Show Success<br/>'Payment rejected with feedback']
    
    J -->|Midtrans Online| W[Review Gateway Status<br/>- Transaction ID<br/>- Settlement Status<br/>- Gateway Response]
    W --> X{Gateway Status}
    X -->|Settlement| Y[Auto-verify Payment<br/>Update to 'Verified']
    X -->|Failed| Z[Mark as Failed<br/>Notify tenant]
    Y --> P
    Z --> AA[Show Failed Status]
    
    style A fill:#e3f2fd
    style G fill:#fff3e0
    style R fill:#c8e6c9
    style V fill:#c8e6c9
    style AA fill:#ffcdd2
```

### 2.5 Document Management Section (Role-Based)

```mermaid
flowchart TD
    A[Admin Access Document Management] --> B{Role Permission Check}
    
    B -->|admin| C[View Only Access<br/>- Display Document List<br/>- Filter by Type/Status<br/>- View Document Files<br/>- No Approval Rights]
    
    B -->|wakil_direktorat| D[Full Approval Access<br/>- Display Document List<br/>- Filter & Search<br/>- View Documents<br/>- Approval Authority]
    
    C --> E[Select Document to View]
    E --> F[Display Document Info<br/>- Document Type<br/>- Upload Date<br/>- Current Status<br/>- Tenant Information]
    F --> G[Open Document Viewer<br/>- PDF Preview<br/>- Image Display<br/>- Download Option]
    G --> H[View Only Mode<br/>No Approval Action]
    
    D --> I[Select Document Action]
    I -->|View Document| J[Display Document Details<br/>- Tenant Profile<br/>- Document Type<br/>- Upload Information<br/>- Current Status]
    J --> K[Open Document Viewer<br/>- Full Preview<br/>- Zoom Functionality<br/>- Download Option]
    
    I -->|Review for Approval| L[Document Quality Check<br/>- Clarity/Readability<br/>- Completeness<br/>- Authenticity<br/>- Expiration Dates<br/>- Information Accuracy]
    
    L --> M{Approval Decision}
    M -->|Approve Document| N[Update Document Status<br/>'Approved']
    N --> O[Record Approval Details<br/>- Approved By: wakil_direktorat<br/>- Timestamp<br/>- Comments (optional)]
    O --> P{Check All Required Docs}
    P -->|All Approved| Q[Update Tenant Status<br/>'Documents Verified']
    Q --> R[Enable Booking Eligibility]
    R --> S[Send Approval Email<br/>to Tenant]
    S --> T[Show Success<br/>'Document approved successfully']
    
    P -->|Others Pending| U[Show Success<br/>'Document approved, others pending']
    
    M -->|Reject Document| V[Enter Rejection Reason<br/>- Poor quality<br/>- Invalid document<br/>- Expired<br/>- Information mismatch<br/>- Missing information]
    V --> W[Update Document Status<br/>'Rejected']
    W --> X[Send Detailed Feedback<br/>- Specific issues<br/>- Resubmission guidelines<br/>- Required corrections]
    X --> Y[Show Success<br/>'Document rejected with feedback']
    
    M -->|Request Clarification| Z[Send Clarification Request<br/>- Specific questions<br/>- Additional requirements<br/>- Clarification deadline]
    Z --> AA[Update Status<br/>'Pending Clarification']
    AA --> BB[Show Success<br/>'Clarification requested']
    
    style A fill:#e3f2fd
    style H fill:#fff3e0
    style T fill:#c8e6c9
    style U fill:#c8e6c9
    style Y fill:#c8e6c9
    style BB fill:#c8e6c9
```

### 2.6 Issue Management Section

```mermaid
flowchart TD
    A[Admin Access Issue Management] --> B[Display Issue Dashboard<br/>- Issue Statistics<br/>- Status Distribution<br/>- Priority Levels<br/>- Recent Activity]
    
    B --> C[Filter & Search Issues<br/>- Status Filter<br/>- Priority Filter<br/>- Category Filter<br/>- Date Range<br/>- Assigned To Filter]
    
    C --> D[Select Issue to Handle]
    D --> E[Display Issue Details<br/>- Reporter Information<br/>- Issue Description<br/>- Attached Images<br/>- Current Status<br/>- Priority Level<br/>- Assignment Info<br/>- History Timeline]
    
    E --> F[View Issue Images<br/>- Image Gallery<br/>- Zoom & Download<br/>- Image Descriptions]
    
    E --> G{Issue Management Action}
    G -->|Update Status| H[Select New Status<br/>- Open<br/>- In Progress<br/>- Resolved<br/>- Closed]
    H --> I[Add Status Update Comment<br/>- Reason for change<br/>- Next steps<br/>- Timeline estimate]
    I --> J[Attach Progress Images<br/>(Optional)<br/>- Before/After photos<br/>- Work progress<br/>- Resolution evidence]
    J --> K[Save Status Update]
    K --> L[Send Update Notification<br/>- Email to Reporter<br/>- Internal notifications]
    L --> M[Show Success<br/>'Status updated successfully']
    
    G -->|Assign Issue| N[Select Staff Assignment<br/>- Available admin staff<br/>- Workload consideration<br/>- Expertise matching]
    N --> O[Add Assignment Notes<br/>- Special instructions<br/>- Priority level<br/>- Deadline]
    O --> P[Update Assignment<br/>- Assigned to staff<br/>- Status: In Progress]
    P --> Q[Send Assignment Email<br/>- To assigned staff<br/>- Issue details included]
    Q --> R[Notify Reporter<br/>'Issue assigned to team']
    R --> S[Show Success<br/>'Issue assigned successfully']
    
    G -->|Add Comment| T[Enter Comment/Update<br/>- Progress update<br/>- Response to reporter<br/>- Internal notes]
    T --> U[Attach Supporting Images<br/>(Optional)<br/>- Progress photos<br/>- Evidence<br/>- Documentation]
    U --> V[Post Comment]
    V --> W[Send Comment Notification<br/>to Reporter]
    W --> X[Show Success<br/>'Comment added successfully']
    
    G -->|Resolve Issue| Y[Enter Resolution Details<br/>- Actions taken<br/>- Problem solution<br/>- Resolution summary<br/>- Prevention measures]
    Y --> Z[Attach Resolution Images<br/>- Final result photos<br/>- Completed work<br/>- Quality assurance]
    Z --> AA[Update Status to 'Resolved']
    AA --> BB[Send Resolution Notification<br/>to Reporter]
    BB --> CC[Request Feedback<br/>- Satisfaction rating<br/>- Additional comments<br/>- Service evaluation]
    CC --> DD[Show Success<br/>'Issue resolved successfully']
    
    style A fill:#e3f2fd
    style M fill:#c8e6c9
    style S fill:#c8e6c9
    style X fill:#c8e6c9
    style DD fill:#c8e6c9
```

---

## Role-Based Access Control Summary

### Admin Role Permissions:
- **View Only Access** for:
  - Booking Management (cannot approve)
  - Payment Management (cannot verify)
  - Document Management (cannot approve)
- **Full Access** for:
  - Tenant Management
  - Room Management
  - Issue Management
  - Analytics (basic)

### Wakil Direktorat Role Permissions:
- **Full Management Access** for:
  - All sections with complete functionality
- **Approval Authority** for:
  - Booking approvals/rejections
  - Payment verification/rejection
  - Document approval/rejection
- **Advanced Analytics Access**

---

## Approval Workflow Summary

### Key Approval Points:
1. **Document Approval** (Required first)
   - Only `wakil_direktorat` can approve/reject documents
   - Must approve all required documents before tenant can book

2. **Payment Verification** (Required for booking approval)
   - Only `wakil_direktorat` can verify/reject payments
   - Manual transfer verification or Midtrans auto-verification

3. **Booking Approval** (Final step)
   - Only `wakil_direktorat` can approve/reject bookings
   - Requires both documents approved AND payment verified
   - Auto-approval trigger when all prerequisites met

### Process Flow:
```
Tenant Registers → Documents Submitted → Payment Made → Booking Created
                     ↓                       ↓              ↓
                Document Approval     Payment Verification  Booking Approval
                (wakil_direktorat)    (wakil_direktorat)   (wakil_direktorat)
```

---

## System Architecture Notes

### Key Features:
1. **Role-Based Access Control (RBAC)**: Strict separation of admin vs approval authority
2. **Multi-level Approval System**: Documents → Payment → Booking approval sequence
3. **Comprehensive History Tracking**: Booking, payment, and document history for each tenant
4. **Advanced Analytics**: Role-based analytics dashboard with export capabilities
5. **Issue Management**: Complete lifecycle management with image support and status tracking
6. **Room Management**: Full CRUD operations with image gallery and occupancy tracking

### Technology Integration:
- **Backend**: localhost:8001/v1 API endpoints
- **Database**: PostgreSQL with optimized schema
- **Authentication**: JWT tokens with role-based permissions
- **File Storage**: Local storage with image processing
- **Payment Gateway**: Midtrans integration with manual fallback

### Security & Audit:
- All approval actions logged with admin ID and timestamp
- File upload validation and size restrictions
- Role-based access enforcement at API level
- Comprehensive audit trail for all administrative actions

---

*Documentation generated for Rusunawa Admin System v1.0*  
*Last updated: June 29, 2025*
