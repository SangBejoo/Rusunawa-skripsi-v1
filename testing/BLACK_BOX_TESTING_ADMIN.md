# BLACK BOX TESTING - ADMIN/USER POV
## Sistem Manajemen Rusunawa

### OVERVIEW
Pengujian Black Box untuk sistem manajemen rusunawa dari perspektif Admin dan User (bukan tenant). Testing ini meliputi semua fungsi utama yang dapat diakses oleh role admin, wakil_direktorat, dan super_admin.

---

## 1. AUTHENTICATION & AUTHORIZATION TESTING

### 1.1 Login Authentication
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| AUTH_001 | Login dengan kredensial admin valid | email: admin@rusunawa.com, password: admin123 | Login berhasil, redirect ke dashboard, token JWT valid | | |
| AUTH_002 | Login dengan email tidak terdaftar | email: notexist@test.com, password: test123 | Error message "Email tidak terdaftar" | | |
| AUTH_003 | Login dengan password salah | email: admin@rusunawa.com, password: wrongpass | Error message "Password salah" | | |
| AUTH_004 | Login dengan field email kosong | email: "", password: admin123 | Error validation "Email wajib diisi" | | |
| AUTH_005 | Login dengan field password kosong | email: admin@rusunawa.com, password: "" | Error validation "Password wajib diisi" | | |
| AUTH_006 | Login dengan format email invalid | email: "invalid-email", password: admin123 | Error validation "Format email tidak valid" | | |

### 1.2 Role-Based Access Control (RBAC)
| Test Case ID | Skenario | Role | Endpoint/Action | Expected Result | Actual Result | Status |
|--------------|----------|------|-----------------|-----------------|---------------|---------|
| RBAC_001 | Admin mengakses dashboard | admin | GET /v1/dashboard | Akses berhasil, data dashboard tampil | | |
| RBAC_002 | Admin approve booking | admin | POST /v1/bookings/{id}/approve | Error "Insufficient permissions" (hanya wakil_direktorat yang bisa) | | |
| RBAC_003 | Wakil Direktorat approve booking | wakil_direktorat | POST /v1/bookings/{id}/approve | Approve berhasil, status booking berubah | | |
| RBAC_004 | Super Admin akses semua fitur | super_admin | All endpoints | Akses penuh ke semua fitur | | |
| RBAC_005 | Akses dengan token expired | Any role | Any protected endpoint | Error 401 "Token expired" | | |
| RBAC_006 | Akses tanpa token | No auth | Any protected endpoint | Error 401 "Unauthorized" | | |

---

## 2. USER MANAGEMENT TESTING

### 2.1 User CRUD Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| USER_001 | Create user baru | name: "John Doe", email: "john@test.com", role: "admin" | User berhasil dibuat, return user_id | | |
| USER_002 | Create user dengan email duplicate | email yang sudah ada | Error "Email sudah terdaftar" | | |
| USER_003 | Get user by ID valid | user_id: 1 | Return data user lengkap | | |
| USER_004 | Get user by ID tidak exist | user_id: 99999 | Error "User tidak ditemukan" | | |
| USER_005 | Update user data | name: "John Updated", role: "wakil_direktorat" | Data user berhasil diupdate | | |
| USER_006 | Delete user | user_id: 5 | User berhasil dihapus, soft delete | | |
| USER_007 | Get all users | - | Return list semua users dengan pagination | | |

### 2.2 User Validation
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| USER_VAL_001 | Create user tanpa nama | name: "", email: "test@test.com" | Error validation "Nama wajib diisi" | | |
| USER_VAL_002 | Create user dengan email invalid | email: "invalid-email" | Error validation "Format email tidak valid" | | |
| USER_VAL_003 | Create user dengan role invalid | role: "invalid_role" | Error validation "Role tidak valid" | | |

---

## 3. ROOM MANAGEMENT TESTING

### 3.1 Room CRUD Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ROOM_001 | Create room baru | name: "Kamar A101", classification: "perempuan", capacity: 2 | Room berhasil dibuat | | |
| ROOM_002 | Create room dengan nama duplicate | name yang sudah ada | Error "Nama ruangan sudah ada" | | |
| ROOM_003 | Get room by ID | room_id: 1 | Return data room lengkap dengan amenities | | |
| ROOM_004 | Update room data | name: "Kamar A101 Updated", capacity: 4 | Room berhasil diupdate | | |
| ROOM_005 | Delete room | room_id: 5 | Room berhasil dihapus | | |
| ROOM_006 | Get all rooms | - | Return list rooms dengan filter dan pagination | | |

