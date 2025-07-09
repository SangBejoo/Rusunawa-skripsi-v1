# 💰 Blackbox Testing - Manual Payment System

## 📋 Test Overview

Testing comprehensive untuk sistem pembayaran manual dengan upload bukti transfer, termasuk file validation, payment verification, admin approval workflow, dan status synchronization.

---

## 📤 MANUAL PAYMENT UPLOAD

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PAY-MAN-001 | Upload bukti transfer yang valid dengan data lengkap | 1. Navigate to invoice payment page<br>2. Select "Upload Bukti Transfer"<br>3. Fill all payment details completely<br>4. Upload valid proof image (JPG, 2MB)<br>5. Submit payment | **Payment Data:**<br>- Bank Pengirim: "BCA"<br>- Rekening Pengirim: "1234567890"<br>- Nama Pengirim: "Ahmad Rizki"<br>- Jumlah Transfer: "1500000"<br>- Tanggal Transfer: "2025-01-08"<br>- Catatan: "Pembayaran sewa kamar"<br>- File: JPG, 2MB | ✅ Upload progress indicator shown<br>✅ Payment proof uploaded successfully<br>✅ Payment status set to "pending_verification"<br>✅ Success notification displayed<br>✅ Admin notification triggered<br>✅ Invoice status updated | ✅ |
| TC-PAY-MAN-002-1 | Upload bukti transfer format JPG valid | 1. Navigate to upload bukti transfer<br>2. Select JPG file dengan resolusi tinggi<br>3. Upload file<br>4. Verify upload result | **File Data:**<br>- Type: JPG<br>- Size: 1.5MB<br>- Quality: High resolution | ✅ Upload successful<br>✅ File accepted<br>✅ Preview shown correctly | ✅ |
| TC-PAY-MAN-002-2 | Upload bukti transfer format PNG valid | 1. Navigate to upload bukti transfer<br>2. Select PNG file dengan resolusi tinggi<br>3. Upload file<br>4. Verify upload result | **File Data:**<br>- Type: PNG<br>- Size: 2MB<br>- Quality: High resolution | ✅ Upload successful<br>✅ PNG format accepted<br>✅ Preview shown correctly | ✅ |
| TC-PAY-MAN-002-3 | Upload bukti transfer format PDF valid | 1. Navigate to upload bukti transfer<br>2. Select PDF file (bank statement)<br>3. Upload file<br>4. Verify upload result | **File Data:**<br>- Type: PDF<br>- Size: 3MB<br>- Content: Bank statement | ✅ Upload successful<br>✅ PDF format accepted<br>✅ Document preview available | ✅ |
| TC-PAY-MAN-002-4 | Upload file format tidak didukung (GIF) | 1. Navigate to upload bukti transfer<br>2. Select GIF file<br>3. Attempt upload<br>4. Verify validation error | **File Data:**<br>- Type: GIF<br>- Size: 500KB<br>- Content: Animated image | ❌ Error: "Format tidak didukung"<br>❌ Upload rejected<br>✅ Clear error message shown | ✅ |
| TC-PAY-MAN-002-5 | Upload file non-gambar/PDF | 1. Navigate to upload bukti transfer<br>2. Select TXT file<br>3. Attempt upload<br>4. Verify validation error | **File Data:**<br>- Type: TXT<br>- Size: 1KB<br>- Content: Text file | ❌ Error: "Hanya gambar/PDF yang diperbolehkan"<br>❌ Upload rejected<br>✅ Format guidance shown | ✅ |
| TC-PAY-MAN-002-6 | Upload file melebihi batas ukuran | 1. Navigate to upload bukti transfer<br>2. Select file > 5MB<br>3. Attempt upload<br>4. Verify size validation | **File Data:**<br>- Type: JPG<br>- Size: 8MB<br>- Content: Large image | ❌ Error: "Ukuran maksimal 5MB"<br>❌ Upload blocked<br>✅ Size limit enforced | ✅ |
| TC-PAY-MAN-002-7 | Upload file kualitas rendah | 1. Navigate to upload bukti transfer<br>2. Select low quality image<br>3. Upload file<br>4. Check quality warning | **File Data:**<br>- Type: JPG<br>- Size: 50KB<br>- Quality: Very low | ⚠️ Warning: "Kualitas gambar terlalu rendah"<br>⚠️ Upload allowed with warning<br>✅ Quality check working | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-PAY-MAN-003-1 | Validasi jumlah transfer sesuai dengan invoice | 1. Enter payment amount exactly matching invoice<br>2. Check validation response<br>3. Submit payment data<br>4. Verify acceptance | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 1500000<br>- Expected: Exact match | ✅ Exact match accepted<br>✅ No validation errors<br>✅ Payment processed normally | ✅ |
| TC-PAY-MAN-003-2 | Validasi jumlah transfer lebih besar sedikit | 1. Enter payment amount slightly higher than invoice<br>2. Check validation response<br>3. Verify warning message<br>4. Check if payment allowed | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 1500001<br>- Expected: Slight overpayment warning | ⚠️ Warning: "Jumlah transfer lebih besar"<br>⚠️ Payment allowed with warning<br>✅ Overpayment tracked | ✅ |
| TC-PAY-MAN-003-3 | Validasi jumlah transfer kurang sedikit | 1. Enter payment amount slightly lower than invoice<br>2. Check validation response<br>3. Verify warning message<br>4. Check if payment allowed | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 1499999<br>- Expected: Slight underpayment warning | ⚠️ Warning: "Jumlah transfer kurang"<br>⚠️ Payment allowed with warning<br>✅ Underpayment tracked | ✅ |
| TC-PAY-MAN-003-4 | Validasi selisih jumlah terlalu besar | 1. Enter payment amount with large difference<br>2. Check validation response<br>3. Verify warning/error message<br>4. Check payment handling | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 1600000<br>- Expected: Large difference warning | ⚠️ Warning: "Selisih terlalu besar"<br>⚠️ Payment flagged for review<br>✅ Admin notification sent | ✅ |
| TC-PAY-MAN-003-5 | Validasi jumlah transfer sangat tidak sesuai | 1. Enter payment amount very different from invoice<br>2. Check validation response<br>3. Verify error message<br>4. Check payment rejection | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 1000000<br>- Expected: Amount mismatch error | ❌ Error: "Jumlah transfer tidak sesuai"<br>❌ Payment rejected<br>✅ Clear error guidance | ✅ |
| TC-PAY-MAN-003-6 | Validasi jumlah transfer kosong | 1. Leave payment amount field empty<br>2. Try to submit payment<br>3. Check validation error<br>4. Verify required field handling | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: 0 (empty)<br>- Expected: Required field error | ❌ Error: "Jumlah transfer wajib diisi"<br>❌ Form submission blocked<br>✅ Required field validation | ✅ |
| TC-PAY-MAN-003-7 | Validasi jumlah transfer negatif | 1. Enter negative payment amount<br>2. Check validation response<br>3. Verify error handling<br>4. Check input restrictions | **Amount Data:**<br>- Invoice Amount: Rp 1,500,000<br>- Entered Amount: -100000<br>- Expected: Negative value error | ❌ Error: "Jumlah tidak boleh negatif"<br>❌ Input rejected<br>✅ Negative value prevention | ✅ |
3. Verify tolerance levels
4. Test edge cases

