# Diagram Aktivitas Admin - Sistem Rusunawa

Dokumen ini menyediakan diagram aktivitas untuk alur kerja **Admin** dan **Wakil Direktorat** dalam sistem manajemen Rusunawa (Rumah Susun Mahasiswa).

## Daftar Isi
1. [Autentikasi](#1-autentikasi)
   - [1.1 Registrasi Admin](#11-registrasi-admin)
   - [1.2 Login Admin](#12-login-admin)

2. [Dashboard & Analitik](#2-dashboard--analitik)
   - [2.1 Dashboard Admin](#21-dashboard-admin)
   - [2.2 Manajemen Analitik](#22-manajemen-analitik)

3. [Manajemen Penyewa](#3-manajemen-penyewa)
   - [3.1 Daftar & Detail Penyewa](#31-daftar--detail-penyewa)
   - [3.2 Riwayat Penyewa (Booking/Pembayaran/Dokumen)](#32-riwayat-penyewa-bookingpembayarandokumen)

4. [Manajemen Kamar](#4-manajemen-kamar)
   - [4.1 Operasi CRUD Kamar](#41-operasi-crud-kamar)
   - [4.2 Detail Kamar & Info Penghuni](#42-detail-kamar--info-penghuni)

5. [Manajemen Booking (Berbasis Role)](#5-manajemen-booking-berbasis-role)
   - [5.1 Akses Lihat-Saja Admin](#51-akses-lihat-saja-admin)
   - [5.2 Persetujuan Wakil Direktorat](#52-persetujuan-wakil-direktorat)

6. [Manajemen Pembayaran (Berbasis Role)](#6-manajemen-pembayaran-berbasis-role)
   - [6.1 Akses Lihat-Saja Admin](#61-akses-lihat-saja-admin)
   - [6.2 Verifikasi Wakil Direktorat](#62-verifikasi-wakil-direktorat)

7. [Manajemen Dokumen (Berbasis Role)](#7-manajemen-dokumen-berbasis-role)
   - [7.1 Akses Lihat-Saja Admin](#71-akses-lihat-saja-admin)
   - [7.2 Persetujuan Wakil Direktorat](#72-persetujuan-wakil-direktorat)

8. [Manajemen Issue](#8-manajemen-issue)
   - [8.1 Daftar Issue & Update Status](#81-daftar-issue--update-status)
   - [8.2 Penyelesaian Issue dengan Gambar](#82-penyelesaian-issue-dengan-gambar)

---

## 1. Autentikasi

### 1.1 Registrasi Admin

```mermaid
sequenceDiagram
    participant User
    participant Sistem
    participant Database
    participant RBAC_Service
    
    User->>Sistem: Akses Form Registrasi Admin
    Sistem->>User: Tampilkan Form Registrasi Admin
    User->>Sistem: Submit Data Admin (Email, Nama, Role: admin/wakil_direktorat)
    Sistem->>Sistem: Validasi Data Admin
    Sistem->>Database: Cek Keunikan Email
    Database->>Sistem: Hasil Validasi
    alt Data Valid
        Sistem->>RBAC_Service: Assign Role Permissions
        RBAC_Service->>Sistem: Role Ditetapkan
        Sistem->>Database: Buat Record Admin
        Database->>Sistem: Admin Berhasil Dibuat
        Sistem->>User: Registrasi Berhasil (Kredensial ditampilkan)
    else Data Tidak Valid
        Sistem->>User: Tampilkan Pesan Error
    end
```

### 1.2 Login Admin

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    participant JWT_Service
    participant RBAC_Service
    
    Admin/Wakil_Direktorat->>Sistem: Submit Kredensial Login
    Sistem->>Database: Validasi Kredensial
    Database->>Sistem: Data User & Role
    alt Kredensial Valid
        Sistem->>RBAC_Service: Ambil Permissions Role
        RBAC_Service->>Sistem: Set Permission
        Sistem->>JWT_Service: Generate Token dengan Role
        JWT_Service->>Sistem: JWT Token + Role Claims
        Sistem->>Admin/Wakil_Direktorat: Login Berhasil + Token
        
        alt Role: admin
            Sistem->>Admin/Wakil_Direktorat: Redirect ke Dashboard Admin (Lihat-Saja)
        else Role: wakil_direktorat
            Sistem->>Admin/Wakil_Direktorat: Redirect ke Dashboard Direktur (Akses Penuh)
        end
    else Kredensial Tidak Valid
        Sistem->>Admin/Wakil_Direktorat: Login Gagal
    end
```

---

## 2. Dashboard & Analitik

### 2.1 Dashboard Admin

```mermaid
sequenceDiagram
    participant Admin
    participant Sistem
    participant Database
    
    Admin->>Sistem: Akses Dashboard
    Sistem->>Sistem: Verifikasi Token Admin
    Sistem->>Database: Ambil Statistik Ringkasan
    Database->>Sistem: Return Stats (Kamar, Penyewa, Booking, Pembayaran)
    Sistem->>Database: Ambil Aktivitas Terbaru
    Database->>Sistem: Return Aktivitas
    Sistem->>Admin: Tampilkan Dashboard dengan Stats & Aktivitas
```

### 2.2 Manajemen Analitik

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    participant Chart_Service
    
    Admin/Wakil_Direktorat->>Sistem: Akses Halaman Analitik
    Sistem->>Database: Ambil Data Analitik
    Database->>Sistem: Return Data (Okupansi, Pendapatan, Issues)
    Sistem->>Chart_Service: Generate Charts
    Chart_Service->>Sistem: Data Chart
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Dashboard Analitik
    
    opt Export Laporan
        Admin/Wakil_Direktorat->>Sistem: Request Export
        Sistem->>Sistem: Generate Laporan
        Sistem->>Admin/Wakil_Direktorat: Download Laporan
    end
```

---

## 3. Manajemen Penyewa

### 3.1 Daftar & Detail Penyewa

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    
    Admin/Wakil_Direktorat->>Sistem: Akses Manajemen Penyewa
    Sistem->>Database: Ambil Daftar Penyewa
    Database->>Sistem: Return Data Penyewa
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Daftar Penyewa
    
    Admin/Wakil_Direktorat->>Sistem: Pilih Penyewa
    Sistem->>Database: Ambil Detail Penyewa
    Database->>Sistem: Return Info Lengkap Penyewa
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Profil Penyewa
```

### 3.2 Riwayat Penyewa (Booking/Pembayaran/Dokumen)

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    
    Admin/Wakil_Direktorat->>Sistem: Lihat Riwayat Penyewa
    Sistem->>Database: Ambil Riwayat Booking
    Database->>Sistem: Return Record Booking
    Sistem->>Database: Ambil Riwayat Pembayaran
    Database->>Sistem: Return Record Pembayaran
    Sistem->>Database: Ambil Riwayat Dokumen
    Database->>Sistem: Return Record Dokumen
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Riwayat Lengkap
```

---

## 4. Manajemen Kamar

### 4.1 Operasi CRUD Kamar

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    participant File_Storage
    
    alt Buat Kamar Baru
        Admin/Wakil_Direktorat->>Sistem: Buat Kamar Baru
        Sistem->>Admin/Wakil_Direktorat: Tampilkan Form Kamar
        Admin/Wakil_Direktorat->>Sistem: Submit Data Kamar + Gambar
        Sistem->>File_Storage: Upload Gambar Kamar
        File_Storage->>Sistem: URL Gambar
        Sistem->>Database: Buat Record Kamar
        Database->>Sistem: Kamar Berhasil Dibuat
        Sistem->>Admin/Wakil_Direktorat: Pesan Sukses
    else Update Kamar
        Admin/Wakil_Direktorat->>Sistem: Edit Kamar
        Sistem->>Database: Ambil Data Kamar
        Database->>Sistem: Return Info Kamar
        Sistem->>Admin/Wakil_Direktorat: Tampilkan Form Edit
        Admin/Wakil_Direktorat->>Sistem: Submit Update
        Sistem->>Database: Update Record Kamar
        Sistem->>Admin/Wakil_Direktorat: Update Berhasil
    else Hapus Kamar
        Admin/Wakil_Direktorat->>Sistem: Request Hapus Kamar
        Sistem->>Database: Cek Penyewa Aktif di Kamar
        Database->>Sistem: Status Okupansi Kamar
        alt Kamar Kosong (Tidak Ada Penyewa)
            Sistem->>Database: Cek Booking Aktif/Pending
            Database->>Sistem: Status Booking
            alt Tidak Ada Booking Aktif
                Sistem->>Database: Hapus Kamar
                Database->>Sistem: Kamar Berhasil Dihapus
                Sistem->>Admin/Wakil_Direktorat: Penghapusan Berhasil
            else Ada Booking Aktif/Pending
                Sistem->>Admin/Wakil_Direktorat: Tidak Bisa Hapus - Ada Booking Aktif/Pending
            end
        else Kamar Ditempati Penyewa
            Sistem->>Database: Ambil Data Penyewa Penghuni
            Database->>Sistem: Return Info Penyewa
            Sistem->>Admin/Wakil_Direktorat: Tidak Bisa Hapus - Kamar Ditempati oleh [Nama Penyewa]
        end
    end
```

### 4.2 Detail Kamar & Info Penghuni

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    
    Admin/Wakil_Direktorat->>Sistem: Lihat Detail Kamar
    Sistem->>Database: Ambil Informasi Kamar
    Database->>Sistem: Return Data Kamar
    Sistem->>Database: Ambil Informasi Penghuni
    Database->>Sistem: Return Data Penghuni
    Sistem->>Database: Ambil Gambar Kamar
    Database->>Sistem: Return URL Gambar
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Info Lengkap Kamar
```

---

## 5. Manajemen Booking (Berbasis Role)

### 5.1 Akses Lihat-Saja Admin

```mermaid
sequenceDiagram
    participant Admin
    participant Sistem
    participant Database
    participant RBAC_Service
    
    Admin->>Sistem: Akses Manajemen Booking
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: admin + Akses Lihat-Saja
    Sistem->>Database: Ambil Semua Booking
    Database->>Sistem: Return Daftar Booking
    Sistem->>Admin: Tampilkan Daftar Booking Read-Only (Tanpa Tombol Aksi)
    
    Admin->>Sistem: Lihat Detail Booking
    Sistem->>Database: Ambil Detail Booking
    Database->>Sistem: Return Info Booking
    Sistem->>Admin: Tampilkan Detail Booking Read-Only
    
    Note over Admin,RBAC_Service: RBAC mencegah aksi approval/modifikasi
```

### 5.2 Persetujuan Wakil Direktorat

```mermaid
sequenceDiagram
    participant Wakil_Direktorat
    participant Sistem
    participant Database
    participant RBAC_Service
    
    
    Wakil_Direktorat->>Sistem: Akses Manajemen Booking
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: wakil_direktorat + Otoritas Approval
    Sistem->>Database: Ambil Booking Pending
    Database->>Sistem: Return Booking Pending
    Sistem->>Wakil_Direktorat: Tampilkan Daftar Booking dengan Aksi Approval
    
    Wakil_Direktorat->>Sistem: Review Detail Booking
    Sistem->>Database: Ambil Info Lengkap Booking
    Database->>Sistem: Return Detail Booking
    Sistem->>Wakil_Direktorat: Tampilkan Booking untuk Keputusan Approval
    
    alt Setujui Booking
        Wakil_Direktorat->>Sistem: Submit Keputusan Approval
        Sistem->>RBAC_Service: Verifikasi Otoritas Approval
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Booking (Disetujui)
        Database->>Sistem: Status Terupdate
        
        Sistem->>Wakil_Direktorat: Approval Berhasil
    else Tolak Booking
        Wakil_Direktorat->>Sistem: Submit Penolakan + Alasan
        Sistem->>RBAC_Service: Verifikasi Otoritas Approval
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Booking (Ditolak)
        
        Sistem->>Wakil_Direktorat: Penolakan Berhasil
    end
```

---

## 6. Manajemen Pembayaran (Berbasis Role)

### 6.1 Akses Lihat-Saja Admin

```mermaid
sequenceDiagram
    participant Admin
    participant Sistem
    participant Database
    participant RBAC_Service
    
    Admin->>Sistem: Akses Manajemen Pembayaran
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: admin + Akses Lihat-Saja
    Sistem->>Database: Ambil Semua Pembayaran
    Database->>Sistem: Return Daftar Pembayaran
    Sistem->>Admin: Tampilkan Daftar Pembayaran Read-Only (Tanpa Tombol Aksi)
    
    Admin->>Sistem: Lihat Detail Pembayaran
    Sistem->>Database: Ambil Detail Pembayaran + Bukti
    Database->>Sistem: Return Info Pembayaran
    Sistem->>Admin: Tampilkan Detail Pembayaran Read-Only
    
    Note over Admin,RBAC_Service: RBAC mencegah aksi verifikasi/modifikasi
```

### 6.2 Verifikasi Wakil Direktorat

```mermaid
sequenceDiagram
    participant Wakil_Direktorat
    participant Sistem
    participant Database
    participant RBAC_Service
    participant File_Storage
    
    Wakil_Direktorat->>Sistem: Akses Manajemen Pembayaran
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: wakil_direktorat + Otoritas Verifikasi
    Sistem->>Database: Ambil Pembayaran Pending
    Database->>Sistem: Return Pembayaran Pending
    Sistem->>Wakil_Direktorat: Tampilkan Daftar Pembayaran dengan Aksi Verifikasi
    
    Wakil_Direktorat->>Sistem: Review Detail Pembayaran
    Sistem->>Database: Ambil Info Pembayaran
    Database->>Sistem: Return Data Pembayaran
    Sistem->>File_Storage: Ambil Bukti Pembayaran
    File_Storage->>Sistem: Return Gambar Bukti
    Sistem->>Wakil_Direktorat: Tampilkan Pembayaran untuk Keputusan Verifikasi
    
    alt Verifikasi Pembayaran
        Wakil_Direktorat->>Sistem: Submit Keputusan Verifikasi
        Sistem->>RBAC_Service: Verifikasi Otoritas Verifikasi
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Pembayaran (Terverifikasi)
        Database->>Sistem: Status Terupdate
        
        Sistem->>Wakil_Direktorat: Verifikasi Berhasil
    else Tolak Pembayaran
        Wakil_Direktorat->>Sistem: Submit Penolakan + Alasan
        Sistem->>RBAC_Service: Verifikasi Otoritas Verifikasi
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Pembayaran (Ditolak)
        
        Sistem->>Wakil_Direktorat: Penolakan Berhasil
    end
```

---

## 7. Manajemen Dokumen (Berbasis Role)

### 7.1 Akses Lihat-Saja Admin

```mermaid
sequenceDiagram
    participant Admin
    participant Sistem
    participant Database
    participant RBAC_Service
    participant File_Storage
    
    Admin->>Sistem: Akses Manajemen Dokumen
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: admin + Akses Lihat-Saja
    Sistem->>Database: Ambil Semua Dokumen
    Database->>Sistem: Return Daftar Dokumen
    Sistem->>Admin: Tampilkan Daftar Dokumen Read-Only (Tanpa Tombol Aksi)
    
    Admin->>Sistem: Lihat Detail Dokumen
    Sistem->>Database: Ambil Info Dokumen
    Database->>Sistem: Return Data Dokumen
    Sistem->>File_Storage: Ambil File Dokumen
    File_Storage->>Sistem: Return Dokumen
    Sistem->>Admin: Tampilkan Dokumen Read-Only
    
    Note over Admin,RBAC_Service: RBAC mencegah aksi approval/modifikasi
```

### 7.2 Persetujuan Wakil Direktorat

```mermaid
sequenceDiagram
    participant Wakil_Direktorat
    participant Sistem
    participant Database
    participant RBAC_Service
    participant File_Storage
    
    Wakil_Direktorat->>Sistem: Akses Manajemen Dokumen
    Sistem->>RBAC_Service: Cek Role & Permissions User
    RBAC_Service->>Sistem: Return Role: wakil_direktorat + Otoritas Approval
    Sistem->>Database: Ambil Dokumen Pending
    Database->>Sistem: Return Dokumen Pending
    Sistem->>Wakil_Direktorat: Tampilkan Daftar Dokumen dengan Aksi Approval
    
    Wakil_Direktorat->>Sistem: Review Dokumen
    Sistem->>Database: Ambil Info Dokumen
    Database->>Sistem: Return Data Dokumen
    Sistem->>File_Storage: Ambil File Dokumen
    File_Storage->>Sistem: Return Dokumen
    Sistem->>Wakil_Direktorat: Tampilkan Dokumen untuk Keputusan Approval
    
    alt Setujui Dokumen
        Wakil_Direktorat->>Sistem: Submit Keputusan Approval
        Sistem->>RBAC_Service: Verifikasi Otoritas Approval
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Dokumen (Disetujui)
        Database->>Sistem: Status Terupdate
        Sistem->>Wakil_Direktorat: Approval Berhasil
    else Tolak Dokumen
        Wakil_Direktorat->>Sistem: Submit Penolakan + Alasan
        Sistem->>RBAC_Service: Verifikasi Otoritas Approval
        RBAC_Service->>Sistem: Otoritas Dikonfirmasi
        Sistem->>Database: Update Status Dokumen (Ditolak)
        Sistem->>Wakil_Direktorat: Penolakan Berhasil
    end
```

---

## 8. Manajemen Issue

### 8.1 Daftar Issue & Update Status

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    
    
    Admin/Wakil_Direktorat->>Sistem: Akses Manajemen Issue
    Sistem->>Database: Ambil Semua Issue
    Database->>Sistem: Return Daftar Issue
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Daftar Issue
    
    Admin/Wakil_Direktorat->>Sistem: Lihat Detail Issue
    Sistem->>Database: Ambil Detail Issue
    Database->>Sistem: Return Info Issue
    Sistem->>Admin/Wakil_Direktorat: Tampilkan Detail Issue
    
    Admin/Wakil_Direktorat->>Sistem: Update Status Issue
    Sistem->>Database: Update Status Issue
    Database->>Sistem: Status Terupdate
    
    Sistem->>Admin/Wakil_Direktorat: Update Berhasil
```

### 8.2 Penyelesaian Issue dengan Gambar

```mermaid
sequenceDiagram
    participant Admin/Wakil_Direktorat
    participant Sistem
    participant Database
    participant File_Storage
    
    Admin/Wakil_Direktorat->>Sistem: Tandai Issue sebagai Selesai
    Sistem->>Admin/Wakil_Direktorat: Request Gambar Penyelesaian
    Admin/Wakil_Direktorat->>Sistem: Upload Gambar Penyelesaian + Catatan
    Sistem->>File_Storage: Simpan Gambar Penyelesaian
    File_Storage->>Sistem: URL Gambar
    Sistem->>Database: Update Issue (Selesai + Gambar)
    Database->>Sistem: Issue Terupdate
    Sistem->>Admin/Wakil_Direktorat: Penyelesaian Berhasil
```

---

## Catatan Integrasi Sistem

### Interaksi Utama Aktor-Sistem:
1. **Registrasi Admin**: Super Admin membuat akun admin baru dengan role spesifik (admin/wakil_direktorat)
2. **Role-Based Access Control**: Pemeriksaan RBAC eksplisit untuk semua operasi
   - **Role Admin**: Akses lihat-saja ke semua modul manajemen
   - **Role Wakil Direktorat**: Otoritas penuh untuk approval/verifikasi
3. **Alur Autentikasi**: Validasi berbasis JWT dengan permissions dan claims role
4. **Pemrosesan File**: Validasi, penyimpanan, dan pemeriksaan keamanan untuk semua upload
5. **Audit Trail**: Logging komprehensif semua aksi administratif

### Matriks Permission Role:
| Modul | Admin | Wakil Direktorat |
|--------|-------|------------------|
| Dashboard | Lihat | Lihat |
| Analitik | Lihat | Lihat + Export |
| Manajemen Penyewa | Lihat | Lihat |
| Manajemen Kamar | CRUD | CRUD |
| Manajemen Booking | Lihat Saja | Setujui/Tolak |
| Manajemen Pembayaran | Lihat Saja | Verifikasi/Tolak |
| Manajemen Dokumen | Lihat Saja | Setujui/Tolak |
| Manajemen Issue | Lihat + Update | Lihat + Update |

### Stack Teknologi:
- **Backend API**: endpoint localhost:8001/v1
- **Database**: PostgreSQL dengan dukungan transaksi
- **Autentikasi**: Berbasis JWT dengan permissions dan claims role
- **RBAC Service**: Validasi permission real-time
- **File Storage**: Penyimpanan lokal dengan validasi

### Fitur Keamanan:
- Role-based access control (RBAC) dengan pemeriksaan permission eksplisit
- Validasi dan sanitasi upload file
- Audit logging untuk semua aksi administratif
- Autentikasi berbasis JWT token dengan role claims
- Validasi input dan proteksi XSS
- Verifikasi otoritas sebelum aksi approval/penolakan

---

*Dokumentasi dibuat untuk Diagram Aktivitas Admin Rusunawa v1.0*  
*Terakhir diupdate: 29 Juni 2025*
