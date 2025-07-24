# 🔄 Alur Kerja Sistem Rusunawa

## 📖 Gambaran Umum

Sistem Rusunawa mengelola seluruh siklus hidup penyewaan rusunawa, mulai dari pendaftaran hingga pembayaran dan pelaporan. Berikut adalah alur kerja utama dalam sistem.

## 🎯 Alur Kerja Utama

### 1. 📝 Proses Pendaftaran Penyewa

```mermaid
flowchart TD
    A[Calon Penyewa Mengakses Sistem] --> B[Mengisi Formulir Pendaftaran]
    B --> C[Upload Dokumen Persyaratan]
    C --> D[Submit Aplikasi]
    D --> E{Verifikasi Admin}
    E -->|Ditolak| F[Notifikasi Penolakan + Alasan]
    E -->|Disetujui| G[Status: Menunggu Kamar]
    F --> B
    G --> H[Kamar Tersedia?]
    H -->|Ya| I[Admin Assign Kamar]
    H -->|Tidak| J[Masuk Waiting List]
    I --> K[Notifikasi Penyewa]
    J --> L[Notifikasi saat Kamar Tersedia]
    L --> I
```

**Langkah Detail:**

1. **Pendaftaran Awal**
   - Calon penyewa mengakses halaman pendaftaran
   - Mengisi data personal lengkap
   - Upload dokumen persyaratan (KTP, KK, Surat Keterangan)

2. **Verifikasi Dokumen**
   - Admin mereview dokumen yang diupload
   - Melakukan verifikasi kelengkapan dan keaslian
   - Memberikan approval atau rejection dengan alasan

3. **Assignment Kamar**
   - Sistem mengecek ketersediaan kamar
   - Admin melakukan assignment berdasarkan preferensi dan ketersediaan
   - Penyewa mendapat notifikasi assignment

### 2. 💰 Proses Pembayaran

```mermaid
flowchart TD
    A[Penyewa Masuk ke Dashboard] --> B[Lihat Tagihan Aktif]
    B --> C{Ada Tagihan?}
    C -->|Tidak| D[Tidak Ada Aksi Diperlukan]
    C -->|Ya| E[Pilih Metode Pembayaran]
    E --> F{Metode?}
    F -->|Manual| G[Upload Bukti Transfer]
    F -->|Online| H[Proses via Midtrans]
    G --> I[Admin Verifikasi Manual]
    H --> J[Gateway Processing]
    I -->|Ditolak| K[Notifikasi + Upload Ulang]
    I -->|Disetujui| L[Status: Lunas]
    J -->|Gagal| M[Notifikasi Kegagalan]
    J -->|Berhasil| L
    L --> N[Update Saldo & Dashboard]
    K --> G
    M --> E
```

**Langkah Detail:**

1. **Pembayaran Manual**
   - Penyewa transfer ke rekening yang ditentukan
   - Upload bukti transfer melalui sistem
   - Admin verifikasi dan approve pembayaran

2. **Pembayaran Online**
   - Integrasi dengan Midtrans payment gateway
   - Support multiple payment methods (VA, Credit Card, E-wallet)
   - Auto-verification untuk pembayaran sukses

### 3. 🏠 Manajemen Kamar

```mermaid
flowchart TD
    A[Admin/Super Admin] --> B[Kelola Data Kamar]
    B --> C[CRUD Operations]
    C --> D[Tambah Kamar Baru]
    C --> E[Edit Data Kamar]
    C --> F[Hapus Kamar]
    C --> G[Update Status]
    D --> H[Input Detail Kamar]
    E --> I[Modify Existing Data]
    F --> J{Kamar Kosong?}
    G --> K[Available/Occupied/Maintenance]
    J -->|Ya| L[Konfirmasi Hapus]
    J -->|Tidak| M[Error: Kamar Sedang Ditempati]
    H --> N[Upload Foto Kamar]
    N --> O[Set Harga & Fasilitas]
    O --> P[Publish Kamar]
```

### 4. 📊 Sistem Pelaporan

```mermaid
flowchart TD
    A[User dengan Akses Laporan] --> B[Akses Dashboard Analytics]
    B --> C[Pilih Jenis Laporan]
    C --> D[Laporan Keuangan]
    C --> E[Laporan Okupansi]
    C --> F[Laporan Penyewa]
    D --> G[Filter Periode]
    E --> H[Filter Kamar/Blok]
    F --> I[Filter Status/Kategori]
    G --> J[Generate Report]
    H --> J
    I --> J
    J --> K[Export ke PDF/Excel]
    K --> L[Download/Email Report]
```

## 🔔 Sistem Notifikasi

### Real-time Notifications

1. **WebSocket Integration**
   - Notifikasi real-time untuk perubahan status
   - Update dashboard tanpa refresh

2. **Email Notifications**
   - Konfirmasi pendaftaran
   - Status pembayaran
   - Reminder pembayaran
   - Assignment kamar

3. **In-App Notifications**
   - Bell icon dengan counter notifikasi
   - History notifikasi
   - Mark as read functionality

## 🔄 Status Flow

### Status Penyewa
```
Pendaftaran → Verifikasi → Menunggu Kamar → Aktif → Terminated
```

### Status Pembayaran
```
Pending → Processing → Verified → Completed
```

### Status Kamar
```
Available → Reserved → Occupied → Maintenance → Available
```

## ⚡ Fitur Automation

1. **Auto-Assignment**
   - Otomatis assign kamar when available
   - Priority based on registration date

2. **Payment Reminders**
   - Auto-email sebelum due date
   - Escalation untuk overdue payments

3. **Document Expiry Tracking**
   - Alert untuk dokumen yang akan expired
   - Reminder untuk renewal

## 🛡️ Security & Audit Trail

1. **User Activity Logging**
   - Semua aktivitas user dicatat
   - Timestamp dan IP address tracking

2. **Data Encryption**
   - Sensitive data encrypted at rest
   - JWT token untuk authentication

3. **Role-based Access Control**
   - Permission-based feature access
   - Data isolation per role

---

*Alur kerja ini dapat disesuaikan berdasarkan kebijakan institusi dan kebutuhan operasional.*
