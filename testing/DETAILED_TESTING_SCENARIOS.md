# DETAILED TESTING SCENARIOS - ADMIN/USER POV
## Langkah-langkah Testing untuk Black Box & UAT

### OVERVIEW
Dokumen ini berisi langkah-langkah detail untuk melaksanakan Black Box Testing dan UAT untuk sistem manajemen rusunawa dari perspektif Admin/User. Setiap skenario dilengkapi dengan step-by-step instructions dan expected results.

---

## PREPARATION PHASE

### Test Environment Setup
1. **Backend Service**: Pastikan localhost:8001/v1 running
2. **Database**: PostgreSQL dengan test data
3. **Testing Tools**: Postman, Browser (Chrome/Firefox), Google Form
4. **Test Accounts**:
   - Admin: admin@rusunawa.com / admin123
   - Wakil Direktorat: wakil@rusunawa.com / wakil123
   - Super Admin: superadmin@rusunawa.com / super123

### Test Data Preparation
```sql
-- Insert test users
INSERT INTO users (name, email, role, password_hash) VALUES
('Admin Test', 'admin@rusunawa.com', 'admin', 'hashed_password'),
('Wakil Direktorat', 'wakil@rusunawa.com', 'wakil_direktorat', 'hashed_password'),
('Super Admin', 'superadmin@rusunawa.com', 'super_admin', 'hashed_password');

-- Insert test rooms
INSERT INTO rooms (name, classification, capacity, description) VALUES
('Kamar A101', 'perempuan', 2, 'Kamar untuk mahasiswi'),
('Kamar B102', 'laki_laki', 2, 'Kamar untuk mahasiswa'),
('Ruang VIP01', 'VIP', 1, 'Kamar VIP'),
('Ruang Rapat 1', 'ruang_rapat', 20, 'Ruang meeting besar');

-- Insert test bookings
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, status, payment_status) VALUES
(1, 1, '2025-07-01', '2025-07-31', 'pending', 'pending'),
(2, 2, '2025-07-01', '2025-07-31', 'approved', 'verified'),
(3, 3, '2025-07-15', '2025-07-16', 'pending', 'pending');
```

---

## SECTION 0: REGISTRATION TESTING

### Scenario 0.1 - User Registration
**Objective**: Memastikan user baru dapat melakukan registrasi dan login dengan data yang didaftarkan

**Steps**:
1. Buka halaman registrasi (Register)
2. Isi data:
   - Nama: "User UAT"
   - Email: "uatuser@rusunawa.com"
   - Password: "uatpass123"
   - Role: "user" (atau sesuai kebutuhan)
3. Klik tombol "Register"
4. Cek notifikasi sukses
5. Lanjut ke halaman login
6. Login dengan email dan password yang baru didaftarkan

**Expected Result**:
- Registrasi berhasil
- User baru muncul di database
- Bisa login dengan email & password yang didaftarkan
- Redirect ke dashboard/user area

**API Testing**:
```bash
curl -X POST http://localhost:8001/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "User UAT",
    "email": "uatuser@rusunawa.com",
    "password": "uatpass123",
    "role": "user"
  }'
```

**Expected Response**:
```json
{
  "status": "success",
  "message": "Registration successful",
  "data": {
    "user_id": 10,
    "email": "uatuser@rusunawa.com",
    "role": "user"
  }
}
```

---

## SECTION 1: AUTHENTICATION TESTING

### Scenario 1.1 - Valid Login
**Objective**: Verify successful login with valid credentials

**Steps**:
1. Open browser and navigate to login page
2. Enter email: `uatuser@rusunawa.com` (hasil register)
3. Enter password: `uatpass123`
4. Click "Login" button
5. Observe response and redirection

**Expected Result**:
- Login successful
- Redirected to dashboard
- JWT token stored in browser
- User role displayed correctly

**API Testing**:
```bash
curl -X POST http://localhost:8001/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "uatuser@rusunawa.com",
    "password": "uatpass123"
  }'
```

**Expected Response**:
```json
{
  "status": "success",
  "message": "Login successful",
  "data": {
    "user_id": 10,
    "role": "user",
    "token": "jwt_token_here"
  }
}
```