### 3.2 Room Amenities Management
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ROOM_AM_001 | Add amenity ke room | room_id: 1, amenity: "WiFi", description: "High speed internet" | Amenity berhasil ditambahkan | | |
| ROOM_AM_002 | Update room amenity | amenity_id: 1, description: "Super fast WiFi" | Amenity berhasil diupdate | | |
| ROOM_AM_003 | Remove amenity dari room | room_id: 1, amenity_name: "WiFi" | Amenity berhasil dihapus | | |
| ROOM_AM_004 | Get room amenities | room_id: 1 | Return list amenities untuk room | | |

### 3.3 Room Images Management
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ROOM_IMG_001 | Upload room image | room_id: 1, image_file: valid_jpg | Image berhasil diupload | | |
| ROOM_IMG_002 | Set primary image | image_id: 1 | Image berhasil di-set sebagai primary | | |
| ROOM_IMG_003 | Delete room image | image_id: 1 | Image berhasil dihapus | | |
| ROOM_IMG_004 | Upload invalid file format | file: invalid_format.txt | Error "Format file tidak didukung" | | |

### 3.4 Dynamic Rate Calculation
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ROOM_RATE_001 | Get rate mahasiswa laki-laki | tenant_type: "mahasiswa", classification: "laki_laki", rental_type: "bulanan" | Return rate: 300000 | | |
| ROOM_RATE_002 | Get rate non-mahasiswa perempuan | tenant_type: "non_mahasiswa", classification: "perempuan", rental_type: "bulanan" | Return rate: 500000 | | |
| ROOM_RATE_003 | Get rate VIP | classification: "VIP", rental_type: "harian" | Return rate: 150000 | | |
| ROOM_RATE_004 | Get rate ruang rapat | classification: "ruang_rapat", rental_type: "harian" | Return rate: 500000 | | |

---

## 4. BOOKING MANAGEMENT TESTING

### 4.1 Booking Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| BOOK_001 | View all bookings | - | Return list booking dengan status dan pagination | | |
| BOOK_002 | Get booking details | booking_id: 1 | Return detail booking lengkap | | |
| BOOK_003 | Update booking status (admin) | booking_id: 1, status: "cancelled" | Status berhasil diupdate | | |
| BOOK_004 | Approve booking (wakil_direktorat) | booking_id: 1 | Booking berhasil di-approve, status berubah | | |
| BOOK_005 | Approve booking (admin) | booking_id: 1 | Error "Insufficient permissions" | | |
| BOOK_006 | Get booking payment status | booking_id: 1 | Return payment status dan details | | |

### 4.2 Booking Filters & Search
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| BOOK_FIL_001 | Filter by status | status: "pending" | Return hanya booking dengan status pending | | |
| BOOK_FIL_002 | Filter by date range | start_date: "2025-01-01", end_date: "2025-01-31" | Return booking dalam rentang tanggal | | |
| BOOK_FIL_003 | Search by tenant name | search: "John" | Return booking dengan nama tenant mengandung "John" | | |

---

## 5. DOCUMENT MANAGEMENT TESTING

### 5.1 Document Review & Approval
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| DOC_001 | Get pending documents | - | Return list dokumen dengan status pending | | |
| DOC_002 | Review document (approve) | doc_id: 1, status: "approved", notes: "Dokumen lengkap" | Dokumen berhasil di-approve | | |
| DOC_003 | Review document (reject) | doc_id: 1, status: "rejected", notes: "Foto tidak jelas" | Dokumen berhasil di-reject | | |
| DOC_004 | Get document image | doc_id: 1 | Return image file dengan proper headers | | |
| DOC_005 | Get document thumbnail | doc_id: 1 | Return thumbnail image | | |
| DOC_006 | Batch approve documents | doc_ids: [1,2,3], notes: "Batch approval" | Semua dokumen berhasil di-approve | | |

### 5.2 Document Filters
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| DOC_FIL_001 | Filter by status | status: "pending" | Return dokumen dengan status pending | | |
| DOC_FIL_002 | Filter by document type | doc_type: "ktp" | Return hanya dokumen KTP | | |
| DOC_FIL_003 | Get all documents | - | Return semua dokumen dengan pagination | | |

---

## 6. PAYMENT MANAGEMENT TESTING

