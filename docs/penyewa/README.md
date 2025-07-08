# 📋 Dokumentasi Lengkap Alur Penyewa (Tenant Flow) - Sistem Rusunawa

## 🎯 Overview Sistem

Dokumentasi ini menjelaskan secara komprehensif semua alur yang dilalui oleh penyewa (tenant) dalam sistem Rusunawa, dari registrasi hingga pengelolaan invoice dan pembayaran. Sistem menggunakan arsitektur microservices modern dengan teknologi terdepan.

## 🏗️ Arsitektur Teknologi

### Frontend Stack
- **React.js 18** - Modern UI framework
- **Chakra UI** - Component library untuk UI consistency  
- **React Router 6** - Client-side routing
- **React Leaflet** - Interactive maps dengan PostGIS integration
- **Context API** - State management untuk authentication

### Backend Stack  
- **Go (Golang)** - High-performance backend services
- **gRPC + Protobuf** - Efficient inter-service communication
- **REST Gateway** - HTTP/JSON API layer
- **JWT Authentication** - Stateless authentication
- **PostgreSQL + PostGIS** - Spatial database dengan geographic calculations

### Payment & External Integration
- **Midtrans** - Payment gateway untuk Indonesia
- **Manual Payment** - Upload bukti transfer dengan verification
- **Email Service** - SMTP untuk email verification dan notifications

---

## 📚 Daftar Dokumentasi Lengkap

### 🔐 **1. Alur Registrasi & Autentikasi**
- [01-registrasi-flow-detail.md](./01-registrasi-flow-detail.md)
- [02-login-auth-flow-detail.md](./02-login-auth-flow-detail.md)

### 🏠 **2. Alur Pemilihan & Booking Kamar**
- [03-booking-room-flow-detail.md](./03-booking-room-flow-detail.md)
- [04-payment-flow-detail.md](./04-payment-flow-detail.md)

### 📄 **3. Alur Upload & Verifikasi Dokumen**
- [05-document-upload-flow-detail.md](./05-document-upload-flow-detail.md)

### 🧾 **4. Alur Generate & Manajemen Invoice**
- [06-invoice-management-flow-detail.md](./06-invoice-management-flow-detail.md)

---

## ✅ Checklist Flow Penyewa Sudah Tercover

| Flow                        | Status   | File Dokumentasi                      |
|-----------------------------|----------|---------------------------------------|
| Registrasi Penyewa          | ✅       | 01-registrasi-flow-detail.md          |
| Login & Autentikasi         | ✅       | 02-login-auth-flow-detail.md          |
| Pemilihan & Booking Kamar   | ✅       | 03-booking-room-flow-detail.md        |
| Pembayaran                  | ✅       | 04-payment-flow-detail.md             |
| Upload & Verifikasi Dokumen | ✅       | 05-document-upload-flow-detail.md     |
| Generate & Manajemen Invoice| ✅       | 06-invoice-management-flow-detail.md  |

---

## 🧠 Catatan Algoritma & Teknologi
- Semua algoritma dan endpoint sudah dijelaskan di masing-masing file.
- Tidak ada flow admin/user, hanya penyewa.
- Semua endpoint: prefix `/v1` dan JWT wajib.
- Algoritma penting: PostGIS (registrasi), dynamic pricing, DB trigger sinkronisasi status, validasi dokumen, dsb.

---

## 🚦 Saran Validasi
- Jika ada flow baru, tambahkan file baru di folder ini.
- Pastikan semua edge case dan error handling sudah dijelaskan.

---

Honey, semua flow penyewa sudah terdokumentasi lengkap dan terpisah, siap untuk developer dan audit!