### Scenario 1.2 - Invalid Email
**Objective**: Verify error handling for non-existent email

**Steps**:
1. Navigate to login page
2. Enter email: `notexist@test.com`
3. Enter password: `test123`
4. Click "Login" button
5. Observe error message

**Expected Result**:
- Login failed
- Error message: "Email tidak terdaftar"
- No redirection
- No token generated

### Scenario 1.3 - Wrong Password
**Objective**: Verify error handling for incorrect password

**Steps**:
1. Navigate to login page
2. Enter email: `admin@rusunawa.com`
3. Enter password: `wrongpassword`
4. Click "Login" button
5. Observe error message

**Expected Result**:
- Login failed
- Error message: "Password salah"
- Account not locked (for first few attempts)

### Scenario 1.4 - Empty Fields Validation
**Objective**: Test form validation for empty fields

**Steps**:
1. Navigate to login page
2. Leave email field empty
3. Enter password: `admin123`
4. Click "Login" button
5. Check validation message
6. Clear password, enter email, test again

**Expected Result**:
- Validation error: "Email wajib diisi"
- Form submission blocked
- Clear error indicators

---

## SECTION 2: TENANT MANAGEMENT TESTING

### Scenario 2.1 - View Tenant Details
**Objective**: Melihat detail tenant tertentu

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Tenant Management
3. Pilih tenant dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap tenant (nama, email, tipe, status, dokumen, dsb)

**Expected Result**:
- Detail tenant tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/tenants/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "tenant_id": 1,
    "name": "Tenant Test",
    "email": "tenant@rusunawa.com",
    "type": "mahasiswa",
    ...
  }
}
```

### Scenario 2.2 - Update Tenant Information
**Objective**: Test tenant data modification

**Steps**:
1. Pilih tenant dari daftar
2. Klik "Edit" button
3. Ubah data tenant:
   - Nama: "Nama Baru"
   - Email: "emailbaru@rusunawa.com"
   - Tipe: "non_mahasiswa"
4. Simpan perubahan
5. Verifikasi pembaruan di daftar

**API Testing**:
```bash
curl -X PUT http://localhost:8001/v1/tenants/1 \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Nama Baru",
    "email": "emailbaru@rusunawa.com",
    "type": "non_mahasiswa"
  }'
```

**Expected Result**:
- Update successful
- Changes reflected immediately
- Audit log created

### Scenario 2.3 - Delete Tenant
**Objective**: Test tenant deletion with confirmation

**Steps**:
1. Pilih tenant untuk dihapus
2. Klik "Delete" button
3. Konfirmasi penghapusan di popup
4. Verifikasi tenant dihapus dari daftar

**Expected Result**:
- Konfirmasi dialog muncul
- Tenant soft-deleted (not hard delete)
- Tenant marked as inactive

---

## SECTION 3: ROOM MANAGEMENT TESTING

### Scenario 3.1 - View Room Details
**Objective**: Melihat detail kamar tertentu

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Room Management
3. Pilih kamar dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap kamar (nama, klasifikasi, kapasitas, deskripsi, amenities, gambar, dsb)

**Expected Result**:
- Detail kamar tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/rooms/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "room_id": 1,
    "name": "Kamar A101",
    "classification": "perempuan",
    ...
  }
}
```

### Scenario 3.2 - Create Room with Amenities
**Objective**: Test complete room creation process

**Steps**:
1. Navigate to Room Management
2. Click "Create Room"
3. Fill room details:
   - Name: "Kamar C201"
   - Classification: "perempuan"
   - Capacity: 2
   - Description: "Kamar bersih dengan AC"
4. Add amenities:
   - WiFi: "High speed internet"
   - AC: "Air conditioning 1 PK"
   - Lemari: "Built-in wardrobe"
5. Upload room images (multiple)
6. Set primary image
7. Save room

