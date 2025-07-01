# HASIL TESTING - ADMIN/USER POV
## Template Dokumentasi untuk Skripsi

### OVERVIEW
Template ini digunakan untuk mendokumentasikan hasil Black Box Testing dan UAT untuk sistem manajemen rusunawa dari perspektif Admin/User. Template ini sesuai dengan standar dokumentasi skripsi.

---

## 1. EXECUTIVE SUMMARY

### Test Overview
| Aspek | Detail |
|-------|--------|
| **Tipe Testing** | Black Box Testing & User Acceptance Testing (UAT) |
| **Scope** | Admin/User POV (tidak termasuk tenant functionality) |
| **Periode Testing** | [Tanggal mulai] - [Tanggal selesai] |
| **Environment** | localhost:8001/v1 (Development) |
| **Total Test Cases** | 78 test cases |
| **Total Responden UAT** | [Jumlah] responden |

### Test Results Summary
| Kategori | Total Cases | Passed | Failed | Blocked | Pass Rate |
|----------|-------------|---------|---------|---------|-----------|
| Authentication | 12 | | | | % |
| User Management | 10 | | | | % |
| Room Management | 16 | | | | % |
| Booking Management | 9 | | | | % |
| Document Management | 9 | | | | % |
| Payment Management | 4 | | | | % |
| Issue Management | 5 | | | | % |
| Notification | 5 | | | | % |
| Integration | 3 | | | | % |
| Error Handling | 5 | | | | % |
| **TOTAL** | **78** | | | | **%** |

---

## 2. DETAILED TEST RESULTS

### 2.1 AUTHENTICATION & AUTHORIZATION

#### Test Results Matrix
| Test ID | Skenario | Input Data | Expected Result | Actual Result | Status | Notes |
|---------|----------|------------|-----------------|---------------|---------|--------|
| AUTH_001 | Login valid admin | email: admin@rusunawa.com<br>password: admin123 | Login berhasil, redirect dashboard, JWT valid | [Hasil aktual] | ✅/❌ | [Catatan] |
| AUTH_002 | Login email tidak exist | email: notexist@test.com<br>password: test123 | Error "Email tidak terdaftar" | [Hasil aktual] | ✅/❌ | [Catatan] |
| AUTH_003 | Login password salah | email: admin@rusunawa.com<br>password: wrongpass | Error "Password salah" | [Hasil aktual] | ✅/❌ | [Catatan] |
| AUTH_004 | Login email kosong | email: ""<br>password: admin123 | Error validation "Email wajib diisi" | [Hasil aktual] | ✅/❌ | [Catatan] |
| AUTH_005 | Login password kosong | email: admin@rusunawa.com<br>password: "" | Error validation "Password wajib diisi" | [Hasil aktual] | ✅/❌ | [Catatan] |
| AUTH_006 | Login email invalid format | email: "invalid-email"<br>password: admin123 | Error validation "Format email tidak valid" | [Hasil aktual] | ✅/❌ | [Catatan] |

#### RBAC Testing Results
| Test ID | Role | Action | Endpoint | Expected | Actual | Status | Notes |
|---------|------|--------|----------|----------|---------|---------|--------|
| RBAC_001 | admin | Access dashboard | GET /v1/dashboard | ✅ Allowed | [Hasil] | ✅/❌ | [Catatan] |
| RBAC_002 | admin | Approve booking | POST /v1/bookings/1/approve | ❌ Forbidden | [Hasil] | ✅/❌ | [Catatan] |
| RBAC_003 | wakil_direktorat | Approve booking | POST /v1/bookings/1/approve | ✅ Success | [Hasil] | ✅/❌ | [Catatan] |
| RBAC_004 | super_admin | All endpoints | All protected endpoints | ✅ Full access | [Hasil] | ✅/❌ | [Catatan] |
| RBAC_005 | any | Expired token | Any endpoint | ❌ 401 Unauthorized | [Hasil] | ✅/❌ | [Catatan] |

### 2.2 USER MANAGEMENT

