# 👨‍💼 Panduan Admin Sistem Rusunawa

## 📖 Selamat Datang, Admin!

Sebagai Admin Sistem Rusunawa, Anda bertanggung jawab untuk mengelola operasional harian sistem, termasuk manajemen penyewa, kamar, dan pembayaran. Panduan ini akan membantu Anda memahami semua fitur dan cara menggunakannya secara efektif.

## 🚀 Memulai

### Login ke Sistem
1. Akses sistem melalui URL: `http://localhost:3000` atau URL production
2. Masukkan username dan password admin Anda
3. Anda akan diarahkan ke Dashboard Admin

### Dashboard Overview
Dashboard admin menampilkan:
- **Statistik Cepat**: Total penyewa, kamar tersedia, pembayaran pending
- **Recent Activities**: Aktivitas terbaru dalam sistem
- **Quick Actions**: Shortcut untuk tugas-tugas umum
- **Notifications**: Notifikasi yang memerlukan perhatian

## 👥 Manajemen Penyewa

### 📝 Mengelola Pendaftaran Baru

#### Melihat Pendaftaran Pending
1. Navigasi ke **"Penyewa"** → **"Pendaftaran"**
2. Filter berdasarkan status: **"Pending Verification"**
3. Klik pada nama penyewa untuk melihat detail lengkap

#### Verifikasi Dokumen
1. **Review Dokumen Yang Diupload:**
   - KTP (wajib)
   - Kartu Keluarga (wajib) 
   - Surat Keterangan Kerja/Kuliah (wajib)
   - Dokumen pendukung lainnya

2. **Proses Verifikasi:**
   ```
   ✅ APPROVE: Jika semua dokumen lengkap dan valid
   ❌ REJECT: Jika ada dokumen yang tidak sesuai
   ```

3. **Memberikan Feedback:**
   - Untuk rejection: Berikan alasan yang jelas
   - Untuk approval: Lanjut ke tahap assignment kamar

#### Assignment Kamar
1. **Check Ketersediaan Kamar:**
   - Navigasi ke **"Kamar"** → **"Available Rooms"**
   - Filter berdasarkan preferensi penyewa (gender, tipe kamar)

2. **Assign Kamar:**
   - Pilih kamar yang sesuai
   - Klik **"Assign to Tenant"**
   - Pilih penyewa dari dropdown
   - Tentukan tanggal mulai sewa
   - Konfirmasi assignment

3. **Automated Notifications:**
   - Sistem otomatis mengirim email ke penyewa
   - Status penyewa berubah menjadi "Active"
   - Invoice pertama otomatis generated

### 📊 Monitoring Penyewa Aktif

#### Dashboard Penyewa
```
📍 Navigasi: Penyewa → Daftar Penyewa Aktif
```

**Informasi yang Ditampilkan:**
- Status pembayaran terkini
- Tanggal expired kontrak
- History pembayaran
- Issue reports (jika ada)

#### Update Status Penyewa
1. **Change Status:**
   - Active → Suspended (untuk kasus khusus)
   - Active → Terminated (untuk penghentian kontrak)

2. **Document Management:**
   - Request dokumen tambahan
   - Update data penyewa
   - Extend kontrak

### 🚨 Handling Issues
1. **Payment Issues:**
   - Follow up pembayaran terlambat
   - Verifikasi dispute pembayaran
   - Generate payment reminders

2. **Maintenance Requests:**
   - Review laporan kerusakan dari penyewa
   - Coordinate dengan maintenance team
   - Update status kamar jika diperlukan

## 🏠 Manajemen Kamar

### ➕ Menambah Kamar Baru

#### Input Data Kamar
1. Navigasi ke **"Kamar"** → **"Tambah Kamar"**
2. **Informasi Dasar:**
   ```
   - Nomor Kamar: [Wajib] 
   - Blok/Gedung: [Wajib]
   - Lantai: [Wajib]
   - Tipe: Single/Double/Triple
   - Gender: Male/Female/Mixed
   ```