**API Testing**:
```bash
# Create room
curl -X POST http://localhost:8001/v1/rooms \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Kamar C201",
    "classification": "perempuan",
    "capacity": 2,
    "description": "Kamar bersih dengan AC"
  }'

# Add amenities
curl -X POST http://localhost:8001/v1/rooms/1/amenities \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "amenities": [
      {"name": "WiFi", "description": "High speed internet"},
      {"name": "AC", "description": "Air conditioning 1 PK"}
    ]
  }'
```

**Expected Result**:
- Room created successfully
- Amenities attached to room
- Images uploaded and displayed
- Primary image set correctly

### Scenario 3.3 - Update Room Information
**Objective**: Test room data modification

**Steps**:
1. Pilih kamar dari daftar
2. Klik "Edit" button
3. Ubah data kamar:
   - Name: "Kamar A102"
   - Classification: "laki_laki"
   - Capacity: 3
4. Simpan perubahan
5. Verifikasi pembaruan di daftar

**API Testing**:
```bash
curl -X PUT http://localhost:8001/v1/rooms/1 \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Kamar A102",
    "classification": "laki_laki",
    "capacity": 3
  }'
```

**Expected Result**:
- Update successful
- Changes reflected immediately
- Audit log created

### Scenario 3.4 - Delete Room
**Objective**: Test room deletion with confirmation

**Steps**:
1. Pilih kamar untuk dihapus
2. Klik "Delete" button
3. Konfirmasi penghapusan di popup
4. Verifikasi kamar dihapus dari daftar

**Expected Result**:
- Konfirmasi dialog muncul
- Kamar soft-deleted (not hard delete)
- Kamar marked as inactive

### Scenario 3.5 - Room Image Management
**Objective**: Test room image upload and management

**Steps**:
1. Select existing room
2. Upload multiple images (JPG, PNG)
3. Test image preview
4. Set different primary images
5. Delete some images
6. Test thumbnail generation

**Expected Result**:
- Images uploaded successfully
- Thumbnails generated automatically
- Primary image changes reflected
- Deleted images removed from display

---

## SECTION 4: BOOKING MANAGEMENT TESTING

### Scenario 4.1 - View Booking Details
**Objective**: Melihat detail booking tertentu

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Booking Management
3. Pilih booking dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap booking (tenant, kamar, tanggal, status, payment, dsb)

**Expected Result**:
- Detail booking tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/bookings/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "booking_id": 1,
    "tenant": {...},
    "room": {...},
    ...
  }
}
```

### Scenario 4.2 - Booking Approval Workflow
**Objective**: Test complete booking approval process

**Steps**:
1. Login as wakil_direktorat
2. Navigate to Booking Management
3. Filter bookings by status: "pending"
4. Select a booking to review
5. View booking details:
   - Tenant information
   - Room details
   - Booking dates
   - Payment status
6. Add approval notes
7. Approve booking
8. Verify status change
9. Check notification sent

**API Testing**:
```bash
# Get pending bookings
curl -X GET "http://localhost:8001/v1/bookings?status=pending" \
  -H "Authorization: Bearer {wakil_direktorat_token}"

# Get booking details
curl -X GET http://localhost:8001/v1/bookings/1 \
  -H "Authorization: Bearer {wakil_direktorat_token}"

# Approve booking
curl -X POST http://localhost:8001/v1/bookings/1/approve \
  -H "Authorization: Bearer {wakil_direktorat_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "notes": "Dokumen lengkap, booking disetujui"
  }'
```

**Expected Result**:
- Booking status changed to "approved"
- Approval recorded with timestamp
- Notification sent to tenant
- Audit trail created

### Scenario 4.3 - Booking Rejection
**Objective**: Test booking rejection process

**Steps**:
1. Select pending booking
2. Click "Reject" button
3. Enter rejection reason:
   - "Dokumen tidak lengkap"
4. Submit rejection
5. Verify status and notification

**Expected Result**:
- Booking status changed to "rejected"
- Rejection reason stored
- Tenant notified with reason
- Room becomes available again

---

## SECTION 5: PAYMENT MANAGEMENT TESTING

### Scenario 5.1 - View Payment Details
**Objective**: Melihat detail pembayaran tertentu

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Payment Management
3. Pilih pembayaran dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap pembayaran (booking, amount, status, metode, bukti, dsb)

**Expected Result**:
- Detail pembayaran tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/payments/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "payment_id": 1,
    "booking_id": 1,
    ...
  }
}
```