#### User CRUD Operations
| Test ID | Operation | Input Data | Expected Result | Actual Result | Status | Response Time |
|---------|-----------|------------|-----------------|---------------|---------|---------------|
| USER_001 | Create User | name: "John Doe"<br>email: "john@test.com"<br>role: "admin" | User created, return user_id | [Hasil] | ✅/❌ | [ms] |
| USER_002 | Create Duplicate | email: existing_email | Error "Email sudah terdaftar" | [Hasil] | ✅/❌ | [ms] |
| USER_003 | Get User | user_id: 1 | Return user data | [Hasil] | ✅/❌ | [ms] |
| USER_004 | Get Non-exist | user_id: 99999 | Error "User tidak ditemukan" | [Hasil] | ✅/❌ | [ms] |
| USER_005 | Update User | name: "Updated"<br>role: "wakil_direktorat" | User updated successfully | [Hasil] | ✅/❌ | [ms] |
| USER_006 | Delete User | user_id: 5 | User soft deleted | [Hasil] | ✅/❌ | [ms] |
| USER_007 | List Users | - | Return paginated list | [Hasil] | ✅/❌ | [ms] |

#### Input Validation Results
| Test ID | Field | Invalid Input | Expected Error | Actual Error | Status |
|---------|-------|---------------|----------------|---------------|---------|
| USER_VAL_001 | name | "" (empty) | "Nama wajib diisi" | [Hasil] | ✅/❌ |
| USER_VAL_002 | email | "invalid-email" | "Format email tidak valid" | [Hasil] | ✅/❌ |
| USER_VAL_003 | role | "invalid_role" | "Role tidak valid" | [Hasil] | ✅/❌ |

### 2.3 ROOM MANAGEMENT

#### Room Operations
| Test ID | Operation | Input Data | Expected Result | Actual Result | Status | Notes |
|---------|-----------|------------|-----------------|---------------|---------|--------|
| ROOM_001 | Create Room | name: "Kamar A101"<br>classification: "perempuan"<br>capacity: 2 | Room created successfully | [Hasil] | ✅/❌ | [Catatan] |
| ROOM_002 | Duplicate Name | name: existing_name | Error "Nama ruangan sudah ada" | [Hasil] | ✅/❌ | [Catatan] |
| ROOM_003 | Get Room | room_id: 1 | Return room with amenities | [Hasil] | ✅/❌ | [Catatan] |
| ROOM_004 | Update Room | name: "Updated"<br>capacity: 4 | Room updated successfully | [Hasil] | ✅/❌ | [Catatan] |
| ROOM_005 | Delete Room | room_id: 5 | Room deleted successfully | [Hasil] | ✅/❌ | [Catatan] |

#### Dynamic Rate Testing
| Test ID | Tenant Type | Classification | Rental Type | Expected Rate | Actual Rate | Status |
|---------|-------------|----------------|-------------|---------------|-------------|---------|
| RATE_001 | mahasiswa | laki_laki | bulanan | Rp 300,000 | [Hasil] | ✅/❌ |
| RATE_002 | mahasiswa | perempuan | bulanan | Rp 350,000 | [Hasil] | ✅/❌ |
| RATE_003 | non_mahasiswa | laki_laki | bulanan | Rp 500,000 | [Hasil] | ✅/❌ |
| RATE_004 | non_mahasiswa | perempuan | harian | Rp 150,000 | [Hasil] | ✅/❌ |
| RATE_005 | any | VIP | harian | Rp 150,000 | [Hasil] | ✅/❌ |
| RATE_006 | any | ruang_rapat | harian | Rp 500,000 | [Hasil] | ✅/❌ |

#### Image Management
| Test ID | Operation | File Type | File Size | Expected Result | Actual Result | Status |
|---------|-----------|-----------|-----------|-----------------|---------------|---------|
| IMG_001 | Upload JPG | .jpg | 2MB | Upload success | [Hasil] | ✅/❌ |
| IMG_002 | Upload PNG | .png | 1.5MB | Upload success | [Hasil] | ✅/❌ |
| IMG_003 | Set Primary | image_id: 1 | Primary set | [Hasil] | ✅/❌ |
| IMG_004 | Invalid Format | .txt | 1KB | Error "Format tidak didukung" | [Hasil] | ✅/❌ |
| IMG_005 | Too Large | .jpg | 15MB | Error "File terlalu besar" | [Hasil] | ✅/❌ |

### 2.4 BOOKING MANAGEMENT