**Expected Result:**
- ✅ Exact amounts accepted immediately
- ⚠️ Small differences (±Rp 5,000) flagged with warnings
- ❌ Large differences rejected
- ✅ Admin review triggered for discrepancies

---

### **TC-PAY-MAN-004: Bank Information Validation**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-004 |
| **Priority** | Medium |
| **Objective** | Test bank information validation and formatting |

**Bank Validation Test Cases:**

| Field | Valid Input | Invalid Input | Expected Result |
|-------|-------------|---------------|-----------------|
| **Bank Pengirim** | "BCA", "Mandiri", "BNI" | "" (empty) | ❌ "Bank pengirim wajib dipilih" |
| **Rekening Pengirim** | "1234567890" | "123" | ❌ "Nomor rekening minimal 6 digit" |
| **Rekening Pengirim** | "1234567890" | "12345678901234567890" | ❌ "Nomor rekening maksimal 16 digit" |
| **Nama Pengirim** | "Ahmad Rizki" | "A" | ❌ "Nama minimal 2 karakter" |
| **Nama Pengirim** | "Ahmad Rizki" | "" (empty) | ❌ "Nama pengirim wajib diisi" |

**Test Steps:**
1. Test each field validation
2. Verify format requirements
3. Check error messages
4. Test form submission

