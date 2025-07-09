# 🚨 Blackbox Testing - Issue Reporting System

## 📋 Test Overview

Testing comprehensive untuk sistem pelaporan masalah (issue reporting) penyewa, termasuk kategori masalah, upload bukti foto, tracking status, dan komunikasi dengan admin.

---

## 📝 ISSUE CREATION & SUBMISSION

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-ISSUE-001 | Pelaporan masalah dasar dengan data lengkap | 1. Navigate to `/tenant/issues/report`<br>2. Fill issue report form completely<br>3. Upload foto bukti (JPG, 2MB)<br>4. Submit report<br>5. Verify ticket creation | **Issue Data:**<br>- Kategori: "Fasilitas Kamar"<br>- Subjek: "AC tidak dingin"<br>- Deskripsi: "AC di kamar saya sudah 3 hari tidak dingin, sudah dicoba bersihkan filter tetapi masih sama"<br>- Prioritas: "Menengah"<br>- Lokasi: "Kamar 201, Lantai 2"<br>- Foto: JPG, 2MB | ✅ Issue report created successfully<br>✅ Ticket ID generated (format: ISS-YYYYMMDD-XXXXX)<br>✅ Initial status set to "open"<br>✅ Success notification shown<br>✅ Confirmation email sent<br>✅ Admin notification triggered | ✅ |
| TC-ISSUE-002-1 | Pemilihan kategori Fasilitas Kamar | 1. Navigate to issue reporting form<br>2. Select "Fasilitas Kamar" category<br>3. Verify subcategory options<br>4. Check priority level constraints<br>5. Test SLA calculation | **Category Data:**<br>- Category: "Fasilitas Kamar"<br>- Subcategories: AC, TV, WiFi, Air, Listrik<br>- Priority Levels: Rendah, Menengah, Tinggi<br>- SLA: 24-72 jam | ✅ Category selection works<br>✅ Subcategories filter correctly<br>✅ Priority levels appropriate for category<br>✅ SLA estimates displayed correctly | ✅ |
| TC-ISSUE-002-2 | Pemilihan kategori Keamanan | 1. Navigate to issue reporting form<br>2. Select "Keamanan" category<br>3. Verify subcategory options<br>4. Check priority level constraints<br>5. Test SLA calculation | **Category Data:**<br>- Category: "Keamanan"<br>- Subcategories: Kunci, CCTV, Pencahayaan<br>- Priority Levels: Menengah, Tinggi, Darurat<br>- SLA: 1-24 jam | ✅ Category selection works<br>✅ Subcategories appropriate for security<br>✅ Higher priority levels available<br>✅ Faster SLA for security issues | ✅ |
| TC-ISSUE-002-3 | Pemilihan kategori Administrasi | 1. Navigate to issue reporting form<br>2. Select "Administrasi" category<br>3. Verify subcategory options<br>4. Check priority level constraints<br>5. Test SLA calculation | **Category Data:**<br>- Category: "Administrasi"<br>- Subcategories: Dokumen, Kontrak, Perpanjangan<br>- Priority Levels: Rendah, Menengah<br>- SLA: 48-120 jam | ✅ Category selection works<br>✅ Administrative subcategories shown<br>✅ Lower priority levels appropriate<br>✅ Longer SLA for admin issues | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-ISSUE-003-1 | Validasi kategori wajib dipilih | 1. Navigate to issue reporting form<br>2. Leave category field unselected<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Kategori: Not selected<br>- Expected: Required field error | ❌ Error: "Kategori wajib dipilih"<br>❌ Form submission blocked<br>✅ Clear error message shown | ✅ |
| TC-ISSUE-003-2 | Validasi subjek kosong | 1. Navigate to issue reporting form<br>2. Leave subject field empty<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Subjek: "" (empty)<br>- Expected: Required field error | ❌ Error: "Subjek wajib diisi"<br>❌ Form submission blocked<br>✅ Field highlighting applied | ✅ |
| TC-ISSUE-003-3 | Validasi subjek terlalu pendek | 1. Navigate to issue reporting form<br>2. Enter subject < 5 characters<br>3. Try to submit form<br>4. Verify length validation | **Validation Data:**<br>- Subjek: "A" (1 character)<br>- Expected: Minimum length error | ❌ Error: "Subjek minimal 5 karakter"<br>❌ Form submission blocked<br>✅ Character count indicator | ✅ |
| TC-ISSUE-003-4 | Validasi subjek terlalu panjang | 1. Navigate to issue reporting form<br>2. Enter subject > 150 characters<br>3. Try to submit form<br>4. Verify length validation | **Validation Data:**<br>- Subjek: 151+ characters<br>- Expected: Maximum length error | ❌ Error: "Subjek maksimal 150 karakter"<br>❌ Form submission blocked<br>✅ Character limit enforced | ✅ |
| TC-ISSUE-003-5 | Validasi deskripsi kosong | 1. Navigate to issue reporting form<br>2. Leave description field empty<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Deskripsi: "" (empty)<br>- Expected: Required field error | ❌ Error: "Deskripsi wajib diisi"<br>❌ Form submission blocked<br>✅ Required field validation | ✅ |
| TC-ISSUE-003-6 | Validasi deskripsi terlalu pendek | 1. Navigate to issue reporting form<br>2. Enter description < 10 characters<br>3. Try to submit form<br>4. Verify length validation | **Validation Data:**<br>- Deskripsi: "ABC" (3 characters)<br>- Expected: Minimum length error | ❌ Error: "Deskripsi minimal 10 karakter"<br>❌ Form submission blocked<br>✅ Minimum length enforced | ✅ |
| TC-ISSUE-003-7 | Validasi deskripsi terlalu panjang | 1. Navigate to issue reporting form<br>2. Enter description > 2000 characters<br>3. Try to submit form<br>4. Verify length validation | **Validation Data:**<br>- Deskripsi: 2001+ characters<br>- Expected: Maximum length error | ❌ Error: "Deskripsi maksimal 2000 karakter"<br>❌ Form submission blocked<br>✅ Character limit enforced | ✅ |
| TC-ISSUE-003-8 | Validasi lokasi kosong | 1. Navigate to issue reporting form<br>2. Leave location field empty<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Lokasi: "" (empty)<br>- Expected: Required field error | ❌ Error: "Lokasi wajib diisi"<br>❌ Form submission blocked<br>✅ Location requirement enforced | ✅ |