### Scenario 5.2 - Payment Verification
**Objective**: Test payment proof verification

**Steps**:
1. Navigate to Payment Management
2. View pending payments
3. Check payment proof image
4. Verify payment details:
   - Amount matches booking
   - Date is valid
   - Bank details correct
5. Approve or reject payment
6. Add verification notes

**API Testing**:
```bash
# Get payment proofs
curl -X GET "http://localhost:8001/v1/payments?status=pending" \
  -H "Authorization: Bearer {admin_token}"

# Verify payment
curl -X PUT http://localhost:8001/v1/payments/1 \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "verified",
    "verification_notes": "Transfer confirmed"
  }'
```

**Expected Result**:
- Payment status updated
- Booking payment_status synced
- Verification logged
- Tenant notified

---

## SECTION 6: DOCUMENT MANAGEMENT TESTING

### Scenario 6.1 - View Document Details
**Objective**: Melihat detail dokumen tenant

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Document Management
3. Pilih dokumen dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap dokumen (jenis, status, file, dsb)

**Expected Result**:
- Detail dokumen tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/documents/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "doc_id": 1,
    "tenant_id": 1,
    ...
  }
}
```

### Scenario 6.2 - Document Review Process
**Objective**: Test document approval workflow

**Steps**:
1. Navigate to Document Management
2. Filter by status: "pending"
3. Select document to review
4. View document image (zoom, rotate if needed)
5. Check document details:
   - Document type (KTP/Surat Perjanjian)
   - Upload date
   - Tenant information
6. Make approval decision
7. Add review notes
8. Submit review

**API Testing**:
```bash
# Get pending documents
curl -X GET "http://localhost:8001/v1/documents/pending" \
  -H "Authorization: Bearer {admin_token}"

# Get document image
curl -X GET http://localhost:8001/v1/documents/1/image \
  -H "Authorization: Bearer {admin_token}"

# Approve document
curl -X POST http://localhost:8001/v1/documents/1/review \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "approved",
    "notes": "Dokumen jelas dan lengkap"
  }'
```

**Expected Result**:
- Document image displays clearly
- Review submitted successfully
- Document status updated
- Tenant notified of result

### Scenario 6.3 - Batch Document Approval
**Objective**: Test bulk approval functionality

**Steps**:
1. Select multiple pending documents
2. Click "Batch Approve" button
3. Add batch approval notes
4. Confirm batch operation
5. Verify all documents approved

**API Testing**:
```bash
curl -X POST http://localhost:8001/v1/documents/batch-approve \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "document_ids": [1, 2, 3, 4],
    "notes": "Batch approval - semua dokumen valid"
  }'
```

**Expected Result**:
- All selected documents approved
- Same notes applied to all
- Bulk notification sent
- Operation completed atomically

### Scenario 6.4 - Document Image Quality Check
**Objective**: Test image display and quality

**Steps**:
1. Upload test documents with different:
   - File sizes (small, medium, large)
   - Formats (JPG, PNG, PDF)
   - Quality levels
2. Test image display
3. Test thumbnail generation
4. Test zoom functionality

**Expected Result**:
- All formats supported
- Thumbnails generated properly
- Zoom works smoothly
- Large files handled correctly

---

## SECTION 7: ISSUE MANAGEMENT TESTING

### Scenario 7.1 - View Issue Details
**Objective**: Melihat detail issue tertentu

**Steps**:
1. Login sebagai admin/wakil_direktorat/super_admin
2. Navigasi ke Issue Management
3. Pilih issue dari daftar
4. Klik "View Details"
5. Lihat informasi lengkap issue (judul, deskripsi, status, lampiran, komentar, dsb)

**Expected Result**:
- Detail issue tampil lengkap
- Data sesuai database

**API Testing**:
```bash
curl -X GET http://localhost:8001/v1/issues/1 \
  -H "Authorization: Bearer {admin_token}"