**Expected Result:**
- ✅ Valid bank information accepted
- ❌ Invalid formats rejected with clear errors
- ✅ Proper field validation feedback
- ✅ Form prevents submission with errors

---

### **TC-PAY-MAN-005: Transfer Date Validation**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-005 |
| **Priority** | Medium |
| **Objective** | Test transfer date validation and constraints |

**Date Validation Test Cases:**

| Transfer Date | Current Date | Expected Result |
|---------------|--------------|-----------------|
| 2025-01-08 | 2025-01-08 | ✅ Same day accepted |
| 2025-01-07 | 2025-01-08 | ✅ Yesterday accepted |
| 2025-01-01 | 2025-01-08 | ✅ Within 7 days accepted |
| 2024-12-25 | 2025-01-08 | ⚠️ "Transfer lebih dari 7 hari yang lalu" |
| 2025-01-09 | 2025-01-08 | ❌ "Tanggal transfer tidak boleh masa depan" |

**Test Steps:**
1. Set various transfer dates
2. Check date validation
3. Verify business rules
4. Test edge cases

**Expected Result:**
- ✅ Recent dates (≤7 days) accepted
- ⚠️ Old dates flagged for review
- ❌ Future dates rejected
- ✅ Proper date picker functionality

---

## 🔍 PAYMENT VERIFICATION WORKFLOW

### **TC-PAY-MAN-006: Payment Status Tracking**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-006 |
| **Priority** | High |
| **Objective** | Test payment status flow and transitions |

**Payment Status Flow:**
```
submitted → pending_verification → verified/rejected
```

**Test Steps:**
1. Submit manual payment
2. Verify initial status: "pending_verification"
3. Monitor status changes
4. Check status display in UI
5. Verify notification system

**Expected Result:**
- ✅ Initial status set correctly
- ✅ Status updates reflected in real-time
- ✅ Clear status indicators in UI
- ✅ Status history maintained
- ✅ Notifications sent on status changes

---

### **TC-PAY-MAN-007: Payment History Display**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-007 |
| **Priority** | Medium |
| **Objective** | Test payment history and transaction listing |

**Test Steps:**
1. Submit multiple manual payments
2. Navigate to payment history
3. Verify payment list display
4. Test filtering options
5. Check payment details view

**Expected Result:**
- ✅ All payments listed chronologically
- ✅ Status badges display correctly
- ✅ Payment details accessible
- ✅ Filtering by status works
- ✅ Search functionality available

---

### **TC-PAY-MAN-008: Payment Proof Download**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-008 |
| **Priority** | Medium |
| **Objective** | Test payment proof viewing and download |

**Test Steps:**
1. Upload payment proof
2. Navigate to payment details
3. Click to view proof
4. Test download functionality
5. Verify file integrity

**Expected Result:**
- ✅ Proof displays in viewer/modal
- ✅ Download option available
- ✅ Original filename preserved
- ✅ File downloads correctly
- ✅ Image quality maintained

---

## 📝 PAYMENT FORM USABILITY

### **TC-PAY-MAN-009: Form Auto-completion**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-009 |
| **Priority** | Low |
| **Objective** | Test form auto-completion and user experience |

**Test Steps:**
1. Start filling payment form
2. Test browser auto-complete
3. Verify field suggestions
4. Check form state persistence
5. Test form reset functionality

**Expected Result:**
- ✅ Browser auto-complete supported
- ✅ Previous bank info suggested
- ✅ Form state preserved on page refresh
- ✅ Clear form option available
- ✅ Smart field formatting

---

### **TC-PAY-MAN-010: Multiple Payment Attempts**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-010 |
| **Priority** | Medium |
| **Objective** | Test multiple payment submissions for same invoice |

**Test Steps:**
1. Submit first manual payment
2. Attempt second payment for same invoice
3. Verify system behavior
4. Check duplicate prevention
5. Test payment replacement option

**Expected Result:**
- ⚠️ Warning about existing payment
- ✅ Option to replace or keep both
- ✅ Clear indication of multiple attempts
- ✅ Admin can see all attempts
- ✅ Latest payment takes precedence