3. **Detail Kamar:**
   ```
   - Luas: [m²]
   - Kapasitas: [orang]
   - Harga per bulan: [Rupiah]
   - Deposit: [Rupiah]
   ```

4. **Fasilitas:**
   - Centang fasilitas yang tersedia
   - AC, WiFi, Lemari, Meja, dsb.

#### Upload Foto Kamar
1. **Foto Requirements:**
   - Format: JPG, PNG
   - Max size: 5MB per foto
   - Minimum 3 foto (overview, bathroom, detail)

2. **Upload Process:**
   - Drag & drop atau browse files
   - Sistem otomatis compress foto
   - Preview sebelum save

#### Set Pricing
1. **Basic Pricing:**
   - Monthly rent
   - Security deposit
   - Utilities (jika tidak included)

2. **Special Rates:**
   - Early bird discount
   - Long-term discount
   - Seasonal pricing

### ✏️ Edit Data Kamar Existing

#### Update Informasi
1. Cari kamar melalui search atau filter
2. Klik **"Edit"** pada kamar yang diinginkan
3. Modify data yang diperlukan
4. **Save Changes**

#### Change Room Status
```
🟢 Available: Kamar siap ditempati
🔴 Occupied: Sedang ditempati
🟡 Maintenance: Sedang perbaikan
🔵 Reserved: Sudah di-booking
```

### 🧹 Maintenance Management
1. **Schedule Maintenance:**
   - Set kamar status ke "Maintenance"
   - Input estimasi selesai
   - Coordinate dengan maintenance team

2. **Maintenance Tracking:**
   - Monitor progress perbaikan
   - Update status secara real-time
   - Change back to "Available" when done

## 💰 Manajemen Pembayaran

### 📋 Verifikasi Pembayaran Manual

#### Review Upload Bukti Transfer
1. Navigasi ke **"Pembayaran"** → **"Pending Verification"**
2. **Check Detail Pembayaran:**
   - Nominal transfer
   - Tanggal transfer
   - Bank tujuan
   - Reference number

3. **Verify Bukti Transfer:**
   ```
   ✅ APPROVE: Jika bukti valid dan amount sesuai
   ❌ REJECT: Jika ada ketidaksesuaian
   ```

#### Cross-check dengan Bank Statement
1. **Manual Verification Process:**
   - Check bank statement
   - Verify amount dan tanggal
   - Confirm reference number

2. **Approval Process:**
   - Klik **"Approve Payment"**
   - Sistem otomatis update status
   - Generate receipt untuk penyewa

### 🧾 Generate Invoice dan Tagihan

#### Monthly Billing
1. **Auto-Generated Invoices:**
   - Sistem otomatis generate setiap tanggal 1
   - Include monthly rent + utilities
   - Send via email ke penyewa

2. **Manual Invoice Creation:**
   ```
   Navigasi: Pembayaran → Generate Invoice
   ```
   - Pilih penyewa
   - Set amount dan due date
   - Add description/notes
   - Send invoice

#### Special Charges
1. **Additional Fees:**
   - Late payment charges
   - Damage compensation
   - Utility overuse charges

2. **Discount Application:**
   - Early payment discount
   - Loyalty discount
   - Special case discounts

### 📈 Payment Reporting
1. **Daily Reports:**
   - Payment received today
   - Outstanding payments
   - Failed transactions

2. **Monthly Reconciliation:**
   - Total revenue per month
   - Outstanding receivables
   - Payment method breakdown

## 🔔 Sistem Notifikasi

### 📧 Email Management

#### Automated Emails
Sistem otomatis mengirim email untuk:
- Welcome message untuk penyewa baru
- Payment reminders (7 hari, 3 hari, 1 hari sebelum due)
- Payment confirmations
- Status changes

#### Manual Email Broadcast
1. **Send Announcement:**
   ```
   Navigasi: Notifikasi → Broadcast Email
   ```
   - Select recipients (All/Specific groups)
   - Compose subject dan message
   - Schedule atau send immediately

2. **Email Templates:**
   - Use predefined templates
   - Customize with variables
   - Preview before sending