#### Booking Operations
| Test ID | Operation | User Role | Expected Result | Actual Result | Status | Notes |
|---------|-----------|-----------|-----------------|---------------|---------|--------|
| BOOK_001 | View Bookings | admin | List with pagination | [Hasil] | ✅/❌ | [Catatan] |
| BOOK_002 | Get Details | admin | Complete booking info | [Hasil] | ✅/❌ | [Catatan] |
| BOOK_003 | Update Status | admin | Status updated | [Hasil] | ✅/❌ | [Catatan] |
| BOOK_004 | Approve | wakil_direktorat | Booking approved | [Hasil] | ✅/❌ | [Catatan] |
| BOOK_005 | Approve (Admin) | admin | Error "Insufficient permissions" | [Hasil] | ✅/❌ | [Catatan] |

#### Payment Status Sync
| Test ID | Payment Status | Expected Booking Status | Actual Booking Status | Sync Status | Notes |
|---------|----------------|-------------------------|----------------------|-------------|--------|
| SYNC_001 | pending | pending | [Hasil] | ✅/❌ | [Catatan] |
| SYNC_002 | verified | approved | [Hasil] | ✅/❌ | [Catatan] |
| SYNC_003 | failed | pending | [Hasil] | ✅/❌ | [Catatan] |
| SYNC_004 | refunded | cancelled | [Hasil] | ✅/❌ | [Catatan] |

### 2.5 DOCUMENT MANAGEMENT

#### Document Review
| Test ID | Operation | Document Type | Expected Result | Actual Result | Status | Notes |
|---------|-----------|---------------|-----------------|---------------|---------|--------|
| DOC_001 | Get Pending | - | List pending docs | [Hasil] | ✅/❌ | [Catatan] |
| DOC_002 | Approve Doc | KTP | Document approved | [Hasil] | ✅/❌ | [Catatan] |
| DOC_003 | Reject Doc | Surat Perjanjian | Document rejected | [Hasil] | ✅/❌ | [Catatan] |
| DOC_004 | Get Image | - | Image displayed | [Hasil] | ✅/❌ | [Catatan] |
| DOC_005 | Batch Approve | Multiple | All approved | [Hasil] | ✅/❌ | [Catatan] |

### 2.6 PAYMENT MANAGEMENT

#### Payment Verification
| Test ID | Operation | Amount | Expected Result | Actual Result | Status | Notes |
|---------|-----------|--------|-----------------|---------------|---------|--------|
| PAY_001 | View Proofs | - | List payment proofs | [Hasil] | ✅/❌ | [Catatan] |
| PAY_002 | Verify Payment | Rp 300,000 | Payment verified | [Hasil] | ✅/❌ | [Catatan] |
| PAY_003 | Reject Payment | Invalid proof | Payment rejected | [Hasil] | ✅/❌ | [Catatan] |

### 2.7 ISSUE MANAGEMENT

#### Issue Operations
| Test ID | Operation | Issue Status | Expected Result | Actual Result | Status | Notes |
|---------|-----------|--------------|-----------------|---------------|---------|--------|
| ISS_001 | View Issues | - | List all issues | [Hasil] | ✅/❌ | [Catatan] |
| ISS_002 | Update Status | in_progress | Status updated | [Hasil] | ✅/❌ | [Catatan] |
| ISS_003 | Resolve Issue | resolved | Issue resolved | [Hasil] | ✅/❌ | [Catatan] |

---

## 3. USER ACCEPTANCE TESTING (UAT) RESULTS

### 3.1 Responden Profile
| Kriteria | Detail |
|----------|--------|
| **Total Responden** | [Jumlah] orang |
| **Admin** | [Jumlah] orang |
| **Wakil Direktorat** | [Jumlah] orang |
| **Super Admin** | [Jumlah] orang |
| **Response Rate** | [Persentase]% |

### 3.2 UAT Scoring Results

#### Overall System Evaluation
| Aspek | Average Score (1-5) | Interpretation |
|-------|-------------------|----------------|
| **Overall Usability** | [Score] | [Excellent/Good/Fair/Poor] |
| **System Stability** | [Score] | [Very Stable/Stable/Acceptable/Unstable] |
| **Performance** | [Score] | [Very Fast/Fast/Acceptable/Slow] |
| **User Experience** | [Score] | [Excellent/Good/Fair/Poor] |
| **Feature Completeness** | [Score] | [Complete/Mostly Complete/Adequate/Incomplete] |
| **Recommendation Score** | [Score] | [Definitely Yes/Probably Yes/Maybe/Probably No] |