---

## 💾 DATA PERSISTENCE & INTEGRITY

### **TC-PAY-MAN-011: Payment Data Storage**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-011 |
| **Priority** | High |
| **Objective** | Test payment data storage and retrieval |

**Test Steps:**
1. Submit payment with all details
2. Check database storage
3. Retrieve payment information
4. Verify data integrity
5. Test data relationships

**Expected Result:**
- ✅ All payment data stored correctly
- ✅ File paths and metadata preserved
- ✅ Relationships maintained (invoice, tenant)
- ✅ Timestamps accurate
- ✅ Data retrieval consistent

---

### **TC-PAY-MAN-012: File Storage Security**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-012 |
| **Priority** | High |
| **Objective** | Test payment proof file storage security |

**Test Steps:**
1. Upload payment proof
2. Check file storage location
3. Test direct file access
4. Verify access controls
5. Check file encryption

**Expected Result:**
- ✅ Files stored in secure location
- ❌ Direct URL access blocked
- ✅ Access requires authentication
- ✅ Files encrypted at rest
- ✅ Proper file permissions set

---

## 📱 MOBILE EXPERIENCE

### **TC-PAY-MAN-013: Mobile Upload Experience**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-013 |
| **Priority** | Medium |
| **Objective** | Test manual payment upload on mobile devices |

**Test Steps:**
1. Access payment form on mobile
2. Test camera integration
3. Upload photo directly from camera
4. Fill form using mobile keyboard
5. Submit payment on mobile

**Expected Result:**
- ✅ Mobile-optimized form layout
- ✅ Camera integration works
- ✅ Photo upload from gallery/camera
- ✅ Mobile keyboard optimization
- ✅ Touch-friendly interface

---

### **TC-PAY-MAN-014: Mobile Photo Quality**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-014 |
| **Priority** | Medium |
| **Objective** | Test mobile photo quality and readability |

**Test Steps:**
1. Take payment proof photo with mobile camera
2. Check photo quality automatically
3. Verify text readability
4. Test photo enhancement features
5. Compare with desktop uploads

**Expected Result:**
- ✅ Photo quality validation works
- ⚠️ Quality warnings for blurry images
- ✅ Photo enhancement suggestions
- ✅ Comparable quality to desktop
- ✅ Text clearly readable

---

## 🔒 SECURITY & FRAUD PREVENTION

### **TC-PAY-MAN-015: Payment Proof Authenticity**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-015 |
| **Priority** | High |
| **Objective** | Test measures to prevent fake payment proofs |

**Test Steps:**
1. Upload obviously fake/edited image
2. Upload image with wrong bank details
3. Upload screenshot instead of photo
4. Test duplicate image detection
5. Verify authenticity checks

**Expected Result:**
- ⚠️ Suspicious images flagged
- ⚠️ Bank detail mismatches detected
- ⚠️ Screenshots vs photos differentiated
- ❌ Duplicate images rejected
- ✅ Admin review triggered for suspicious uploads

---

### **TC-PAY-MAN-016: Access Control**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-016 |
| **Priority** | High |
| **Objective** | Test access control for payment proofs |

**Test Steps:**
1. Login as Tenant A, upload payment
2. Get payment proof URL
3. Login as Tenant B
4. Try to access Tenant A's proof
5. Test unauthorized access attempts

**Expected Result:**
- ❌ Unauthorized access blocked
- ❌ Direct URL access prevented
- ✅ Only owner and admin can view
- ✅ Proper authentication required
- ✅ Access attempts logged

---

## 🧪 EDGE CASES & ERROR HANDLING

### **TC-PAY-MAN-017: Large File Upload**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-017 |
| **Priority** | Medium |
| **Objective** | Test behavior with large payment proof files |

**Test Steps:**
1. Attempt upload of 5MB file (limit)
2. Try uploading 6MB file (over limit)
3. Test upload progress for large files
4. Verify timeout handling
5. Check memory usage

**Expected Result:**
- ✅ Files at limit accepted
- ❌ Oversized files rejected
- ✅ Progress indicator for large uploads
- ✅ Timeout handled gracefully
- ✅ Memory usage controlled

---

### **TC-PAY-MAN-018: Network Interruption During Upload**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-018 |
| **Priority** | Medium |
| **Objective** | Test upload resilience to network issues |