### 6.1 Payment Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| PAY_001 | View payment proofs | - | Return list payment proofs untuk review | | |
| PAY_002 | Verify payment | payment_id: 1, status: "verified" | Payment berhasil diverifikasi | | |
| PAY_003 | Reject payment | payment_id: 1, status: "failed", notes: "Bukti tidak valid" | Payment berhasil di-reject | | |
| PAY_004 | Get payment details | payment_id: 1 | Return detail payment lengkap | | |

---

## 7. ISSUE MANAGEMENT TESTING

### 7.1 Issue Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ISS_001 | View all issues | - | Return list issues dengan status dan priority | | |
| ISS_002 | Get issue details | issue_id: 1 | Return detail issue dengan attachments | | |
| ISS_003 | Update issue status | issue_id: 1, status: "in_progress" | Status issue berhasil diupdate | | |
| ISS_004 | Close issue | issue_id: 1, status: "resolved", notes: "Masalah telah diperbaiki" | Issue berhasil di-close | | |
| ISS_005 | Get issue attachments | issue_id: 1 | Return list gambar attachment | | |

---

## 8. NOTIFICATION TESTING

### 8.1 Notification Operations
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| NOT_001 | Get user notifications | user_id: 1 | Return list notifikasi user | | |
| NOT_002 | Mark notification as read | notification_id: 1 | Notifikasi berhasil di-mark sebagai read | | |
| NOT_003 | Mark all notifications as read | user_id: 1 | Semua notifikasi user di-mark sebagai read | | |
| NOT_004 | Create notification | message: "Test notification" | Notifikasi berhasil dibuat | | |
| NOT_005 | Delete notification | notification_id: 1 | Notifikasi berhasil dihapus | | |

---

## 9. INTEGRATION TESTING

### 9.1 End-to-End Workflows
| Test Case ID | Skenario | Workflow Steps | Expected Result | Actual Result | Status |
|--------------|----------|----------------|-----------------|---------------|---------|
| INT_001 | Complete booking approval flow | 1. View pending booking 2. Review details 3. Approve booking 4. Check status update | Booking berhasil di-approve end-to-end | | |
| INT_002 | Document review workflow | 1. Get pending docs 2. View document image 3. Approve/reject 4. Send notification | Dokumen berhasil direview end-to-end | | |
| INT_003 | Payment verification workflow | 1. View payment proof 2. Verify payment 3. Update booking status 4. Send notification | Payment berhasil diverifikasi end-to-end | | |

---

## 10. ERROR HANDLING & EDGE CASES

### 10.1 Error Scenarios
| Test Case ID | Skenario | Input Data | Expected Result | Actual Result | Status |
|--------------|----------|------------|-----------------|---------------|---------|
| ERR_001 | Database connection failure | Any API call saat DB down | Error 500 "Database connection failed" | | |
| ERR_002 | Invalid JSON payload | Malformed JSON | Error 400 "Invalid JSON format" | | |
| ERR_003 | Missing required fields | Request tanpa field wajib | Error 400 dengan detail field yang hilang | | |
| ERR_004 | Rate limiting | > 100 requests per minute | Error 429 "Too many requests" | | |
| ERR_005 | File upload too large | File > 10MB | Error 413 "File too large" | | |

---

## SUMMARY TESTING MATRIX

### Test Coverage by Module
| Module | Total Test Cases | Passed | Failed | Pending |
|--------|------------------|---------|---------|---------|
| Authentication | 12 | | | |
| User Management | 10 | | | |
| Room Management | 16 | | | |
| Booking Management | 9 | | | |
| Document Management | 9 | | | |
| Payment Management | 4 | | | |
| Issue Management | 5 | | | |
| Notification | 5 | | | |
| Integration | 3 | | | |
| Error Handling | 5 | | | |
| **TOTAL** | **78** | | | |

### Test Environment
- **Backend URL**: localhost:8001/v1
- **Database**: PostgreSQL
- **Authentication**: JWT Token
- **Testing Tool**: Postman/curl
- **Browser**: Chrome/Firefox untuk UI testing

### Test Data Setup
- Admin user: admin@rusunawa.com / admin123
- Wakil Direktorat: wakil@rusunawa.com / wakil123
- Super Admin: superadmin@rusunawa.com / super123
- Test rooms: A101, A102, B101 (various classifications)
- Sample bookings, documents, payments untuk testing

---

**Note**: Testing ini fokus pada Black Box testing dari perspektif Admin/User saja, tidak termasuk tenant functionality.