```

**Expected Response**:
```json
{
  "status": "success",
  "data": {
    "issue_id": 1,
    "title": "Kerusakan AC",
    ...
  }
}
```

### Scenario 7.2 - Issue Resolution Workflow
**Objective**: Test complete issue handling

**Steps**:
1. View reported issues
2. Check issue details and attachments
3. Update issue status to "in_progress"
4. Add resolution notes
5. Close issue as "resolved"
6. Verify tenant notification

**API Testing**:
```bash
# Get all issues
curl -X GET http://localhost:8001/v1/issues \
  -H "Authorization: Bearer {admin_token}"

# Update issue status
curl -X PUT http://localhost:8001/v1/issues/1/status \
  -H "Authorization: Bearer {admin_token}" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "resolved",
    "resolution_notes": "Masalah AC sudah diperbaiki"
  }'
```

**Expected Result**:
- Issue status updated correctly
- Resolution notes stored
- Timeline updated
- Tenant notified of resolution

---

## SECTION 8: INTEGRATION TESTING

### Scenario 8.1 - End-to-End Booking Flow
**Objective**: Test complete booking lifecycle

**Steps**:
1. **Tenant submits booking** (simulate)
2. **Admin reviews booking details**
3. **Admin checks tenant documents**
4. **Wakil Direktorat approves booking**
5. **Tenant uploads payment proof**
6. **Admin verifies payment**
7. **System updates all statuses**
8. **Notifications sent at each stage**

**Expected Result**:
- Complete flow works seamlessly
- All statuses sync correctly
- Notifications sent appropriately
- Data integrity maintained

### Scenario 8.2 - Error Recovery Testing
**Objective**: Test system recovery from errors

**Steps**:
1. Simulate database connection failure
2. Test API timeout scenarios
3. Test partial data updates
4. Verify rollback mechanisms
5. Check error logging

**Expected Result**:
- Graceful error handling
- Proper error messages
- Data consistency maintained
- System recovers automatically

---

## PERFORMANCE TESTING

### Load Testing Scenarios
1. **Concurrent Users**: 50 admins accessing system
2. **Bulk Operations**: Batch approve 100 documents
3. **Image Loading**: Multiple large images loading
4. **Database Queries**: Complex filtering and search

**Performance Criteria**:
- Response time < 2 seconds for normal operations
- Response time < 5 seconds for complex queries
- System stable under concurrent load
- No memory leaks during extended use

---

## SECURITY TESTING

### Security Scenarios
1. **JWT Token Validation**: Expired/invalid tokens
2. **SQL Injection**: Malicious input testing
3. **File Upload Security**: Malicious file uploads
4. **Role Bypass Attempts**: Privilege escalation tests
5. **CSRF Protection**: Cross-site request forgery

**Security Criteria**:
- All endpoints protected by authentication
- Role-based access strictly enforced
- Input validation prevents injection
- File uploads sanitized and validated
- Audit logs capture all actions

---

## REPORTING & DOCUMENTATION

### Test Results Documentation
1. **Test Execution Report**: Pass/Fail for each scenario
2. **Bug Report**: Issues found with severity levels
3. **Performance Report**: Response times and system metrics
4. **UAT Survey Results**: User feedback analysis
5. **Recommendations**: Priority fixes and improvements

### Success Criteria
- **Functional Testing**: 95% pass rate
- **UAT Satisfaction**: Average score ≥ 4.0/5.0
- **Performance**: All criteria met
- **Security**: No critical vulnerabilities
- **Usability**: Positive user feedback

---

**Note**: Setiap skenario harus didokumentasikan dengan screenshot, log files, dan hasil testing untuk keperluan skripsi. Gunakan kombinasi manual testing dan API testing untuk coverage yang komprehensif.

Honey, dokumentasi ini memberikan langkah-langkah detail untuk melakukan testing yang komprehensif dari perspektif admin. Semua skenario sudah disesuaikan dengan backend yang ada di localhost:8001/v1 dan role-based system yang sudah implemented! 🎯
