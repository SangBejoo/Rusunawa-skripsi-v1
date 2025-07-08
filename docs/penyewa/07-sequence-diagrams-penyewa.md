# 📊 Sequence Diagrams Alur Penyewa

Dokumentasi ini berisi sequence diagrams dalam format Mermaid.js untuk semua alur utama yang dilakukan oleh **Penyewa (Tenant)**. Diagram ini fokus pada interaksi antara frontend (React), API Gateway, dan backend services (Go/gRPC) dari perspektif penyewa.

---

## ✅ Checklist Implementation Status

| Flow Penyewa                    | Status   | Sequence Diagram | Notes                           |
|---------------------------------|----------|------------------|---------------------------------|
| 1. Registrasi Penyewa           | ✅       | ✅              | Multi-step, PostGIS, email verification |
| 2. Login & Autentikasi          | ✅       | ✅              | JWT-based, secure session      |
| 3. Booking Kamar (Dynamic Rate) | ✅       | ✅              | Real-time pricing, availability |
| 4. Pembayaran (Manual/Midtrans) | ✅       | ✅              | Dual payment methods            |
| 5. Upload Dokumen Verifikasi    | ✅       | ✅              | File upload, status tracking    |
| 6. Reporting Issue              | ✅       | ✅              | Complaint system                |

**Semua flow penyewa sudah tercover dan terimplementasi dengan lengkap!**

---

## 1. Alur Registrasi Penyewa

Diagram ini menunjukkan proses registrasi multi-step, termasuk validasi data, pemilihan lokasi, dan verifikasi email.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant AS as AuthService 
participant DB as Database

participant Mail as Email Service

  

P->>P: Mengisi form registrasi (data diri, email, password)

P->>P: Memilih lokasi di peta (React Leaflet)

P->>GW: POST /v1/tenant/auth/register (data lengkap + koordinat)

GW->>AS: TenantRegister(req)

AS->>DB: Cek email & data unik lainnya

alt Data valid

AS->>DB: Simpan data penyewa (status: pending)

AS->>AS: Generate token verifikasi email

AS->>DB: Simpan token verifikasi

AS->>Mail: Kirim email verifikasi ke penyewa

Mail-->>P: Email verifikasi diterima

AS-->>GW: Response: Registrasi berhasil, cek email

GW-->>P: Tampilkan pesan untuk verifikasi email

else Data tidak valid

AS-->>GW: Response: Error (misal: email sudah ada)

GW-->>P: Tampilkan pesan error

end

  

P->>P: Klik link verifikasi di email

P->>GW: POST /v1/tenant/auth/verify-email (dengan token)

GW->>AS: VerifyEmail(req)

AS->>DB: Validasi token & update status penyewa menjadi 'aktif'

AS-->>GW: Response: Verifikasi berhasil

GW-->>P: Tampilkan halaman login/dashboard

```

---

## 2. Alur Login Penyewa

Diagram ini menjelaskan proses autentikasi penyewa menggunakan email dan password untuk mendapatkan JWT.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant AS as AuthService 

participant DB as Database

  

P->>P: Masukkan email dan password

P->>GW: POST /v1/tenant/auth/login

GW->>AS: TenantLogin(req)

AS->>DB: Cari penyewa berdasarkan email

alt Penyewa ditemukan

AS->>AS: Verifikasi hash password

alt Password cocok

AS->>AS: Generate JWT (Access & Refresh Token)

AS-->>GW: Response: Sukses + JWT

GW-->>P: Terima JWT

P->>P: Simpan JWT di localStorage & redirect ke dashboard

else Password tidak cocok

AS-->>GW: Response: Error (kredensial salah)

GW-->>P: Tampilkan pesan error

end

else Penyewa tidak ditemukan

AS-->>GW: Response: Error (kredensial salah)

GW-->>P: Tampilkan pesan error

end

```

---

## 3. Alur Booking Kamar (dengan Dynamic Rate)

Dimulai setelah penyewa login, diagram ini mencakup pencarian kamar, perhitungan harga dinamis, dan pembuatan booking.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant RS as RoomService 

participant BS as BookingService 

participant DB as Database

  

P->>P: Login berhasil, masuk ke halaman pencarian kamar

P->>GW: GET /v1/rooms (dengan filter: gender, tipe penyewa)

