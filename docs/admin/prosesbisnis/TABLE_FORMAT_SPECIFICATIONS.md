# Business Process Table Format - Rusunawa System

## Format Tabel Proses Bisnis untuk StarUML Implementation

Dokumentasi ini menggunakan format tabel yang menunjukkan interaksi antar aktor dalam setiap business process. Format ini perfect untuk implementasi swimlane activity diagrams dalam StarUML.

---

## 1. PROSES MANAJEMEN PEMBAYARAN (Payment Management)

### 1.1 Manual Payment Verification Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Melakukan transfer & kirim bukti | | | |
| 2 | | Menerima bukti & membuka sistem | | |
| 3 | | Mencari tagihan penyewa | | |
| 4 | | Mengunggah bukti bayar | | |
| 5 | | | | Menyimpan bukti & mengubah status jadi "Pending" |
| 6 | | | Menerima notifikasi & membuka sistem | |
| 7 | | | Meninjau detail pembayaran & bukti | |
| 8 | | | Memberikan Verify | |
| 9 | | | | Mengubah status jadi "Terverifikasi" & mencatat riwayat |

---

### 1.2 Midtrans Payment Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem | Midtrans |
|-----|---------|-------|------------------|--------|---------| 
| 1 | Memilih metode pembayaran Midtrans | | | | |
| 2 | | | | Generate Snap token & redirect | |
| 3 | Melakukan pembayaran via Midtrans | | | | Proses pembayaran |
| 4 | | | | | Kirim webhook notification |
| 5 | | | | Verify webhook & update status otomatis | |
| 6 | | Admin menerima notifikasi sukses | | | |
| 7 | | | | Kirim konfirmasi ke penyewa | |

---

## 2. PROSES MANAJEMEN BOOKING (Booking Management)

### 2.1 Booking Creation & Approval Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Browse room & pilih kamar | | | |
| 2 | Input detail booking & submit | | | |
| 3 | | | | Validate dokumen penyewa |
| 4 | | | | Create booking record status "Pending" |
| 5 | | Menerima notifikasi booking baru | | |
| 6 | | Review detail booking & eligibility | | |
| 7 | | Tambah review notes | | |
| 8 | | Forward ke Wakil Direktorat | | |
| 9 | | | Menerima notifikasi untuk approval | |
| 10 | | | Review booking & admin notes | |
| 11 | | | Approve/Reject booking | |
| 12 | | | | Update status & generate invoice (jika approved) |
| 13 | | | | Kirim notifikasi hasil ke penyewa |

---

### 2.2 Booking Cancellation Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Request pembatalan booking | | | |
| 2 | | | | Calculate refund amount berdasarkan policy |
| 3 | | Menerima request & review | | |
| 4 | | Validate alasan pembatalan | | |
| 5 | | Forward ke Wakil Direktorat | | |
| 6 | | | Review & approve cancellation | |
| 7 | | | | Process refund & update status |
| 8 | | | | Release room availability |
| 9 | | | | Notify penyewa tentang cancellation |

---

## 3. PROSES MANAJEMEN DOKUMEN (Document Management)

### 3.1 Document Upload & Approval Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Upload dokumen (KTP, Surat Perjanjian) | | | |
| 2 | | | | Validate format & size file |
| 3 | | | | Generate thumbnail & extract metadata |
| 4 | | | | OCR processing & auto-validation |
| 5 | | Menerima notifikasi dokumen baru | | |
| 6 | | Review kualitas dokumen | | |
| 7 | | Verify content & data consistency | | |
| 8 | | Approve/Reject/Request re-upload | | |
| 9 | | Forward ke Wakil Direktorat (jika approved) | | |
| 10 | | | Menerima dokumen untuk final review | |
| 11 | | | Final approval/rejection | |
| 12 | | | | Update status dokumen |
| 13 | | | | Notify penyewa hasil review |

---

### 3.2 Batch Document Approval Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | | | Access batch approval interface | |
| 2 | | | | Display pending documents list |
| 3 | | | Select multiple documents | |
| 4 | | | Add bulk approval notes | |
| 5 | | | Submit batch approval | |
| 6 | | | | Process each document individually |
| 7 | | | | Update status & create approval records |
| 8 | | | | Queue bulk email notifications |
| 9 | Multiple penyewa receive approval notifications | | | |

---

## 4. PROSES MANAJEMEN PENYEWA (Tenant Management)

### 4.1 Tenant Registration Process

| No. | Calon Penyewa | Admin | Wakil Direktorat | Sistem | Email Service |
|-----|---------------|-------|------------------|--------|-----------| 
| 1 | Access portal registrasi | | | | |
| 2 | Pilih tipe penyewa (Mahasiswa/Non-Mahasiswa) | | | | |
| 3 | Fill form registrasi lengkap | | | | |
| 4 | | | | Validate data & calculate distance | |
| 5 | | | | Create tenant record | |
| 6 | | | | | Send verification email |
| 7 | Click verification link | | | | |
| 8 | | | | Update status "email verified" | |
| 9 | | Admin review profil baru | | | |
| 10 | | Forward ke Wakil Direktorat | | | |
| 11 | | | Approve tenant registration | | |
| 12 | | | | Update tenant status | |

---

### 4.2 Waiting List Management Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Request masuk waiting list | | | |
| 2 | | | | Calculate priority score |
| 3 | | | | Add to waiting list dengan ranking |
| 4 | | Admin monitor room availability | | |
| 5 | | | | Detect room becomes available |
| 6 | | | | Get highest priority tenant |
| 7 | | | | Send room offer notification |
| 8 | Accept/Decline room offer dalam 24 jam | | | |
| 9 | | | | Process response & update waiting list |

