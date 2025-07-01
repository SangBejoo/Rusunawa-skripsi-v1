# Use Case Diagram Admin - Sistem Rusunawa

Dokumen ini menyediakan use case diagram untuk sistem manajemen Rusunawa yang menggambarkan interaksi **Admin** dan **Wakil Direktorat** dengan sistem.

## Use Case Diagram Utama

```mermaid
graph TB
    %% Actors
    Admin((Admin))
    WakilDirektorat((Wakil Direktorat))
    SuperAdmin((Super Admin))
    
    %% Authentication Use Cases
    subgraph "Autentikasi"
        UC_Login[Login ke Sistem]
        UC_Register[Registrasi Admin Baru]
        UC_Logout[Logout dari Sistem]
    end
    
    %% Dashboard & Analytics
    subgraph "Dashboard & Analitik"
        UC_ViewDashboard[Lihat Dashboard]
        UC_ViewAnalytics[Lihat Analitik]
        UC_ExportReport[Export Laporan]
        UC_ViewStats[Lihat Statistik Sistem]
    end
    
    %% Tenant Management
    subgraph "Manajemen Penyewa"
        UC_ViewTenants[Lihat Daftar Penyewa]
        UC_ViewTenantDetail[Lihat Detail Penyewa]
        UC_ViewTenantHistory[Lihat Riwayat Penyewa]
    end
    
    %% Room Management
    subgraph "Manajemen Kamar"
        UC_CreateRoom[Buat Kamar Baru]
        UC_ViewRooms[Lihat Daftar Kamar]
        UC_EditRoom[Edit Kamar]
        UC_DeleteRoom[Hapus Kamar]
        UC_ViewRoomDetail[Lihat Detail Kamar]
        UC_UploadRoomImages[Upload Gambar Kamar]
        UC_ViewOccupancy[Lihat Info Penghuni]
    end
    
    %% Booking Management
    subgraph "Manajemen Booking"
        UC_ViewBookings[Lihat Daftar Booking]
        UC_ViewBookingDetail[Lihat Detail Booking]
        UC_ApproveBooking[Setujui Booking]
        UC_RejectBooking[Tolak Booking]
        UC_ReviewBooking[Review Booking]
    end
    
    %% Payment Management
    subgraph "Manajemen Pembayaran"
        UC_ViewPayments[Lihat Daftar Pembayaran]
        UC_ViewPaymentDetail[Lihat Detail Pembayaran]
        UC_VerifyPayment[Verifikasi Pembayaran]
        UC_RejectPayment[Tolak Pembayaran]
        UC_ViewPaymentProof[Lihat Bukti Pembayaran]
    end
    
    %% Document Management
    subgraph "Manajemen Dokumen"
        UC_ViewDocuments[Lihat Daftar Dokumen]
        UC_ViewDocumentDetail[Lihat Detail Dokumen]
        UC_ApproveDocument[Setujui Dokumen]
        UC_RejectDocument[Tolak Dokumen]
        UC_DownloadDocument[Download Dokumen]
    end
    
    %% Issue Management
    subgraph "Manajemen Issue"
        UC_ViewIssues[Lihat Daftar Issue]
        UC_ViewIssueDetail[Lihat Detail Issue]
        UC_UpdateIssueStatus[Update Status Issue]
        UC_CompleteIssue[Selesaikan Issue]
        UC_UploadCompletionPhoto[Upload Foto Penyelesaian]
    end
    
    %% Super Admin connections
    SuperAdmin -.-> UC_Register
    
    %% Admin connections (Read-Only)
    Admin --> UC_Login
    Admin --> UC_Logout
    Admin --> UC_ViewDashboard
    Admin --> UC_ViewAnalytics
    Admin --> UC_ViewStats
    Admin --> UC_ViewTenants
    Admin --> UC_ViewTenantDetail
    Admin --> UC_ViewTenantHistory
    Admin --> UC_CreateRoom
    Admin --> UC_ViewRooms
    Admin --> UC_EditRoom
    Admin --> UC_DeleteRoom
    Admin --> UC_ViewRoomDetail
    Admin --> UC_UploadRoomImages
    Admin --> UC_ViewOccupancy
    Admin --> UC_ViewBookings
    Admin --> UC_ViewBookingDetail
    Admin --> UC_ViewPayments
    Admin --> UC_ViewPaymentDetail
    Admin --> UC_ViewPaymentProof
    Admin --> UC_ViewDocuments
    Admin --> UC_ViewDocumentDetail
    Admin --> UC_DownloadDocument
    Admin --> UC_ViewIssues
    Admin --> UC_ViewIssueDetail
    Admin --> UC_UpdateIssueStatus
    Admin --> UC_CompleteIssue
    Admin --> UC_UploadCompletionPhoto
    
    %% Wakil Direktorat connections (Full Access)
    WakilDirektorat --> UC_Login
    WakilDirektorat --> UC_Logout
    WakilDirektorat --> UC_ViewDashboard
    WakilDirektorat --> UC_ViewAnalytics
    WakilDirektorat --> UC_ExportReport
    WakilDirektorat --> UC_ViewStats
    WakilDirektorat --> UC_ViewTenants
    WakilDirektorat --> UC_ViewTenantDetail
    WakilDirektorat --> UC_ViewTenantHistory
    WakilDirektorat --> UC_CreateRoom
    WakilDirektorat --> UC_ViewRooms
    WakilDirektorat --> UC_EditRoom
    WakilDirektorat --> UC_DeleteRoom
    WakilDirektorat --> UC_ViewRoomDetail
    WakilDirektorat --> UC_UploadRoomImages
    WakilDirektorat --> UC_ViewOccupancy
    WakilDirektorat --> UC_ViewBookings
    WakilDirektorat --> UC_ViewBookingDetail
    WakilDirektorat --> UC_ApproveBooking
    WakilDirektorat --> UC_RejectBooking
    WakilDirektorat --> UC_ReviewBooking
    WakilDirektorat --> UC_ViewPayments
    WakilDirektorat --> UC_ViewPaymentDetail
    WakilDirektorat --> UC_VerifyPayment
    WakilDirektorat --> UC_RejectPayment
    WakilDirektorat --> UC_ViewPaymentProof
    WakilDirektorat --> UC_ViewDocuments
    WakilDirektorat --> UC_ViewDocumentDetail
    WakilDirektorat --> UC_ApproveDocument
    WakilDirektorat --> UC_RejectDocument
    WakilDirektorat --> UC_DownloadDocument
    WakilDirektorat --> UC_ViewIssues
    WakilDirektorat --> UC_ViewIssueDetail
    WakilDirektorat --> UC_UpdateIssueStatus
    WakilDirektorat --> UC_CompleteIssue
    WakilDirektorat --> UC_UploadCompletionPhoto
    
    %% Styling
    classDef actorStyle fill:#E1F5FE,stroke:#0277BD,stroke-width:2px
    classDef adminUseCase fill:#F3E5F5,stroke:#7B1FA2,stroke-width:1px
    classDef directorUseCase fill:#E8F5E8,stroke:#388E3C,stroke-width:1px
    classDef sharedUseCase fill:#FFF3E0,stroke:#F57C00,stroke-width:1px
    
    class Admin,WakilDirektorat,SuperAdmin actorStyle
```