---

### **TC-ISSUE-004: Photo Evidence Upload**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-004 |
| **Priority** | Medium |
| **Objective** | Test photo evidence upload functionality |

**Photo Upload Test Cases:**

| File Type | Size | Quality | Expected Result |
|-----------|------|---------|-----------------|
| JPG | 1.5MB | High | ✅ Upload successful |
| PNG | 2MB | High | ✅ Upload successful |
| HEIC | 3MB | iPhone format | ✅ Auto-convert to JPG |
| PDF | 1MB | Document | ❌ "Hanya foto yang diperbolehkan" |
| GIF | 500KB | Animated | ❌ "Format tidak didukung" |
| JPG | 6MB | Large | ❌ "Ukuran maksimal 5MB" |
| Multiple | 2MB each | Up to 5 photos | ✅ Multiple upload supported |

**Test Steps:**
1. Upload single photo
2. Upload multiple photos (max 5)
3. Test drag & drop functionality
4. Verify photo preview
5. Test photo removal

**Expected Result:**
- ✅ Single and multiple uploads work
- ✅ Drag & drop interface functional
- ✅ Photo previews display
- ✅ Can remove uploaded photos
- ✅ Mobile camera integration

---

## 📊 ISSUE TRACKING & STATUS

### **TC-ISSUE-005: Issue Status Flow**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-005 |
| **Priority** | High |
| **Objective** | Test issue status transitions and workflow |

**Issue Status Flow:**
```
open → in_progress → resolved → closed
  ↓         ↓           ↓
reopened ←──────────────┘
```

**Status Definitions:**

| Status | Description | Tenant Actions | Admin Actions |
|--------|-------------|----------------|---------------|
| **open** | Issue reported, awaiting response | View, Comment | Assign, Start |
| **in_progress** | Being worked on by admin | View, Comment | Update, Resolve |
| **resolved** | Issue fixed, awaiting confirmation | Confirm, Reopen | Close |
| **closed** | Issue confirmed resolved | View only | Reopen if needed |
| **reopened** | Issue reopened by tenant | View, Comment | Investigate |