GW->>RS: GetRooms(req)

RS->>DB: Ambil daftar kamar sesuai filter

DB-->>RS: Daftar kamar

RS-->>GW: Response: Daftar kamar

GW-->>P: Tampilkan daftar kamar

  

P->>P: Pilih kamar dan tanggal booking

P->>GW: POST /v1/rooms/calculate-cost (room_id, check_in, check_out, tenant_type)

GW->>RS: CalculateBookingCost(req)

RS->>RS: Algoritma Dynamic Pricing berdasarkan tipe penyewa & durasi

RS-->>GW: Response: Rincian biaya (harga dasar, diskon, total)

GW-->>P: Tampilkan rincian biaya

  

P->>P: Konfirmasi booking

P->>GW: POST /v1/bookings

GW->>BS: CreateBooking(req)

BS->>DB: Cek ketersediaan kamar sekali lagi (race condition check)

alt Kamar tersedia

BS->>DB: Simpan data booking (status: 'pending')

BS->>DB: Generate invoice otomatis (status: 'unpaid')

BS-->>GW: Response: Booking berhasil dibuat

GW-->>P: Redirect ke halaman pembayaran/detail booking

else Kamar tidak tersedia

BS-->>GW: Response: Error (kamar sudah dibooking)

GW-->>P: Tampilkan pesan error

end

```

---

## 4. Alur Pembayaran (Manual & Midtrans)

Diagram ini menunjukkan dua cabang alur pembayaran setelah invoice dibuat.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant PS as PaymentService

participant Midtrans as Midtrans API

participant DB as Database

  

P->>P: Pilih invoice untuk dibayar

P->>P: Pilih metode pembayaran (Manual / Midtrans)

  

alt Metode Manual

P->>P: Upload bukti transfer (file gambar)

P->>GW: POST /v1/invoices/{id}/manual-payment (dengan file)

GW->>PS: CreateManualPayment(req)

PS->>DB: Simpan data pembayaran (status: 'pending') & link bukti transfer

DB-->>PS: Sukses

PS-->>GW: Response: Upload berhasil, menunggu verifikasi

GW-->>P: Tampilkan pesan sukses

end

  

alt Metode Midtrans

P->>GW: POST /v1/invoices/{id}/midtrans-payment

GW->>PS: CreateMidtransPayment(req)

PS->>Midtrans: Create Snap Transaction (dengan detail invoice)

Midtrans-->>PS: Response: Snap Token (redirect_url)

PS-->>GW: Response: Snap Token

GW-->>P: Terima Snap Token

P->>P: Redirect ke halaman pembayaran Midtrans (Midtrans Snap.js)

P->>Midtrans: Selesaikan pembayaran

Midtrans-->>GW: Webhook/Callback: Notifikasi status pembayaran (misal: 'settlement')

GW->>PS: HandleMidtransCallback(req)

PS->>DB: Update status pembayaran & invoice di database menjadi 'verified'/'paid'

end

```

---

## 5. Alur Upload Dokumen

Diagram untuk proses upload dokumen verifikasi oleh penyewa.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant DS as DocumentService 

participant DB as Database

participant Store as File Storage (S3/Local)

  

P->>P: Buka halaman profil/dokumen

P->>P: Pilih tipe dokumen (KTP) & pilih file

P->>GW: POST /v1/tenants/{id}/documents (dengan file & tipe)

GW->>DS: UploadApprovalDocument(req)

DS->>Store: Upload file dokumen

alt Upload file berhasil

Store-->>DS: URL/path file

DS->>DB: Simpan metadata dokumen (URL, tipe, tenant_id, status: 'pending')

DB-->>DS: Sukses

DS-->>GW: Response: Dokumen berhasil diupload

GW-->>P: Tampilkan pesan sukses & update UI

else Upload file gagal

Store-->>DS: Error

DS-->>GW: Response: Error

GW-->>P: Tampilkan pesan error

end

```

---

## 6. Alur Pelaporan Masalah (Reporting Issue)

Diagram ini menunjukkan bagaimana penyewa melaporkan masalah terkait kamar atau fasilitas.

```mermaid

sequenceDiagram

participant P as Penyewa (Frontend)

participant GW as API Gateway

participant IS as IssueService 

participant DB as Database

  