## Diagram Use Case Berdasarkan Role

### 1. Admin (Akses Lihat-Saja)

```mermaid
graph TB
    Admin((Admin))
    
    subgraph "Use Cases Admin"
        %% Read-Only Access
        UC_ViewDashboard[Lihat Dashboard]
        UC_ViewAnalytics[Lihat Analitik]
        UC_ViewTenants[Lihat Daftar Penyewa]
        UC_ViewRooms[Lihat Daftar Kamar]
        UC_ManageRooms[Kelola Kamar CRUD]
        UC_ViewBookingsRO[Lihat Booking Read-Only]
        UC_ViewPaymentsRO[Lihat Pembayaran Read-Only]
        UC_ViewDocumentsRO[Lihat Dokumen Read-Only]
        UC_ManageIssues[Kelola Issue]
    end
    
    Admin --> UC_ViewDashboard
    Admin --> UC_ViewAnalytics
    Admin --> UC_ViewTenants
    Admin --> UC_ViewRooms
    Admin --> UC_ManageRooms
    Admin --> UC_ViewBookingsRO
    Admin --> UC_ViewPaymentsRO
    Admin --> UC_ViewDocumentsRO
    Admin --> UC_ManageIssues
    
    %% Constraints
    UC_ViewBookingsRO -.- Note1[Tanpa Aksi Approval]
    UC_ViewPaymentsRO -.- Note2[Tanpa Aksi Verifikasi]
    UC_ViewDocumentsRO -.- Note3[Tanpa Aksi Approval]
    
    classDef readOnly fill:#FFEBEE,stroke:#C62828,stroke-width:2px
    classDef note fill:#FFFDE7,stroke:#F9A825,stroke-width:1px,stroke-dasharray: 5 5
    
    class UC_ViewBookingsRO,UC_ViewPaymentsRO,UC_ViewDocumentsRO readOnly
    class Note1,Note2,Note3 note
```

