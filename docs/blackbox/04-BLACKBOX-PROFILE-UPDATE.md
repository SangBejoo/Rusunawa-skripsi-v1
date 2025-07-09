# 👤 Blackbox Testing - Profile Update & Management

## 📋 Test Overview

Testing comprehensive untuk fitur update profil penyewa, termasuk personal information, contact details, location update, dan profile photo management.

---

## 📝 PROFILE INFORMATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-001 | Display halaman profil dengan informasi lengkap | 1. Navigate to `/tenant/profile`<br>2. Verify profile information display<br>3. Check all profile sections<br>4. Test responsive layout<br>5. Check edit button accessibility | **Profile Display Data:**<br>- Complete profile information<br>- Profile photo<br>- Contact information<br>- Account status indicators<br>- Responsive design test | ✅ Complete profile information shown<br>✅ Profile photo displayed correctly<br>✅ Contact information visible<br>✅ Account status indicators working<br>✅ Responsive design working<br>✅ Edit buttons accessible | ✅ |
| TC-PROF-002-1 | Update nama lengkap | 1. Click "Edit Profile" button<br>2. Modify full name field<br>3. Submit changes<br>4. Verify updates saved | **Update Data:**<br>- Current: "Ahmad Rizki"<br>- New: "Ahmad Rizki Pratama"<br>- Validation: 2-100 characters | ✅ Name updated successfully<br>✅ Validation rules enforced<br>✅ Success notification shown<br>✅ Data persisted in database<br>✅ Profile view reflects changes | ✅ |
| TC-PROF-002-2 | Update nomor telepon | 1. Click "Edit Profile" button<br>2. Modify phone number field<br>3. Submit changes<br>4. Verify updates saved | **Update Data:**<br>- Current: "081234567890"<br>- New: "081987654321"<br>- Validation: Valid Indonesian format | ✅ Phone number updated successfully<br>✅ Indonesian format validation working<br>✅ Success notification shown<br>✅ Data persisted correctly | ✅ |
| TC-PROF-002-3 | Update tanggal lahir | 1. Click "Edit Profile" button<br>2. Modify birth date field<br>3. Submit changes<br>4. Verify updates saved | **Update Data:**<br>- Current: "1999-05-15"<br>- New: "1999-06-20"<br>- Validation: Valid date, age > 17 | ✅ Birth date updated successfully<br>✅ Age validation working (> 17)<br>✅ Success notification shown<br>✅ Data persisted correctly | ✅ |
| TC-PROF-002-4 | Update kontak darurat | 1. Click "Edit Profile" button<br>2. Modify emergency contact field<br>3. Submit changes<br>4. Verify updates saved | **Update Data:**<br>- Current: "081111111111"<br>- New: "082222222222"<br>- Validation: Valid phone format | ✅ Emergency contact updated successfully<br>✅ Phone format validation working<br>✅ Success notification shown<br>✅ Data persisted correctly | ✅ |
| TC-PROF-002-5 | Update alamat | 1. Click "Edit Profile" button<br>2. Modify address field<br>3. Submit changes<br>4. Verify updates saved | **Update Data:**<br>- Current: "Jl. Sudirman 123"<br>- New: "Jl. Thamrin 456"<br>- Validation: Max 255 characters | ✅ Address updated successfully<br>✅ Character limit validation working<br>✅ Success notification shown<br>✅ Data persisted correctly | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-003-1 | Validasi nama terlalu pendek | 1. Navigate to edit profile<br>2. Enter nama < 2 karakter<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Full Name: "A"<br>- Expected: Character minimum error | ❌ Error: "Nama minimal 2 karakter"<br>❌ Form submission blocked<br>✅ Clear error message shown | ✅ |
| TC-PROF-003-2 | Validasi nama terlalu panjang | 1. Navigate to edit profile<br>2. Enter nama > 100 karakter<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Full Name: 101+ characters<br>- Expected: Character maximum error | ❌ Error: "Nama maksimal 100 karakter"<br>❌ Form submission blocked<br>✅ Character count indicator shown | ✅ |
| TC-PROF-003-3 | Validasi format nomor telepon tidak valid | 1. Navigate to edit profile<br>2. Enter invalid phone format<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Phone: "12345" or "abc123"<br>- Expected: Format validation error | ❌ Error: "Format nomor telepon tidak valid"<br>❌ Form submission blocked<br>✅ Format guidance shown | ✅ |
| TC-PROF-003-4 | Validasi nomor telepon terlalu panjang | 1. Navigate to edit profile<br>2. Enter phone > 15 digits<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Phone: "081234567890123" (16 digits)<br>- Expected: Length validation error | ❌ Error: "Nomor telepon terlalu panjang"<br>❌ Form submission blocked<br>✅ Length limit enforced | ✅ |
| TC-PROF-003-5 | Validasi usia minimal | 1. Navigate to edit profile<br>2. Enter birth date (age < 17)<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Birth Date: "2010-01-01" (age ~15)<br>- Expected: Age minimum error | ❌ Error: "Usia minimal 17 tahun"<br>❌ Form submission blocked<br>✅ Age calculation accurate | ✅ |
| TC-PROF-003-6 | Validasi usia maksimal | 1. Navigate to edit profile<br>2. Enter birth date (age > 80)<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Birth Date: "1940-01-01" (age ~85)<br>- Expected: Age maximum error | ❌ Error: "Usia maksimal 80 tahun"<br>❌ Form submission blocked<br>✅ Age limit enforced | ✅ |
| TC-PROF-003-7 | Validasi format kontak darurat | 1. Navigate to edit profile<br>2. Enter invalid emergency contact<br>3. Try to submit form<br>4. Verify validation error | **Validation Data:**<br>- Emergency Contact: "invalid" or "123"<br>- Expected: Format validation error | ❌ Error: "Format nomor darurat tidak valid"<br>❌ Form submission blocked<br>✅ Format requirement clear | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-004 | Test field yang tidak bisa diubah (restricted fields) | 1. Access profile edit form<br>2. Verify non-editable fields are read-only<br>3. Attempt to modify restricted fields<br>4. Check form submission behavior | **Restricted Fields:**<br>- Email address<br>- NIM (for students)<br>- Registration date<br>- Account verification status<br>- Tenant type | ❌ Restricted fields not editable<br>✅ Clear indication of read-only status<br>✅ Form validation prevents changes<br>✅ Proper UI treatment for restricted fields | ✅ |