**Test Steps:**
1. Submit new issue (status: open)
2. Monitor status changes
3. Test status notifications
4. Verify action availability per status

**Expected Result:**
- ✅ Status transitions follow workflow
- ✅ Notifications sent on status changes
- ✅ Actions available based on status
- ✅ Status history maintained

---

### **TC-ISSUE-006: Issue List & Management**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-006 |
| **Priority** | High |
| **Objective** | Test issue listing and management features |

**Test Steps:**
1. Navigate to `/tenant/issues`
2. Verify issue list display
3. Test filtering options
4. Test sorting functionality
5. Check pagination

**Filter Options:**
- Status: All, Open, In Progress, Resolved, Closed
- Category: All categories + subcategories
- Priority: All, Rendah, Menengah, Tinggi, Darurat
- Date Range: Last 7 days, Last 30 days, Custom range

**Sort Options:**
- Newest First
- Oldest First
- Priority (High to Low)
- Status

**Expected Result:**
- ✅ All tenant issues displayed
- ✅ Filtering works correctly
- ✅ Sorting functions properly
- ✅ Pagination handles large lists
- ✅ Issue details accessible

---

### **TC-ISSUE-007: Issue Detail View**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-007 |
| **Priority** | Medium |
| **Objective** | Test detailed issue view and information display |

**Test Steps:**
1. Click on issue from list
2. Verify issue details display
3. Check photo gallery
4. Review timeline/activity
5. Test action buttons

**Expected Content:**
- Issue information (ID, category, priority, status)
- Full description and location
- Photo evidence gallery
- Status timeline
- Admin responses/comments
- Resolution details (if resolved)

**Expected Result:**
- ✅ Complete issue information shown
- ✅ Photo gallery functional
- ✅ Timeline shows chronological activity
- ✅ Comments thread readable
- ✅ Action buttons contextual

---

## 💬 COMMUNICATION & COMMENTS

### **TC-ISSUE-008: Comment System**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-008 |
| **Priority** | Medium |
| **Objective** | Test comment/communication system within issues |

**Test Steps:**
1. Open issue detail page
2. Add comment/additional information
3. Upload additional photos in comment
4. Test comment editing
5. Verify notifications

**Comment Features:**
- Text comments (max 1000 characters)
- Photo attachments (max 3 per comment)
- Edit own comments (within 24 hours)
- Real-time notifications
- Admin response threading

**Expected Result:**
- ✅ Comments post successfully
- ✅ Photo attachments work
- ✅ Edit functionality available
- ✅ Notifications sent to admin
- ✅ Comment thread organized

---

### **TC-ISSUE-009: Notification System**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-009 |
| **Priority** | Medium |
| **Objective** | Test issue notification system |

**Notification Triggers:**

| Event | Email | In-App | SMS |
|-------|--------|--------|-----|
| **Issue Created** | ✅ Confirmation | ✅ Success message | ❌ |
| **Status Changed** | ✅ Status update | ✅ Status badge | ❌ |
| **Admin Response** | ✅ New response | ✅ Notification badge | ✅ (urgent only) |
| **Issue Resolved** | ✅ Resolution notice | ✅ Notification | ❌ |
| **Issue Closed** | ✅ Closure notice | ✅ Notification | ❌ |

**Test Steps:**
1. Trigger each notification event
2. Check email delivery
3. Verify in-app notifications
4. Test notification preferences
5. Check notification history

**Expected Result:**
- ✅ Emails sent promptly
- ✅ In-app notifications appear
- ✅ SMS for urgent issues only
- ✅ Notification preferences respected
- ✅ History accessible

---

## 📱 MOBILE EXPERIENCE

### **TC-ISSUE-010: Mobile Issue Reporting**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-010 |
| **Priority** | Medium |
| **Objective** | Test issue reporting on mobile devices |

**Test Steps:**
1. Access issue reporting on mobile
2. Fill form using mobile keyboard
3. Take photos directly with camera
4. Upload photos from gallery
5. Submit issue

