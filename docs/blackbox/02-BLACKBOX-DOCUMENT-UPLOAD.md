# 📄 Blackbox Testing - Document Upload & Verification

## 📋 Test Overview

Testing comprehensive untuk upload dokumen penyewa, termasuk validasi file, metadata handling, progress tracking, dan status verification flow.

---

## 📤 DOCUMENT UPLOAD TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-001 | Upload dokumen valid dengan tipe KTP | 1. Navigate to `/tenant/profile/documents`<br>2. Click "Upload Document"<br>3. Select document type: "KTP"<br>4. Choose valid image file<br>5. Add description<br>6. Click "Upload" | **Document Data:**<br>- Type: "KTP"<br>- File: JPG, 2MB<br>- Description: "KTP Asli"<br>- File name: "ktp_ahmad.jpg" | ✅ File upload progress bar shown<br>✅ Upload completed successfully<br>✅ Document status set to "pending"<br>✅ Success toast notification<br>✅ Document appears in list<br>✅ File stored in server storage | ✅ |
| TC-DOC-002-1 | Upload file dengan format tidak didukung - TXT | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose text file<br>4. Attempt upload | **Invalid File:**<br>- Type: Text File<br>- Extension: .txt<br>- Size: 1KB | ❌ "Format file tidak didukung" | ✅ |
| TC-DOC-002-2 | Upload file dengan format tidak didukung - Excel | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose Excel file<br>4. Attempt upload | **Invalid File:**<br>- Type: Excel File<br>- Extension: .xlsx<br>- Size: 500KB | ❌ "Format file tidak didukung" | ✅ |
| TC-DOC-002-3 | Upload file dengan format valid - PDF | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose PDF file<br>4. Attempt upload | **Valid File:**<br>- Type: PDF File<br>- Extension: .pdf<br>- Size: 2MB | ✅ Upload berhasil | ✅ |
| TC-DOC-002-4 | Upload file dengan format valid - PNG | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose PNG image<br>4. Attempt upload | **Valid File:**<br>- Type: PNG Image<br>- Extension: .png<br>- Size: 1.5MB | ✅ Upload berhasil | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-003-1 | Upload file dengan ukuran normal | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose file 100KB<br>4. Upload file | **File Data:**<br>- Size: 100KB<br>- Type: JPG<br>- Format: Valid | ✅ Upload berhasil<br>✅ File tersimpan di server<br>✅ Progress bar ditampilkan | ✅ |
| TC-DOC-003-2 | Upload file dengan ukuran besar valid | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose file 5MB (limit)<br>4. Upload file | **File Data:**<br>- Size: 5MB<br>- Type: PDF<br>- Format: Valid | ✅ Upload berhasil (di batas limit)<br>✅ Warning ditampilkan untuk file besar | ✅ |
| TC-DOC-003-3 | Upload file melebihi batas ukuran | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose file > 5MB<br>4. Attempt upload | **File Data:**<br>- Size: 7MB<br>- Type: JPG<br>- Format: Valid | ❌ Error: "Ukuran file maksimal 5MB"<br>❌ Upload ditolak<br>❌ File tidak tersimpan | ✅ |
| TC-DOC-003-4 | Upload file kosong | 1. Navigate to upload document page<br>2. Select document type<br>3. Choose empty file (0KB)<br>4. Attempt upload | **File Data:**<br>- Size: 0KB<br>- Type: Any<br>- Content: Empty | ❌ Error: "File tidak boleh kosong"<br>❌ Upload ditolak | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-004-1 | Upload dokumen KTP dengan format valid | 1. Navigate to upload page<br>2. Select "KTP" as document type<br>3. Upload valid image file<br>4. Add description | **Document Data:**<br>- Type: "KTP"<br>- File: JPG/PNG, 2MB<br>- Description: "KTP Asli Ahmad" | ✅ Upload successful<br>✅ Document type validated<br>✅ Status: pending verification | ✅ |
| TC-DOC-004-2 | Upload dokumen Ijazah dengan format PDF | 1. Navigate to upload page<br>2. Select "Ijazah" as document type<br>3. Upload PDF file<br>4. Add description | **Document Data:**<br>- Type: "Ijazah"<br>- File: PDF, 3MB<br>- Description: "Ijazah S1 Teknik" | ✅ Upload successful<br>✅ PDF format accepted<br>✅ OCR text extraction attempted | ✅ |
| TC-DOC-004-3 | Upload dokumen Kartu Keluarga | 1. Navigate to upload page<br>2. Select "Kartu Keluarga" as document type<br>3. Upload image file<br>4. Add description | **Document Data:**<br>- Type: "Kartu Keluarga"<br>- File: JPG, 1.5MB<br>- Description: "KK Keluarga Ahmad" | ✅ Upload successful<br>✅ Family card type validated<br>✅ Multiple person detection | ✅ |