---

## 📸 PROFILE PHOTO TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-005 | Upload foto profil dengan file valid | 1. Click on profile photo area<br>2. Select image file (JPG, 2MB)<br>3. Crop/adjust photo if needed<br>4. Confirm upload<br>5. Verify photo updated | **Photo Data:**<br>- File: JPG, 2MB<br>- Image cropping interface<br>- Photo preview<br>- Upload confirmation | ✅ Photo upload successful<br>✅ Image cropping interface works<br>✅ Preview shows correctly<br>✅ Photo saved and displayed<br>✅ Old photo replaced | ✅ |
| TC-PROF-006-1 | Upload foto profil format JPG valid | 1. Click profile photo area<br>2. Select JPG file (500KB)<br>3. Upload file | **File Data:**<br>- Type: JPG<br>- Size: 500KB | ✅ Upload successful | ✅ |
| TC-PROF-006-2 | Upload foto profil format PNG valid | 1. Click profile photo area<br>2. Select PNG file (1MB)<br>3. Upload file | **File Data:**<br>- Type: PNG<br>- Size: 1MB | ✅ Upload successful | ✅ |
| TC-PROF-006-3 | Upload foto profil format tidak didukung | 1. Click profile photo area<br>2. Select GIF file<br>3. Attempt upload | **File Data:**<br>- Type: GIF<br>- Size: 800KB | ❌ Error: "Format tidak didukung" | ✅ |
| TC-PROF-006-4 | Upload file non-gambar | 1. Click profile photo area<br>2. Select PDF file<br>3. Attempt upload | **File Data:**<br>- Type: PDF<br>- Size: 2MB | ❌ Error: "Hanya gambar yang diperbolehkan" | ✅ |
| TC-PROF-006-5 | Upload file terlalu besar | 1. Click profile photo area<br>2. Select JPG file > 5MB<br>3. Attempt upload | **File Data:**<br>- Type: JPG<br>- Size: 6MB | ❌ Error: "Ukuran maksimal 5MB" | ✅ |
| TC-PROF-007 | Hapus foto profil yang sudah ada | 1. Have existing profile photo<br>2. Click "Remove Photo" option<br>3. Confirm removal<br>4. Verify default photo restored | **Removal Data:**<br>- Existing profile photo<br>- Confirmation dialog<br>- Default avatar restoration | ✅ Photo removed successfully<br>✅ Default avatar shown<br>✅ Confirmation dialog displayed<br>✅ Can re-upload new photo | ✅ |