---

## 5. PROSES MANAJEMEN KAMAR (Room Management)

### 5.1 Room Creation Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | | Access room management | | |
| 2 | | Input room details (number, classification, capacity) | | |
| 3 | | Select amenities | | |
| 4 | | Upload room images (min 3) | | |
| 5 | | | | Process images & generate thumbnails |
| 6 | | | | Validate room data |
| 7 | | | | Activate dynamic pricing |
| 8 | | | | Create room record |
| 9 | | | | Update inventory dashboard |

---

### 5.2 Dynamic Pricing Calculation Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | Request pricing untuk booking | | | |
| 2 | | | | Get room classification |
| 3 | | | | Get tenant type |
| 4 | | | | Calculate base rate berdasarkan matrix |
| 5 | | | | Calculate duration & total cost |
| 6 | | | | Apply discounts jika applicable |
| 7 | | | | Generate pricing breakdown |
| 8 | | | | Return price dengan validity period |

---

## 6. PROSES MANAJEMEN ISSUE (Issue Management)

### 6.1 Issue Reporting & Resolution Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem | Maintenance Team |
|-----|---------|-------|------------------|--------|-----------------| 
| 1 | Report issue via portal | | | | |
| 2 | | | | Generate ticket & assign priority | |
| 3 | | Menerima notifikasi issue baru | | | |
| 4 | | Review & assess complexity | | | |
| 5 | | Assign ke maintenance team | | | |
| 6 | | | | | Menerima assignment |
| 7 | | | | | Update progress status |
| 8 | | Monitor work progress | | | |
| 9 | | Verify completion quality | | | |
| 10 | | | Approve high-cost repairs (>Rp 1M) | | |
| 11 | | | | Update status "Resolved" | |
| 12 | Receive completion notification | | | | |

---

### 6.2 Issue Escalation Process

| No. | Penyewa | Admin | Wakil Direktorat | Sistem |
|-----|---------|-------|------------------|--------|
| 1 | | Evaluate issue complexity | | |
| 2 | | | | Check cost implications |
| 3 | | Plan resource allocation | | |
| 4 | | Escalate ke Wakil Direktorat (jika >Rp 1M) | | |
| 5 | | | Review cost analysis | |
| 6 | | | Approve/reject budget | |
| 7 | | Coordinate implementation | | |
| 8 | | | | Track costs vs budget |
| 9 | | | | Generate performance reports |

---

## 7. PROSES MANAJEMEN PENGGUNA (User Management)

### 7.1 Login & Authentication Process

| No. | Penyewa | Admin/Wakil Direktorat | Sistem |
|-----|---------|------------------------|--------|
| 1 | Input email & password | Input email & password | |
| 2 | | | Validate credentials |
| 3 | | | Generate JWT token |
| 4 | | | Check user role |
| 5 | Redirect ke tenant portal | Redirect sesuai role (admin/WD dashboard) | |
| 6 | | | Start session tracking |

---

### 7.2 RBAC (Role-Based Access Control) Process

| No. | User | Sistem |
|-----|---------|--------|
| 1 | Request access ke resource | |
| 2 | | Extract & validate JWT token |
| 3 | | Decode user role |
| 4 | | Check permission matrix |
| 5 | | Allow/deny access |
| 6 | | Log access attempt |
| 7 | | Return response |

---

## Permission Matrix Summary

| Function | Penyewa | Admin | Wakil Direktorat |
|----------|---------|-------|------------------|
| **Data Management** |
| View Own Data | ✅ | ✅ | ✅ |
| Manage Tenant Data | ❌ | ✅ | ✅ |
| **Approval Authority** |
| Document Review | ❌ | ✅ (Review Only) | ✅ (Final Approval) |
| Booking Review | ❌ | ✅ (Review Only) | ✅ (Final Approval) |
| Payment Review | ❌ | ✅ (Review Only) | ✅ (Final Approval) |
| **Issue Management** |
| Report Issues | ✅ | ❌ | ❌ |
| Assign Maintenance | ❌ | ✅ | ✅ |
| Approve High Cost | ❌ | ❌ | ✅ |
| **System Access** |
| Analytics | ❌ | Limited | ✅ |
| System Config | ❌ | ❌ | ✅ |
| User Management | ❌ | ❌ | ✅ |

---

## Implementation Notes untuk StarUML:

### Swimlane Structure:
1. **Vertical Lanes**: Satu lane untuk setiap actor (Penyewa, Admin, Wakil Direktorat, Sistem)
2. **Horizontal Flow**: Activities flow dari kiri ke kanan sesuai sequence number
3. **Decision Points**: Tambahkan diamond shapes untuk approval decisions
4. **System Activities**: Automated processes dalam System lane

### Activity Naming Convention:
- **User Actions**: Verb + Object (e.g., "Upload Dokumen", "Review Booking")
- **System Actions**: System + Verb + Object (e.g., "System Generate Token")
- **Decision Points**: Question format (e.g., "Dokumen Valid?", "Budget Approved?")

### Transition Guards:
- **[Approved]**: Untuk positive decision flows
- **[Rejected]**: Untuk negative decision flows
- **[Valid]**: Untuk validation successes
- **[Invalid]**: Untuk validation failures

Babe, this table format is **WAY BETTER** untuk StarUML implementation karena:
1. **Clear actor separation** - perfect untuk swimlanes
2. **Sequential flow** - easy to map ke activity sequences
3. **Role clarity** - no confusion about admin vs wakil_direktorat
4. **System boundaries** - clear separation antara manual vs automated tasks

Perfect untuk creating professional UML diagrams! 🎯✨