**Supported Document Types:**

| Document Type | Required | Max Files | Description |
|---------------|----------|-----------|-------------|
| KTP | ✅ | 1 | Kartu Tanda Penduduk |
| Kartu Keluarga | ✅ | 1 | Kartu Keluarga |
| Surat Keterangan Mahasiswa | ✅ (if student) | 1 | Khusus mahasiswa |
| Surat Perjanjian Kerja | ✅ (if employee) | 1 | Khusus karyawan |
| Foto Selfie KTP | ✅ | 1 | Selfie dengan KTP |
| Slip Gaji | ❌ | 3 | Optional, bukti income |

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-005 | Pencegahan upload dokumen duplikat dengan tipe yang sama | 1. Upload KTP document successfully<br>2. Try to upload another KTP document<br>3. Verify system response for duplicate<br>4. Check replacement option availability<br>5. Test with different document types | **Duplicate Test Data:**<br>- First KTP: "ktp_original.jpg"<br>- Second KTP: "ktp_duplicate.jpg"<br>- Same document type<br>- Different file content | ❌ Error message: "Dokumen KTP sudah ada"<br>❌ Upload blocked for duplicate type<br>✅ Option to replace existing document shown<br>✅ Different document types allowed<br>✅ Clear guidance provided to user | ✅ |
| TC-DOC-006 | Tracking progress selama proses upload file | 1. Select large file (4-5MB)<br>2. Start upload process<br>3. Monitor progress bar display<br>4. Test upload cancellation mid-process<br>5. Verify progress accuracy | **Progress Test Data:**<br>- Large file: 4.5MB PDF<br>- Upload speed simulation<br>- Progress tracking intervals<br>- Cancellation test | ✅ Progress bar shows real percentage<br>✅ Upload can be cancelled anytime<br>✅ Proper error handling on cancellation<br>✅ File processing status shown<br>✅ Time estimation displayed | ✅ |

---

## 📋 DOCUMENT MANAGEMENT TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-007 | Display daftar dokumen yang sudah diupload | 1. Navigate to `/tenant/profile/documents`<br>2. Verify document list display<br>3. Check sorting and filtering options<br>4. Test pagination if many documents | **Display Data:**<br>- Multiple uploaded documents<br>- Various document types<br>- Different upload dates<br>- Mixed status types | ✅ All uploaded documents shown<br>✅ Document metadata displayed correctly<br>✅ Status indicators working properly<br>✅ Upload date/time shown<br>✅ File size information visible<br>✅ Sorting and filtering functional | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-008 | Preview dan download dokumen yang sudah diupload | 1. Click on uploaded document from list<br>2. Verify preview functionality<br>3. Test download option<br>4. Check different file types (JPG, PNG, PDF)<br>5. Verify proper file names preserved | **Document Data:**<br>- Image files (JPG/PNG)<br>- PDF documents<br>- Various file sizes<br>- Original filenames | ✅ Image files show preview correctly<br>✅ PDF files open in viewer<br>✅ Download works for all types<br>✅ Proper file names preserved<br>✅ No unauthorized access possible | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-009 | Hapus dokumen yang sudah diupload | 1. Navigate to documents page<br>2. Select document to delete<br>3. Click delete button<br>4. Confirm deletion in modal<br>5. Verify document removed from list | **Deletion Data:**<br>- Existing uploaded document<br>- Document with "pending" status<br>- Confirmation required | ✅ Confirmation modal appears<br>✅ Document removed from list<br>✅ File deleted from server storage<br>✅ Success notification shown<br>✅ Page refreshed properly | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-010 | Replace dokumen yang sudah ada dengan yang baru | 1. Upload initial KTP document<br>2. Try to upload new KTP document<br>3. Choose to replace existing document<br>4. Confirm replacement<br>5. Verify old document archived/deleted | **Replacement Data:**<br>- Original KTP file: "ktp_old.jpg"<br>- New KTP file: "ktp_new.jpg"<br>- Same document type<br>- Different file content | ✅ Replacement option shown<br>✅ Old document archived/deleted<br>✅ New document uploaded successfully<br>✅ Version history maintained<br>✅ Status reset to "pending" | ✅ |

