# 🔐 Hak Akses Pengguna Sistem Rusunawa

## 📖 Gambaran Umum

Sistem Rusunawa menerapkan sistem hierarki hak akses yang ketat untuk memastikan keamanan data dan pembagian tanggung jawab yang jelas. Setiap role memiliki permission khusus sesuai dengan tugas dan tanggung jawabnya.

## 👥 Tingkatan Pengguna

### 1. 🔴 Super Admin (Level Tertinggi)

**Deskripsi**: Pengguna dengan akses penuh ke seluruh sistem

**Hak Akses Penuh:**
- ✅ **Manajemen Pengguna**
  - Create, Read, Update, Delete semua user
  - Assign/revoke roles dan permissions
  - Reset password untuk semua user
  - View audit trail semua aktivitas user

- ✅ **Manajemen Sistem**
  - Konfigurasi sistem global
  - Backup dan restore database
  - Manajemen server dan infrastructure
  - Update aplikasi dan maintenance mode

- ✅ **Manajemen Data Master**
  - CRUD semua data kamar
  - CRUD semua data penyewa
  - CRUD semua data pembayaran
  - Modifikasi tarif dan kebijakan

- ✅ **Pelaporan dan Analytics**
  - Akses semua jenis laporan
  - Export data dalam berbagai format
  - Dashboard analytics lengkap
  - Financial reporting comprehensive

- ✅ **Konfigurasi Payment Gateway**
  - Setup Midtrans configuration
  - Manajemen payment methods
  - Reconciliation dan settlement reports

**Batasan**: Tidak ada batasan akses

---

### 2. 🟡 Wakil Direktorat (Level Menengah-Tinggi)

**Deskripsi**: Pengawas operasional dengan akses monitoring dan approval tingkat tinggi

**Hak Akses:**
- ✅ **Monitoring dan Oversight**
  - View dashboard analytics lengkap
  - Monitor semua aktivitas operasional
  - Approval untuk kebijakan khusus
  - Override decisions dalam kasus tertentu

- ✅ **Manajemen Penyewa (Read-Only + Approval)**
  - View semua data penyewa
  - Approval untuk kasus-kasus khusus
  - Review dan approve termination
  - Handle escalated cases

- ✅ **Pelaporan Strategis**
  - Generate laporan untuk management
  - Akses financial reports
  - Occupancy dan revenue analytics
  - Export reports untuk presentasi

- ✅ **Manajemen Kebijakan**
  - Review dan approve perubahan tarif
  - Approval untuk diskon khusus
  - Policy exceptions approval

**Batasan:**
- ❌ Tidak bisa menghapus data historis
- ❌ Tidak bisa modify system configuration
- ❌ Tidak bisa create/delete admin users
- ❌ Tidak bisa access server management

---

### 3. 🟢 Admin (Level Operasional)

**Deskripsi**: Pengelola harian operasional rusunawa

**Hak Akses:**
- ✅ **Manajemen Penyewa**
  - CRUD data penyewa (kecuali delete permanent)
  - Verifikasi dokumen pendaftaran
  - Assignment kamar ke penyewa
  - Update status penyewa

- ✅ **Manajemen Kamar**
  - CRUD data kamar
  - Update status kamar (available/occupied/maintenance)
  - Upload foto dan update fasilitas
  - Set harga kamar

- ✅ **Manajemen Pembayaran**
  - Verifikasi pembayaran manual
  - Generate invoice dan tagihan
  - Update status pembayaran
  - Handle payment disputes

- ✅ **Sistem Notifikasi**
  - Send notifications ke penyewa
  - Broadcast announcements
  - Email reminders untuk pembayaran

- ✅ **Pelaporan Operasional**
  - Generate laporan harian/bulanan
  - Export data untuk keperluan operasional
  - Basic analytics dashboard

**Batasan:**
- ❌ Tidak bisa delete data pembayaran yang sudah completed
- ❌ Tidak bisa modify user roles
- ❌ Tidak bisa access financial configuration
- ❌ Tidak bisa approve kebijakan baru
- ❌ Limited access ke historical reports

---

### 4. 🔵 Penyewa (End User)

**Deskripsi**: Penghuni rusunawa dengan akses terbatas untuk self-service

**Hak Akses:**
- ✅ **Profile Management**
  - Update data personal (terbatas)
  - Change password
  - Upload foto profile
  - Update emergency contact

- ✅ **Pembayaran**
  - View tagihan aktif
  - Upload bukti pembayaran manual
  - Proses pembayaran online via Midtrans
  - Download receipt pembayaran

- ✅ **Informasi Kamar**
  - View detail kamar yang ditempati
  - View fasilitas dan amenities
  - Report issues/maintenance requests

