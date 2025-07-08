# Business Process Tables - Rusunawa System
## Format Tabel Interaksi Aktor untuk Implementasi StarUML

**Roles dalam System:**
- **Penyewa**: Tenant/user yang menyewa kamar
- **Admin**: Staff admin dengan authority review (NO approval authority)
- **Wakil Direktorat**: Final approval authority untuk semua proses
- **Sistem**: Automated system processes

---

## 1. PROSES VERIFIKASI PEMBAYARAN MANUAL

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Melakukan transfer & kirim bukti | | | |
| 2 | | Menerima bukti & membuka sistem | | |
| 3 | | Mencari tagihan penyewa | | |
| 4 | | Mengunggah bukti bayar | | |
| 5 | | | | Menyimpan bukti & mengubah status jadi "Pending" |
| 6 | | | Menerima notifikasi & membuka sistem | |
| 7 | | | Meninjau detail pembayaran & bukti | |
| 8 | | | Memberikan Verify | |
| 9 | | | | Mengubah status jadi "Terverifikasi" & mencatat riwayat |
| 10 | Menerima konfirmasi pembayaran | | | Mengirim notifikasi ke penyewa |

---

## 2. PROSES REGISTRASI PENYEWA

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Mengakses portal registrasi | | | |
| 2 | Memilih tipe penyewa (Mahasiswa/Non-Mahasiswa) | | | |
| 3 | Mengisi form data personal lengkap | | | |
| 4 | | | | Validasi data & cek duplikasi email |
| 5 | | | | Generate token verifikasi & kirim email |
| 6 | Click link verifikasi email | | | |
| 7 | | | | Update status "Email Verified" |
| 8 | Upload dokumen (KTP, Surat Perjanjian) | | | |
| 9 | | | | Simpan dokumen & ubah status "Pending Review" |
| 10 | | Menerima notifikasi dokumen baru | | |
| 11 | | Review kualitas & kelengkapan dokumen | | |
| 12 | | Forward ke Wakil Direktorat | | |
| 13 | | | Review final & approve/reject | |
| 14 | | | | Update status dokumen & tenant |
| 15 | Menerima notifikasi hasil verifikasi | | | Kirim email konfirmasi |

---

## 3. PROSES PEMBUATAN & APPROVAL BOOKING

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Browse & filter kamar tersedia | | | |
| 2 | | | | Tampilkan kamar sesuai filter & availability |
| 3 | Pilih kamar & input detail booking | | | |
| 4 | | | | Hitung total cost dengan dynamic pricing |
| 5 | Review & submit booking request | | | |
| 6 | | | | Create booking record status "Pending" |
| 7 | | | | Cek status dokumen penyewa |
| 8 | | Menerima notifikasi booking baru | | |
| 9 | | Review detail booking & eligibilitas penyewa | | |
| 10 | | Add review notes & forward | | |
| 11 | | | Menerima booking untuk approval | |
| 12 | | | Review & approve/reject booking | |
| 13 | | | | Update status booking & generate invoice |
| 14 | Menerima notifikasi hasil approval | | | Kirim invoice & payment instructions |

---

## 4. PROSES MANAJEMEN KAMAR

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | | Akses room management module | | |
| 2 | | Input data kamar (nomor, lantai, area) | | |
| 3 | | Pilih klasifikasi (Perempuan/Laki-laki/VIP/Ruang Rapat) | | |
| 4 | | Set kapasitas (1-4 orang) | | |
| 5 | | | | Validasi konsistensi data kamar |
| 6 | | Assign amenities (AC, WiFi, dll) | | |
| 7 | | Upload foto kamar (min 3 foto) | | |
| 8 | | | | Process & optimize images |
| 9 | | Set status "Available" | | |
| 10 | | | | Aktivasi dynamic pricing rules |
| 11 | | | | Create room record & assign room ID |
| 12 | | | | Update inventory dashboard |
| 13 | | Menerima konfirmasi room created | | Notify team kamar baru tersedia |

---

## 5. PROSES PELAPORAN & PENANGANAN ISSUE

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Identifikasi masalah di kamar/fasilitas | | | |
| 2 | Akses issue reporting module | | | |
| 3 | Pilih kategori & input detail issue | | | |
| 4 | Upload foto evidence (jika ada) | | | |
| 5 | | | | Validasi & generate ticket number |
| 6 | | | | Auto-assign priority berdasarkan kategori |
| 7 | | Menerima notifikasi issue baru | | |
| 8 | | Review & assess resource requirements | | |
| 9 | | Assign ke maintenance team/vendor | | |
| 10 | | | | Track work progress |
| 11 | | Monitor & verify completion | | |
| 12 | | | Approve completion (jika >Rp 1jt) | |
| 13 | | | | Update status "Resolved" |
| 14 | Menerima notifikasi completion | | | Request feedback satisfaction |

---

## 6. PROSES PEMBAYARAN MIDTRANS

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Pilih payment method Midtrans | | | |
| 2 | | | | Send request ke Midtrans API |
| 3 | | | | Receive Snap token dari Midtrans |
| 4 | | | | Redirect ke Midtrans interface |
| 5 | Complete payment di Midtrans | | | |
| 6 | | | | Receive webhook dari Midtrans |
| 7 | | | | Verify webhook signature |
| 8 | | | | Process transaction status |
| 9 | | | | Update payment record |
| 10 | | | | Trigger status synchronization |
| 11 | Menerima konfirmasi payment | | | Send payment receipt |
| 12 | | | | Trigger booking confirmation |