### 🔔 In-App Notifications
1. **Push Notifications:**
   - Real-time updates via WebSocket
   - Bell icon dengan counter
   - Mark as read functionality

2. **Notification Types:**
   - Payment received
   - New tenant registration
   - Maintenance requests
   - System alerts

## 📊 Reporting dan Analytics

### 📈 Dashboard Analytics

#### Key Performance Indicators (KPIs)
- **Occupancy Rate**: Persentase kamar terisi
- **Revenue**: Total pendapatan bulanan
- **Collection Rate**: Persentase pembayaran tepat waktu
- **Tenant Satisfaction**: Rating kepuasan penyewa

#### Real-time Metrics
1. **Today's Statistics:**
   - New registrations
   - Payments received
   - Issues reported
   - Rooms available

2. **Monthly Trends:**
   - Revenue growth
   - Occupancy trends
   - Payment patterns

### 📋 Generate Reports

#### Operational Reports
1. **Occupancy Report:**
   ```
   Navigasi: Reports → Occupancy
   ```
   - Filter by date range
   - Filter by building/floor
   - Export to Excel/PDF

2. **Payment Report:**
   ```
   Navigasi: Reports → Payments
   ```
   - Outstanding payments
   - Payment history
   - Revenue analysis

#### Custom Reports
1. **Report Builder:**
   - Select data fields
   - Apply filters
   - Choose output format
   - Schedule automatic generation

2. **Export Options:**
   - PDF for presentations
   - Excel for analysis
   - CSV for data processing

## 🛠️ Fitur Lanjutan

### 🔍 Search dan Filter

#### Advanced Search
1. **Tenant Search:**
   - By name, ID, room number
   - By status, registration date
   - By payment status

2. **Room Search:**
   - By availability, type, price range
   - By facilities, building
   - By occupancy status

#### Smart Filters
- Combine multiple criteria
- Save filter presets
- Quick filter shortcuts

### 📱 Mobile Responsiveness
- Dashboard optimized untuk mobile
- Touch-friendly interface
- Offline capability untuk basic functions

### 🔄 Batch Operations
1. **Bulk Actions:**
   - Update multiple records
   - Send bulk notifications
   - Generate multiple invoices

2. **Data Import/Export:**
   - Import tenant data from Excel
   - Export reports in various formats
   - Backup/restore capabilities

## 🚨 Troubleshooting

### Common Issues

#### Problem: Payment tidak ter-update otomatis
**Solution:**
1. Check Midtrans webhook configuration
2. Verify network connectivity
3. Manual sync from payment gateway

#### Problem: Email tidak terkirim
**Solution:**
1. Check SMTP configuration
2. Verify email templates
3. Check spam folder penerima

#### Problem: Upload foto gagal
**Solution:**
1. Check file size (max 5MB)
2. Verify file format (JPG/PNG)
3. Check server storage space

### Contact Support
- **Internal IT**: Untuk technical issues
- **Super Admin**: Untuk permission/access issues
- **System Admin**: Untuk configuration changes

## 📚 Tips dan Best Practices

### 💡 Daily Routine
1. **Morning Check:**
   - Review overnight activities
   - Check pending verifications
   - Monitor payment status

2. **Midday Tasks:**
   - Process pending approvals
   - Respond to tenant inquiries
   - Update room statuses

3. **End of Day:**
   - Generate daily reports
   - Plan tomorrow's tasks
   - Backup important data

### ⚡ Efficiency Tips
1. **Keyboard Shortcuts:**
   - `Ctrl + K`: Quick search
   - `Ctrl + N`: New record
   - `Ctrl + S`: Save changes

2. **Bookmarks:**
   - Save frequently used filters
   - Create dashboard shortcuts
   - Pin important reports

3. **Automation:**
   - Set up automatic reminders
   - Use bulk operations
   - Schedule regular reports

---

*Panduan ini akan terus diperbarui seiring dengan pengembangan fitur baru. Pastikan selalu menggunakan versi terbaru.*