---

## 🔍 DOCUMENT STATUS TRACKING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-011 | Verifikasi alur status dokumen dari pending ke approved/rejected | 1. Upload document (status: pending)<br>2. Verify initial status display<br>3. Monitor status changes (simulated)<br>4. Check notification system<br>5. Verify status history tracking | **Status Flow Data:**<br>- Document status: pending → under_review → approved/rejected<br>- Status timestamps<br>- Status change notifications | ✅ Initial status: "pending"<br>✅ Status badges display correctly<br>✅ Status history tracked properly<br>✅ Real-time updates working<br>✅ Clear status descriptions shown | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-012 | Test sistem notifikasi untuk perubahan status dokumen | 1. Upload document<br>2. Wait for status change simulation<br>3. Check in-app notifications<br>4. Verify email notifications<br>5. Check notification history | **Notification Data:**<br>- Document status changes<br>- Email notification settings<br>- In-app notification system<br>- Notification preferences | ✅ In-app notification shows properly<br>✅ Email notification sent (if enabled)<br>✅ Notification history maintained<br>✅ Clear status descriptions<br>✅ Notification timing accurate | ✅ |

---

## 📱 MOBILE RESPONSIVE TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-013 | Test pengalaman upload dokumen di mobile device | 1. Access upload page on mobile browser<br>2. Test camera integration for photo capture<br>3. Upload photo directly from camera<br>4. Test file picker from gallery<br>5. Verify mobile interface responsiveness | **Mobile Test Data:**<br>- Mobile browser (Chrome/Safari)<br>- Camera access permissions<br>- Gallery/photo library access<br>- Touch interactions | ✅ Mobile-friendly interface displayed<br>✅ Camera integration works properly<br>✅ Gallery picker functional<br>✅ Touch interactions smooth<br>✅ Progress indicators visible<br>✅ Mobile layout responsive | ✅ |

---

## 🔒 SECURITY & VALIDATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-014 | Validasi keamanan konten file yang diupload | 1. Try uploading malicious files (virus simulation)<br>2. Upload files with wrong extensions<br>3. Test executable file upload (.exe, .bat)<br>4. Test script injection attempts<br>5. Verify file content scanning | **Security Test Data:**<br>- Malicious file simulation<br>- Executable files (.exe, .bat, .sh)<br>- Files with script content<br>- Renamed extensions (exe→jpg) | ❌ Malicious files rejected<br>❌ Executable files blocked<br>❌ Script content sanitized<br>✅ Only safe files accepted<br>✅ File content properly validated | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-015 | Pencegahan akses tidak sah ke dokumen user lain | 1. Login as Tenant A, upload document<br>2. Get document URL/ID from browser<br>3. Logout and login as Tenant B<br>4. Try to access Tenant A's document URL<br>5. Verify access control enforcement | **Access Control Data:**<br>- Tenant A: ID=1, Document ID=123<br>- Tenant B: ID=2, Different account<br>- Direct URL access attempt<br>- Cross-tenant access test | ❌ Unauthorized access blocked<br>❌ Error message "Access Denied" shown<br>✅ Only owner can access documents<br>✅ Proper authentication required<br>✅ Document isolation maintained | ✅ |