---

## 7. PROSES LOGIN & AUTHENTICATION

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Akses halaman login | Akses halaman login | Akses halaman login | |
| 2 | Input email & password | Input email & password | Input email & password | |
| 3 | | | | Validasi format email & password |
| 4 | Click tombol "Login" | Click tombol "Login" | Click tombol "Login" | |
| 5 | | | | Send POST request ke /v1/auth/login |
| 6 | | | | Validasi kredensial dengan database |
| 7 | | | | Generate JWT token dengan role |
| 8 | | | | Send response dengan JWT token |
| 9 | | | | Store token di browser storage |
| 10 | Redirect ke tenant dashboard | Redirect ke admin dashboard | Redirect ke approval dashboard | |

---

## 8. PROSES ROLE-BASED ACCESS CONTROL

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Request akses resource | Request akses resource | Request akses resource | |
| 2 | | | | Extract JWT token dari header |
| 3 | | | | Validate token signature & expiration |
| 4 | | | | Decode JWT untuk get role |
| 5 | | | | Check permission matrix |
| 6 | | | | Make access decision |
| 7 | | | | Create audit log entry |
| 8 | Receive response/error | Receive response/error | Receive response/error | Send appropriate response |

---

## 9. PROSES ESKALASI ISSUE

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | | Evaluate issue complexity | | |
| 2 | | | | Assess cost implications |
| 3 | | Plan resource allocation | | |
| 4 | | Check budget authority | | |
| 5 | | Request vendor quotations (jika perlu) | | |
| 6 | | Prepare escalation report | | |
| 7 | | | Receive escalation untuk review | |
| 8 | | | Review cost & approve/reject | |
| 9 | | | | Update budget allocation |
| 10 | | Coordinate implementation | | |
| 11 | | | | Monitor vendor performance |
| 12 | | | | Generate cost reports |

---

## 10. PROSES VERIFIKASI DOKUMEN

| No | Penyewa | Admin | Wakil Direktorat | Sistem |
|----|---------|-------|------------------|---------|
| 1 | Upload dokumen (KTP/Surat Perjanjian) | | | |
| 2 | | | | Validate file format & size |
| 3 | | | | Extract metadata & create thumbnail |
| 4 | | | | OCR processing & content extraction |
| 5 | | | | Add ke admin review queue |
| 6 | | Menerima notifikasi dokumen baru | | |
| 7 | | Open dokumen untuk quality check | | |
| 8 | | Verify image clarity & completeness | | |
| 9 | | Check OCR results vs visual content | | |
| 10 | | Make decision: approve/reject/request reupload | | |
| 11 | | Forward ke Wakil Direktorat (jika approved) | | |
| 12 | | | Review dokumen untuk final approval | |
| 13 | | | Make final approve/reject decision | |
| 14 | | | | Update document status |
| 15 | Menerima notifikasi hasil verifikasi | | | Send email confirmation |

---

## MATRIX ROLE PERMISSIONS

| Proses | Penyewa | Admin | Wakil Direktorat |
|--------|---------|-------|------------------|
| **Submit Data** | ✅ | ✅ | ✅ |
| **Review Submissions** | ❌ | ✅ | ✅ |
| **Approve Bookings** | ❌ | ❌ | ✅ |
| **Approve Payments** | ❌ | ❌ | ✅ |
| **Approve Documents** | ❌ | ❌ | ✅ |
| **Manage Rooms** | ❌ | ✅ | ✅ |
| **Handle Issues (<Rp 500k)** | Report Only | ✅ | ✅ |
| **Handle Issues (>Rp 1jt)** | Report Only | ❌ | ✅ |
| **System Configuration** | ❌ | ❌ | ✅ |
| **Audit Access** | Personal Only | Limited | ✅ |

---

## IMPLEMENTASI STARUML NOTES

### Activity Diagram Structure:
```
1. Create Swimlanes untuk setiap Actor:
   - Penyewa
   - Admin  
   - Wakil Direktorat
   - Sistem

2. Activity Flow:
   - Sequential numbering (1,2,3...)
   - Decision points untuk approve/reject
   - Parallel activities dengan sync bars
   - End points untuk setiap outcome

3. Naming Convention:
   - Activity: [Actor]_[Action]_[Object]
   - Decision: Check_[Condition]
   - Flow: To_[NextActor]_[Action]
```

### Recommended StarUML Packages:
```
├── 01_User_Authentication
├── 02_Tenant_Registration  
├── 03_Room_Management
├── 04_Booking_Process
├── 05_Payment_Verification
├── 06_Document_Verification
├── 07_Issue_Management
├── 08_RBAC_Control
└── 09_System_Integration
```

Honey, ini format tabel yang menunjukkan interaksi sequential antara semua aktor untuk setiap business process. Setiap nomor menunjukkan urutan aktivitas, dan kolom menunjukkan aktor yang bertanggung jawab untuk setiap step. Format ini perfect untuk implementasi di StarUML sebagai Activity Diagrams dengan swimlanes! 💕