- ✅ **Riwayat dan Notifikasi**
  - View history pembayaran
  - Receive notifications
  - View announcements

**Batasan:**
- ❌ Tidak bisa access data penyewa lain
- ❌ Tidak bisa modify data kamar
- ❌ Tidak bisa access laporan sistem
- ❌ Tidak bisa approve/reject apapun
- ❌ Read-only untuk semua data kecuali profile sendiri

---

## 🔒 Matrix Hak Akses Detail

| Fitur | Super Admin | Wakil Direktorat | Admin | Penyewa |
|-------|-------------|------------------|-------|---------|
| **User Management** |
| Create User | ✅ | ❌ | ❌ | ❌ |
| Edit User Roles | ✅ | ❌ | ❌ | ❌ |
| Delete User | ✅ | ❌ | ❌ | ❌ |
| Reset Password | ✅ | ✅ (escalated) | ✅ (penyewa only) | ✅ (self only) |
| **Tenant Management** |
| Create Tenant | ✅ | ❌ | ✅ | ❌ |
| Edit Tenant | ✅ | ✅ (approval) | ✅ | ✅ (self only) |
| Delete Tenant | ✅ | ✅ (approval) | ❌ | ❌ |
| View All Tenants | ✅ | ✅ | ✅ | ❌ |
| **Room Management** |
| Create Room | ✅ | ❌ | ✅ | ❌ |
| Edit Room | ✅ | ❌ | ✅ | ❌ |
| Delete Room | ✅ | ❌ | ✅ | ❌ |
| View Room Details | ✅ | ✅ | ✅ | ✅ (assigned only) |
| **Payment Management** |
| Process Payments | ✅ | ❌ | ✅ | ✅ (self only) |
| Verify Payments | ✅ | ✅ (escalated) | ✅ | ❌ |
| Generate Invoices | ✅ | ❌ | ✅ | ❌ |
| View Payment History | ✅ | ✅ | ✅ | ✅ (self only) |
| **Reporting** |
| Financial Reports | ✅ | ✅ | ✅ (limited) | ❌ |
| Occupancy Reports | ✅ | ✅ | ✅ | ❌ |
| Analytics Dashboard | ✅ | ✅ | ✅ (basic) | ✅ (personal) |
| Export Data | ✅ | ✅ | ✅ (limited) | ✅ (self only) |
| **System Configuration** |
| System Settings | ✅ | ❌ | ❌ | ❌ |
| Payment Gateway Config | ✅ | ❌ | ❌ | ❌ |
| Email Templates | ✅ | ❌ | ✅ (limited) | ❌ |
| Backup/Restore | ✅ | ❌ | ❌ | ❌ |

## 🛡️ Keamanan dan Compliance

### Authentication
- **JWT Token**: Semua session menggunakan JWT dengan expiry time
- **Password Policy**: Minimum 8 karakter, kombinasi huruf dan angka
- **Session Management**: Auto logout setelah idle 30 menit
- **Two-Factor Authentication**: Optional untuk admin level

### Authorization
- **Role-Based Access Control (RBAC)**: Setiap endpoint check role dan permission
- **Resource-Level Security**: Data isolation per user level
- **API Rate Limiting**: Prevent abuse dan brute force attacks

### Audit Trail
- **Activity Logging**: Semua aktivitas user dicatat dengan timestamp
- **Change Tracking**: History perubahan data critical
- **Access Monitoring**: Failed login attempts dan suspicious activities

### Data Privacy
- **Personal Data Protection**: Akses terbatas sesuai kebutuhan role
- **Data Masking**: Sensitive information di-mask untuk role tertentu
- **Encryption**: Data sensitive encrypted at rest dan in transit

## 🔄 Workflow Approval

### Escalation Matrix
```
Penyewa → Admin → Wakil Direktorat → Super Admin
```

### Approval Requirements
- **Pembayaran > 5 juta**: Perlu approval Wakil Direktorat
- **Diskon > 20%**: Perlu approval Wakil Direktorat
- **Termination Early**: Perlu approval Wakil Direktorat
- **Data Migration**: Perlu approval Super Admin
- **System Configuration**: Hanya Super Admin

## 📱 Device and Location Access

### Device Management
- **Multi-Device Login**: Diperbolehkan untuk penyewa, terbatas untuk admin
- **Device Registration**: Admin level memerlukan device approval
- **Geolocation**: Optional tracking untuk security purposes

### IP Whitelisting
- **Super Admin**: Akses dari IP terdaftar
- **Admin**: Flexible tapi monitored
- **Penyewa**: No restriction

---

*Hak akses ini dapat dikonfigurasi lebih detail oleh Super Admin sesuai kebutuhan organisasi.*