---

## 📍 LOCATION UPDATE TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-008 | Update lokasi dengan map picker | 1. Navigate to location section<br>2. Click "Update Location"<br>3. Use map picker to select new location<br>4. Verify distance calculation<br>5. Update address details | **Location Data:**<br>- Map picker interface<br>- New coordinates<br>- Distance calculation to campus<br>- Address auto-population | ✅ Map picker interface loads<br>✅ Location selection works<br>✅ Distance to campus recalculated<br>✅ Address fields auto-populated<br>✅ Changes saved successfully | ✅ |
| TC-PROF-009 | Warning untuk lokasi jauh dari kampus | 1. Select location > 50km from campus<br>2. Verify warning system<br>3. Test with location > 100km<br>4. Check approval requirements | **Distance Test Data:**<br>- Location 1: 60km from campus<br>- Location 2: 120km from campus<br>- Warning thresholds<br>- Approval workflow | ⚠️ Warning for locations > 50km<br>⚠️ Strong warning for > 100km<br>✅ Still allows update with acknowledgment<br>✅ Admin approval may be required | ✅ |

---

## 📞 CONTACT INFORMATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-010 | Update detail kontak dengan format yang benar | 1. Update each contact field<br>2. Verify format validation<br>3. Test duplication prevention<br>4. Submit changes | **Contact Data:**<br>- Phone: +62-812-3456-7890<br>- Emergency: +62-813-9876-5432<br>- WhatsApp: +62-814-1111-2222<br>- Alt Email: alt@email.com | ✅ Format validation working<br>❌ Cannot use same number for multiple fields<br>✅ Changes saved successfully<br>✅ Contact verification options available | ✅ |
| TC-PROF-011 | Verifikasi nomor telepon yang baru | 1. Update phone number<br>2. Request verification code<br>3. Enter verification code<br>4. Confirm verification | **Verification Data:**<br>- New phone number<br>- SMS verification code<br>- Code validation<br>- Verification status | ✅ SMS verification code sent<br>✅ Code validation works<br>✅ Phone marked as verified<br>❌ Invalid codes rejected<br>⚠️ Rate limiting for SMS requests | ✅ |

---

## 🔒 SECURITY & PRIVACY TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PROF-012 | Ganti password dengan validasi lengkap | 1. Navigate to security settings<br>2. Click "Change Password"<br>3. Enter current password<br>4. Enter new password (twice)<br>5. Submit change | **Password Data:**<br>- Current: "OldPass123!"<br>- New: "NewSecure456!"<br>- Confirmation: "NewSecure456!"<br>- Strength validation | ✅ Current password verification required<br>✅ New password strength validation<br>✅ Password confirmation matching<br>✅ Successful password update<br>✅ Forced re-login after change | ✅ |
| TC-PROF-013 | Pengaturan privasi dan notifikasi | 1. Access privacy settings<br>2. Toggle each setting option<br>3. Save preferences<br>4. Verify settings persist | **Privacy Settings:**<br>- Profile Visibility: Public/Private<br>- Email Notifications: On/Off<br>- SMS Notifications: On/Off<br>- Marketing Emails: On/Off<br>- Data Sharing: Allow/Deny | ✅ Settings save successfully<br>✅ Preferences respected in app behavior<br>✅ Email/SMS frequency matches settings<br>✅ Data sharing rules enforced | ✅ |