**Expected Result:**
- ✅ Mobile-optimized form layout
- ✅ Camera integration working
- ✅ Photo upload from camera/gallery
- ✅ Touch-friendly interface
- ✅ Form validation on mobile

---

### **TC-ISSUE-011: Mobile Photo Capture**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-011 |
| **Priority** | Medium |
| **Objective** | Test mobile photo capture quality and processing |

**Test Steps:**
1. Capture issue photos with mobile camera
2. Check automatic quality optimization
3. Test different lighting conditions
4. Verify GPS location tagging
5. Test photo enhancement features

**Expected Result:**
- ✅ Good photo quality maintained
- ✅ Automatic optimization applied
- ✅ Photos readable in various lighting
- ✅ Location metadata captured (if permitted)
- ✅ Photo enhancement suggestions

---

## 🔒 SECURITY & PRIVACY

### **TC-ISSUE-012: Issue Access Control**

| Field | Value |
|-------|-------|
| **Test ID** | TC-ISSUE-012 |
| **Priority** | High |
| **Objective** | Test issue access control and privacy |

**Test Steps:**
1. Login as Tenant A, create issue
2. Get issue ID
3. Login as Tenant B
4. Try to access Tenant A's issue
5. Test direct URL access

**Expected Result:**
- ❌ Unauthorized access blocked
- ❌ Direct URL access denied
- ✅ Only owner can view issue
- ✅ Admin can view all issues
- ✅ Proper error messages shown

---

## 📊 Test Summary

| Test Category | Total Tests | Passed | Failed | Skipped |
|---------------|-------------|--------|--------|---------|
| Issue Creation | 4 | 4 | 0 | 0 |
| Status & Tracking | 3 | 3 | 0 | 0 |
| Communication | 2 | 2 | 0 | 0 |
| Mobile Experience | 2 | 2 | 0 | 0 |
| Security | 1 | 1 | 0 | 0 |
| **TOTAL** | **12** | **12** | **0** | **0** |

---

## 🐛 Known Issues

| Issue ID | Description | Priority | Status |
|----------|-------------|----------|--------|
| ISS-001 | Photo upload occasionally slow on mobile networks | Low | Open |
| ISS-002 | Notification delivery delay during peak hours | Medium | Open |
| ISS-003 | Category dropdown sometimes unresponsive on old browsers | Low | Open |

---

## 📋 Issue Category & SLA Matrix

| Category | Avg Resolution | Priority Distribution | Common Issues |
|----------|----------------|----------------------|---------------|
| **Fasilitas Kamar** | 36 hours | 60% Medium, 30% High | AC, WiFi, Air |
| **Kebersihan** | 24 hours | 70% Low, 25% Medium | Cleaning, Maintenance |
| **Keamanan** | 12 hours | 40% High, 30% Emergency | Locks, Safety |
| **Fasilitas Umum** | 48 hours | 80% Low, 15% Medium | Parking, Laundry |
| **Pembayaran** | 24 hours | 50% Medium, 40% High | Invoice, Refund |
| **Administrasi** | 72 hours | 90% Low, 10% Medium | Documents, Contracts |

---

## 🚨 Priority Level Guidelines

| Priority | Response Time | Resolution Time | Notification |
|----------|---------------|-----------------|--------------|
| **Darurat** | 1 hour | 4 hours | SMS + Email + Call |
| **Tinggi** | 4 hours | 24 hours | SMS + Email |
| **Menengah** | 12 hours | 48 hours | Email |
| **Rendah** | 24 hours | 72 hours | Email |

---

## 📸 Photo Evidence Guidelines

| Situation | Recommended Photos | Quality Tips |
|-----------|-------------------|--------------|
| **AC Issues** | Remote control, temperature display | Clear, good lighting |
| **Water Problems** | Faucet, leak area, water meter | Multiple angles |
| **Electrical** | Switch/outlet, error display | Safety first, no water |
| **Cleanliness** | Before/after, specific areas | Wide shot + close-up |
| **Security** | Lock, door, key | Clear detail of issue |

---

**Generated on**: July 8, 2025  
**Tested by**: Blackbox Testing Team  
**Environment**: Development (localhost:8001)