#### Module-wise Satisfaction
| Module | Ease of Use (1-5) | Feature Quality (1-5) | Overall Satisfaction (1-5) |
|--------|-------------------|----------------------|---------------------------|
| **Authentication** | [Score] | [Score] | [Score] |
| **Dashboard** | [Score] | [Score] | [Score] |
| **User Management** | [Score] | [Score] | [Score] |
| **Room Management** | [Score] | [Score] | [Score] |
| **Booking Management** | [Score] | [Score] | [Score] |
| **Document Management** | [Score] | [Score] | [Score] |
| **Payment Management** | [Score] | [Score] | [Score] |
| **Issue Management** | [Score] | [Score] | [Score] |
| **Notifications** | [Score] | [Score] | [Score] |

### 3.3 Qualitative Feedback Analysis

#### Most Liked Features
1. [Feature 1] - [Jumlah] responden menyebutkan
2. [Feature 2] - [Jumlah] responden menyebutkan
3. [Feature 3] - [Jumlah] responden menyebutkan

#### Most Disliked Features
1. [Feature 1] - [Jumlah] responden menyebutkan
2. [Feature 2] - [Jumlah] responden menyebutkan
3. [Feature 3] - [Jumlah] responden menyebutkan

#### Missing Features Requests
1. [Feature Request 1] - [Jumlah] responden
2. [Feature Request 2] - [Jumlah] responden
3. [Feature Request 3] - [Jumlah] responden

#### Common Issues Reported
1. [Issue 1] - [Frequency] - [Severity Level]
2. [Issue 2] - [Frequency] - [Severity Level]
3. [Issue 3] - [Frequency] - [Severity Level]

---

## 4. PERFORMANCE TESTING RESULTS

### 4.1 Response Time Analysis
| Operation | Average (ms) | Min (ms) | Max (ms) | Target (ms) | Status |
|-----------|--------------|----------|----------|-------------|---------|
| **Login** | [Time] | [Time] | [Time] | < 2000 | ✅/❌ |
| **Dashboard Load** | [Time] | [Time] | [Time] | < 3000 | ✅/❌ |
| **Room List** | [Time] | [Time] | [Time] | < 2000 | ✅/❌ |
| **Booking Approval** | [Time] | [Time] | [Time] | < 5000 | ✅/❌ |
| **Document Review** | [Time] | [Time] | [Time] | < 3000 | ✅/❌ |
| **Image Upload** | [Time] | [Time] | [Time] | < 10000 | ✅/❌ |

### 4.2 Concurrent User Testing
| Concurrent Users | Success Rate | Average Response Time | Error Rate | Status |
|-----------------|--------------|---------------------|-------------|---------|
| **10 users** | [Percentage]% | [Time] ms | [Percentage]% | ✅/❌ |
| **25 users** | [Percentage]% | [Time] ms | [Percentage]% | ✅/❌ |
| **50 users** | [Percentage]% | [Time] ms | [Percentage]% | ✅/❌ |

---

## 5. SECURITY TESTING RESULTS

### 5.1 Authentication Security
| Test | Result | Status | Notes |
|------|--------|---------|--------|
| **JWT Token Validation** | [Result] | ✅/❌ | [Notes] |
| **Token Expiration** | [Result] | ✅/❌ | [Notes] |
| **Role-based Access** | [Result] | ✅/❌ | [Notes] |
| **Password Hashing** | [Result] | ✅/❌ | [Notes] |

### 5.2 Input Security
| Test | Attack Type | Result | Status | Notes |
|------|-------------|--------|---------|--------|
| **SQL Injection** | Various payloads | [Result] | ✅/❌ | [Notes] |
| **XSS Prevention** | Script injections | [Result] | ✅/❌ | [Notes] |
| **File Upload Security** | Malicious files | [Result] | ✅/❌ | [Notes] |

---

## 6. BUG REPORT

### 6.1 Critical Bugs (Priority 1)
| Bug ID | Module | Description | Severity | Status | Assigned To |
|--------|--------|-------------|----------|---------|-------------|
| BUG_001 | [Module] | [Description] | Critical | [Status] | [Developer] |
| BUG_002 | [Module] | [Description] | Critical | [Status] | [Developer] |