### 2. Wakil Direktorat (Akses Penuh)

```mermaid
graph TB
    WakilDirektorat((Wakil Direktorat))
    
    subgraph "Use Cases Wakil Direktorat"
        %% Full Access
        UC_FullDashboard[Dashboard Lengkap]
        UC_FullAnalytics[Analitik + Export]
        UC_ManageTenants[Kelola Penyewa]
        UC_ManageRooms[Kelola Kamar CRUD]
        UC_ApproveBookings[Setujui/Tolak Booking]
        UC_VerifyPayments[Verifikasi/Tolak Pembayaran]
        UC_ApproveDocuments[Setujui/Tolak Dokumen]
        UC_ManageIssues[Kelola Issue]
    end
    
    WakilDirektorat --> UC_FullDashboard
    WakilDirektorat --> UC_FullAnalytics
    WakilDirektorat --> UC_ManageTenants
    WakilDirektorat --> UC_ManageRooms
    WakilDirektorat --> UC_ApproveBookings
    WakilDirektorat --> UC_VerifyPayments
    WakilDirektorat --> UC_ApproveDocuments
    WakilDirektorat --> UC_ManageIssues
    
    %% Authorities
    UC_ApproveBookings -.- Auth1[Otoritas Approval]
    UC_VerifyPayments -.- Auth2[Otoritas Verifikasi]
    UC_ApproveDocuments -.- Auth3[Otoritas Approval]
    
    classDef fullAccess fill:#E8F5E8,stroke:#2E7D32,stroke-width:2px
    classDef authority fill:#E3F2FD,stroke:#1565C0,stroke-width:1px,stroke-dasharray: 5 5
    
    class UC_ApproveBookings,UC_VerifyPayments,UC_ApproveDocuments fullAccess
    class Auth1,Auth2,Auth3 authority
```

## Detail Use Case Spesifikasi

### UC-001: Login ke Sistem
- **Aktor**: Admin, Wakil Direktorat
- **Deskripsi**: User melakukan autentikasi untuk mengakses sistem
- **Precondition**: User memiliki kredensial valid
- **Postcondition**: User berhasil login dan diarahkan ke dashboard sesuai role
- **Flow**: Submit kredensial → Validasi → Generate JWT → Redirect berdasarkan role