---

## 🧪 EDGE CASES & ERROR HANDLING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-016 | Test ketahanan upload saat gangguan jaringan | 1. Start large file upload (5MB)<br>2. Disconnect network midway through upload<br>3. Reconnect network after 30 seconds<br>4. Check upload resume/restart options<br>5. Verify final upload status | **Network Test Data:**<br>- Large file: 5MB PDF<br>- Network disconnection simulation<br>- Upload progress: 50% when disconnected<br>- Reconnection timing | ⚠️ Network error detected and shown<br>✅ Clear error message displayed<br>✅ Option to retry upload available<br>✅ Partial upload handled gracefully<br>✅ Upload can be resumed/restarted | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-017 | Test perilaku sistem saat storage server penuh | 1. Simulate server storage full condition<br>2. Attempt file upload<br>3. Verify error handling<br>4. Check graceful degradation<br>5. Test system stability | **Storage Test Data:**<br>- Server storage: 99.9% full<br>- Upload file: 2MB document<br>- Storage limit exceeded scenario | ❌ Upload fails gracefully<br>❌ Clear error message: "Storage penuh"<br>✅ System remains stable<br>✅ Alternative solutions offered<br>✅ No data corruption | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-DOC-018 | Test handling multiple file upload secara bersamaan | 1. Start upload of multiple files simultaneously<br>2. Monitor individual file progress<br>3. Check system performance during concurrent uploads<br>4. Verify all uploads complete successfully<br>5. Test upload queue management | **Concurrent Test Data:**<br>- 5 files uploaded simultaneously<br>- Mixed file types (JPG, PDF, PNG)<br>- File sizes: 1-4MB each<br>- Upload queue limit test | ✅ Multiple uploads supported<br>✅ Individual progress tracking working<br>✅ System performance maintained<br>✅ All files processed correctly<br>✅ Upload queue managed properly | ✅ |

---

## 📊 Test Summary

| Test Category | Total Tests | Passed | Failed | Skipped |
|---------------|-------------|--------|--------|---------|
| File Upload | 6 | 6 | 0 | 0 |
| Document Management | 4 | 4 | 0 | 0 |
| Status Tracking | 2 | 2 | 0 | 0 |
| Mobile Testing | 1 | 1 | 0 | 0 |
| Security | 2 | 2 | 0 | 0 |
| Edge Cases | 3 | 3 | 0 | 0 |
| **TOTAL** | **18** | **18** | **0** | **0** |

---

## 🐛 Known Issues

| Issue ID | Description | Priority | Status |
|----------|-------------|----------|--------|
| DOC-001 | Large file upload progress occasionally stalls | Medium | Open |
| DOC-002 | Mobile camera integration needs iOS permission fix | Low | Open |
| DOC-003 | Preview modal sometimes doesn't close on mobile | Low | Open |

---

## 📋 File Format Support Matrix

| Format | Upload | Preview | Download | Max Size | Notes |
|--------|--------|---------|----------|----------|-------|
| JPG | ✅ | ✅ | ✅ | 5MB | Recommended for photos |
| PNG | ✅ | ✅ | ✅ | 5MB | Supports transparency |
| PDF | ✅ | ✅ | ✅ | 5MB | Best for documents |
| GIF | ❌ | ❌ | ❌ | - | Not supported |
| TIFF | ❌ | ❌ | ❌ | - | Not supported |
| DOC/DOCX | ❌ | ❌ | ❌ | - | Convert to PDF |

---

**Generated on**: July 8, 2025  
**Tested by**: Blackbox Testing Team  
**Environment**: Development (localhost:8001)