### 6.2 High Priority Bugs (Priority 2)
| Bug ID | Module | Description | Severity | Status | Assigned To |
|--------|--------|-------------|----------|---------|-------------|
| BUG_003 | [Module] | [Description] | High | [Status] | [Developer] |
| BUG_004 | [Module] | [Description] | High | [Status] | [Developer] |

### 6.3 Medium Priority Bugs (Priority 3)
| Bug ID | Module | Description | Severity | Status | Assigned To |
|--------|--------|-------------|----------|---------|-------------|
| BUG_005 | [Module] | [Description] | Medium | [Status] | [Developer] |
| BUG_006 | [Module] | [Description] | Medium | [Status] | [Developer] |

### 6.4 Low Priority Issues (Priority 4)
| Bug ID | Module | Description | Severity | Status | Assigned To |
|--------|--------|-------------|----------|---------|-------------|
| BUG_007 | [Module] | [Description] | Low | [Status] | [Developer] |
| BUG_008 | [Module] | [Description] | Low | [Status] | [Developer] |

---

## 7. RECOMMENDATIONS

### 7.1 Immediate Actions Required (Priority 1)
1. **[Recommendation 1]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

2. **[Recommendation 2]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

### 7.2 Short-term Improvements (Priority 2)
1. **[Recommendation 1]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

2. **[Recommendation 2]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

### 7.3 Long-term Enhancements (Priority 3)
1. **[Recommendation 1]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

2. **[Recommendation 2]**
   - Description: [Detail]
   - Impact: [Impact]
   - Timeline: [Timeline]

---

## 8. CONCLUSION

### 8.1 Test Objectives Achievement
| Objective | Target | Achieved | Status |
|-----------|--------|----------|---------|
| **Functional Testing Pass Rate** | ≥ 95% | [Actual]% | ✅/❌ |
| **UAT Satisfaction Score** | ≥ 4.0/5.0 | [Actual]/5.0 | ✅/❌ |
| **Performance Criteria** | All met | [Status] | ✅/❌ |
| **Security Vulnerabilities** | 0 Critical | [Actual] Critical | ✅/❌ |
| **User Recommendation** | ≥ 4.0/5.0 | [Actual]/5.0 | ✅/❌ |

### 8.2 Overall Assessment
**System Readiness**: [Ready/Needs Minor Fixes/Needs Major Fixes/Not Ready]

**Summary**: 
[Ringkasan keseluruhan hasil testing, mencakup kelebihan sistem, area yang perlu diperbaiki, dan rekomendasi untuk deployment]

### 8.3 Next Steps
1. **Immediate**: [Action items dengan timeline]
2. **Short-term**: [Action items dengan timeline]
3. **Long-term**: [Action items dengan timeline]

---

## 9. APPENDICES

### Appendix A: Test Environment Details
- **Server**: localhost:8001/v1
- **Database**: PostgreSQL 13+
- **Browser**: Chrome 120+, Firefox 119+
- **OS**: Windows 10/11
- **Testing Tools**: Postman, Browser DevTools

### Appendix B: Test Data Used
- **Users**: [List of test users]
- **Rooms**: [List of test rooms]
- **Bookings**: [List of test bookings]
- **Documents**: [List of test documents]

### Appendix C: Screenshots
- [Include relevant screenshots of key test scenarios]
- [Error messages]
- [Success confirmations]
- [UI/UX examples]

### Appendix D: API Response Samples
- [Include sample API responses for key endpoints]
- [Error response examples]
- [Success response examples]

### Appendix E: UAT Survey Responses
- [Raw survey data]
- [Individual feedback comments]
- [Statistical analysis]

---

**Document Information:**
- **Author**: [Nama Mahasiswa]
- **Date**: [Tanggal]
- **Version**: 1.0
- **Reviewed By**: [Pembimbing]
- **Approved By**: [Pembimbing]

---

**Note**: Template ini dirancang untuk dokumentasi skripsi yang komprehensif. Semua bagian harus diisi dengan data hasil testing aktual. Gunakan screenshot, grafik, dan visualisasi data untuk mendukung analisis babe! 📊✨