### UC-002: Kelola Kamar (CRUD)
- **Aktor**: Admin, Wakil Direktorat
- **Deskripsi**: Mengelola data kamar (Create, Read, Update, Delete)
- **Precondition**: User terautentikasi
- **Postcondition**: Data kamar berhasil dikelola
- **Constraint**: Kamar tidak bisa dihapus jika ada penyewa aktif atau booking pending

### UC-003: Setujui/Tolak Booking
- **Aktor**: Wakil Direktorat (Exclusive)
- **Deskripsi**: Menyetujui atau menolak booking yang masuk
- **Precondition**: Role wakil_direktorat, booking berstatus pending
- **Postcondition**: Status booking terupdate menjadi approved/rejected
- **Flow**: Review booking → Keputusan → Update status → Log audit

### UC-004: Verifikasi Pembayaran
- **Aktor**: Wakil Direktorat (Exclusive)
- **Deskripsi**: Memverifikasi atau menolak pembayaran berdasarkan bukti
- **Precondition**: Role wakil_direktorat, pembayaran berstatus pending
- **Postcondition**: Status pembayaran terupdate menjadi verified/rejected
- **Flow**: Review bukti → Keputusan → Update status → Log audit

### UC-005: Lihat Data Read-Only
- **Aktor**: Admin (Restricted)
- **Deskripsi**: Melihat data booking/pembayaran/dokumen tanpa aksi approval
- **Precondition**: Role admin
- **Postcondition**: Data ditampilkan tanpa tombol aksi
- **Constraint**: RBAC mencegah aksi approval/verifikasi

### UC-006: Kelola Issue
- **Aktor**: Admin, Wakil Direktorat
- **Deskripsi**: Mengelola issue dari penyewa
- **Precondition**: User terautentikasi
- **Postcondition**: Issue berhasil diupdate/diselesaikan
- **Flow**: Update status → Upload foto penyelesaian (jika selesai) → Log audit

## Matriks Akses Use Case

| Use Case | Admin | Wakil Direktorat | Keterangan |
|----------|-------|------------------|------------|
| Login/Logout | ✅ | ✅ | Akses penuh |
| Dashboard/Analitik | ✅ (Lihat) | ✅ (Lihat + Export) | Wakil direktur bisa export |
| Kelola Penyewa | ✅ (Lihat) | ✅ (Lihat) | View-only untuk keduanya |
| Kelola Kamar | ✅ (CRUD) | ✅ (CRUD) | Akses penuh untuk keduanya |
| Kelola Booking | ✅ (Lihat) | ✅ (Approve/Reject) | Admin read-only |
| Kelola Pembayaran | ✅ (Lihat) | ✅ (Verify/Reject) | Admin read-only |
| Kelola Dokumen | ✅ (Lihat) | ✅ (Approve/Reject) | Admin read-only |
| Kelola Issue | ✅ (Update) | ✅ (Update) | Akses penuh untuk keduanya |

## Batasan Sistem

### Role-Based Constraints:
1. **Admin**: Tidak bisa melakukan approval/verifikasi pada booking, pembayaran, dan dokumen
2. **Wakil Direktorat**: Memiliki otoritas penuh untuk semua operasi approval
3. **Super Admin**: Hanya bisa membuat akun admin baru, tidak terlibat dalam operasional

### Business Rules:
1. Kamar tidak bisa dihapus jika ada penyewa aktif
2. Kamar tidak bisa dihapus jika ada booking aktif/pending
3. Semua aksi approval/verifikasi memerlukan RBAC check
4. Issue completion wajib disertai foto bukti penyelesaian
5. Audit trail wajib untuk semua aksi administratif

### Technical Constraints:
1. JWT token dengan role claims untuk autentikasi
2. RBAC service untuk validasi permission real-time
3. File storage dengan validasi untuk upload
4. Database transaction untuk operasi critical

---

*Dokumentasi Use Case Diagram Admin Rusunawa v1.0*  
*Terakhir diupdate: 29 Juni 2025*