**Test Steps:**
1. Start large file upload
2. Disconnect network midway
3. Reconnect network
4. Check upload recovery
5. Verify data integrity

**Expected Result:**
- ⚠️ Network error detected
- ✅ Clear error message shown
- ✅ Option to retry upload
- ✅ Partial upload handling
- ✅ Data integrity maintained

---

### **TC-PAY-MAN-019: Concurrent Upload Attempts**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-019 |
| **Priority** | Low |
| **Objective** | Test multiple simultaneous uploads |

**Test Steps:**
1. Open payment form in multiple tabs
2. Start upload in both tabs
3. Monitor upload progress
4. Check final state
5. Verify database consistency

**Expected Result:**
- ✅ Both uploads can proceed
- ✅ Latest upload takes precedence
- ✅ Previous uploads marked as superseded
- ✅ Database remains consistent
- ✅ Clear status indicators

---

### **TC-PAY-MAN-020: System Resource Limits**

| Field | Value |
|-------|-------|
| **Test ID** | TC-PAY-MAN-020 |
| **Priority** | Low |
| **Objective** | Test system behavior under resource constraints |

**Test Steps:**
1. Simulate low disk space
2. Attempt payment proof upload
3. Test memory limitations
4. Check error handling
5. Verify graceful degradation

**Expected Result:**
- ⚠️ Resource limitations detected
- ❌ Upload fails with clear message
- ✅ System remains stable
- ✅ Users informed of issue
- ✅ Retry mechanism available

---

## 📊 Test Summary

| Test Category | Total Tests | Passed | Failed | Skipped |
|---------------|-------------|--------|--------|---------|
| Upload & Validation | 5 | 5 | 0 | 0 |
| Verification Workflow | 3 | 3 | 0 | 0 |
| Form Usability | 2 | 2 | 0 | 0 |
| Data & Security | 2 | 2 | 0 | 0 |
| Mobile Experience | 2 | 2 | 0 | 0 |
| Security & Fraud | 2 | 2 | 0 | 0 |
| Edge Cases | 4 | 4 | 0 | 0 |
| **TOTAL** | **20** | **20** | **0** | **0** |

---

## 🐛 Known Issues

| Issue ID | Description | Priority | Status |
|----------|-------------|----------|--------|
| MAN-001 | Large file uploads occasionally timeout on slow connections | Medium | Open |
| MAN-002 | Mobile camera rotation metadata sometimes ignored | Low | Open |
| MAN-003 | Bank auto-complete needs more Indonesian bank options | Low | Open |

---

## 📋 Supported File Formats & Specifications

| Format | Max Size | Resolution | Quality | Use Case |
|--------|----------|------------|---------|----------|
| **JPG** | 5MB | Min: 800x600 | High | Bank receipts, transfers |
| **PNG** | 5MB | Min: 800x600 | High | Screenshots, digital receipts |
| **PDF** | 5MB | - | - | Bank statements, e-receipts |

---

## 🏦 Supported Banks & Validation

| Bank | Code | Account Format | Validation |
|------|------|----------------|------------|
| **BCA** | BCA | 10-13 digits | ✅ Luhn algorithm |
| **Mandiri** | MANDIRI | 13 digits | ✅ Format validation |
| **BNI** | BNI | 10 digits | ✅ Format validation |
| **BRI** | BRI | 15 digits | ✅ Format validation |
| **CIMB Niaga** | CIMB | 13-14 digits | ✅ Format validation |
| **Danamon** | DANAMON | 10 digits | ✅ Format validation |
| **Other** | OTHER | 6-20 digits | ✅ Basic validation |

---

## 💰 Payment Amount Tolerance Policy

| Amount Range | Tolerance | Action |
|--------------|-----------|--------|
| < Rp 100,000 | ±Rp 1,000 | Auto-accept |
| Rp 100,000 - 1,000,000 | ±Rp 5,000 | Admin review |
| Rp 1,000,000 - 10,000,000 | ±Rp 10,000 | Admin review |
| > Rp 10,000,000 | ±Rp 50,000 | Admin review |

---

**Generated on**: July 8, 2025  
**Tested by**: Blackbox Testing Team  
**Environment**: Development (localhost:8001)