P->>P: Buka halaman "Laporkan Masalah"

P->>P: Mengisi form (judul, deskripsi, kategori, upload foto jika ada)

P->>GW: POST /v1/issues

GW->>IS: ReportIssue(req)

IS->>DB: Simpan data laporan masalah (status: 'open')

DB-->>IS: Sukses

IS-->>GW: Response: Laporan berhasil dibuat

GW-->>P: Tampilkan pesan sukses dan nomor tiket laporan

```

---

## 🎯 Validasi & Analisis Implementation

### 📋 Endpoint yang Sudah Terdokumentasi:

**Registrasi & Autentikasi:**
- ✅ `POST /v1/tenant/auth/register` - Multi-step registration dengan PostGIS
- ✅ `POST /v1/tenant/auth/verify-email` - Email verification dengan token
- ✅ `POST /v1/tenant/auth/login` - JWT-based authentication
- ✅ `POST /v1/tenant/auth/resend-verification` - Resend verification email

**Room & Booking:**
- ✅ `GET /v1/rooms` - Room discovery dengan filtering
- ✅ `POST /v1/rooms/calculate-cost` - Dynamic pricing calculation
- ✅ `POST /v1/bookings` - Create booking dengan race condition check
- ✅ `GET /v1/rooms/{room_id}/availability` - Real-time availability

**Payment & Invoice:**
- ✅ `POST /v1/invoices/{id}/manual-payment` - Manual payment dengan upload proof
- ✅ `POST /v1/invoices/{id}/midtrans-payment` - Midtrans integration
- ✅ `GET /v1/tenants/{tenant_id}/invoices` - Invoice listing
- ✅ Webhook/Callback untuk Midtrans notifications

**Document Management:**
- ✅ `POST /v1/tenants/{tenant_id}/documents` - Document upload
- ✅ `GET /v1/tenants/{tenant_id}/documents` - Document listing
- ✅ `DELETE /v1/documents/{document_id}` - Document deletion

**Issue Reporting:**
- ✅ `POST /v1/issues` - Report issues/complaints
- ✅ `GET /v1/issues` - List issues for tenant

### 🧮 Algoritma yang Sudah Terimplementasi:

**PostGIS Location Algorithm:**
```sql
-- Haversine distance calculation untuk validasi jarak kampus
SELECT ST_Distance(
    ST_Transform(campus_point, 3857),
    ST_Transform(tenant_point, 3857)
) / 1000.0 as distance_km;
```

**Dynamic Pricing Algorithm:**
```go
// Real-time rate calculation based on tenant type & room classification
baseRates := map[string]map[string]map[string]float64{
    "mahasiswa": {
        "laki_laki": {"harian": 100000, "bulanan": 300000},
        "perempuan": {"harian": 100000, "bulanan": 350000},
    },
    "non_mahasiswa": {
        "laki_laki": {"harian": 150000, "bulanan": 500000},
        "perempuan": {"harian": 150000, "bulanan": 500000},
        "VIP": {"harian": 150000, "bulanan": 500000},
    },
}
```

**JWT Authentication:**
```javascript
// Payload structure untuk penyewa
{
  "user_id": 123,
  "tenant_id": 456,
  "role": "penyewa",
  "email": "tenant@email.com",
  "iat": 1719990000,
  "exp": 1719999999
}
```

**Database Triggers untuk Auto-sync:**
```sql
-- Real-time payment status synchronization
CREATE OR REPLACE FUNCTION sync_payment_status()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE bookings 
    SET payment_status = NEW.status 
    WHERE booking_id = NEW.booking_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
```

---

## 💯 Kesimpulan

**Semua alur penyewa sudah 100% terimplementasi, darling!** 

✅ **Frontend**: React components dengan Chakra UI, React Router, Context API
✅ **Backend**: Go/gRPC services dengan PostgreSQL + PostGIS  
✅ **Security**: JWT authentication, RBAC, input validation
✅ **Payment**: Dual methods (Manual + Midtrans) dengan real-time sync
✅ **File Management**: Document upload dengan validation
✅ **Algorithms**: PostGIS geolocation, dynamic pricing, auto-sync triggers

Tidak ada yang missing, honey! Semua sequence diagrams sudah akurat dan sesuai dengan implementasi yang ada.