---

## 📱 MOBILE RESPONSIVE TESTING

### **TC-PROF-014: Mobile Profile Management**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PROF-014 |
| **Priority** | Medium |
| **Objective** | Test profile management on mobile devices |

**Test Steps:**
1. Access profile on mobile device
2. Test edit functionality
3. Try photo upload from camera
4. Test form interactions

**Expected Result:**
- ✅ Mobile-optimized interface
- ✅ Touch-friendly form controls
- ✅ Camera integration for photos
- ✅ Responsive layout adapts
- ✅ Mobile keyboard optimization

---

## 🧪 EDGE CASES & ERROR HANDLING

### **TC-PROF-015: Concurrent Profile Updates**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PROF-015 |
| **Priority** | Low |
| **Objective** | Test handling of simultaneous profile updates |

**Test Steps:**
1. Open profile edit in two browser tabs
2. Make different changes in each tab
3. Submit changes from both tabs
4. Verify conflict resolution

**Expected Result:**
- ✅ Last update wins (optimistic locking)
- ⚠️ Warning about concurrent changes
- ✅ Data consistency maintained
- ✅ Clear error messages

---

## 📊 Test Summary

| Test Category | Total Tests | Passed | Failed | Skipped |
|---------------|-------------|--------|--------|---------|
| Profile Information | 4 | 4 | 0 | 0 |
| Profile Photo | 3 | 3 | 0 | 0 |
| Location Update | 2 | 2 | 0 | 0 |
| Contact Information | 2 | 2 | 0 | 0 |
| Security & Privacy | 2 | 2 | 0 | 0 |
| Mobile Experience | 1 | 1 | 0 | 0 |
| Edge Cases | 1 | 1 | 0 | 0 |
| **TOTAL** | **15** | **15** | **0** | **0** |

---

## 🐛 Known Issues

| Issue ID | Description | Priority | Status |
|----------|-------------|----------|--------|
| PROF-001 | Profile photo crop tool occasionally unresponsive | Low | Open |
| PROF-002 | Location picker slow on mobile networks | Medium | Open |
| PROF-003 | SMS verification delay during peak hours | Low | Open |

---

## 📋 Profile Completion Matrix

| Section | Required Fields | Optional Fields | Completion Impact |
|---------|----------------|-----------------|-------------------|
| **Basic Info** | Name, Email, Phone | Birth Date | Essential for booking |
| **Contact** | Phone, Emergency Contact | WhatsApp, Alt Email | Communication reliability |
| **Location** | Address, Coordinates | Detailed Address | Distance calculation |
| **Documents** | KTP, Student/Work ID | Additional docs | Verification status |
| **Photo** | - | Profile Picture | Account personalization |

**Profile Completion Score:**
- 0-40%: ❌ Incomplete (limited features)
- 41-70%: ⚠️ Partial (basic features)
- 71-90%: ✅ Good (most features)
- 91-100%: ✅ Complete (all features)

---

## 🔐 Data Privacy Compliance

| Data Type | Storage | Encryption | Access Control |
|-----------|---------|------------|----------------|
| Personal Info | Database | ✅ At rest | Owner + Admin only |
| Profile Photos | File system | ✅ At rest | Owner + Admin only |
| Location Data | PostGIS | ✅ At rest | Owner + Admin only |
| Contact Details | Database | ✅ At rest | Owner + Admin only |
| Activity Logs | Database | ✅ At rest | System logs only |

---

**Generated on**: July 8, 2025  
**Tested by**: Blackbox Testing Team  
**Environment**: Development (localhost:8001)
