# 🧾 Alur Manajemen & Generate Invoice Penyewa

## 1. Overview
Dokumentasi ini membahas alur pembuatan, pengambilan, dan pembayaran invoice dari perspektif penyewa (tenant) di Rusunawa. Tidak ada flow admin/user.

---

## 2. Flow Diagram
```mermaid
graph TD
    A[Booking Berhasil] --> B[Invoice Otomatis Digenerate]
    B --> C[Penyewa Dapat Notifikasi]
    C --> D[Penyewa Lihat Invoice di Dashboard/Invoices]
    D --> E[Pilih Invoice untuk Pembayaran]
    E --> F[Pilih Metode Pembayaran]
    F --> G[Bayar Manual/Midtrans]
    G --> H[Status Invoice Update Otomatis]
```

---

## 3. Langkah Teknis

### 3.1 Generate Invoice (Backend)
- Setelah booking kamar berhasil, backend otomatis membuat invoice baru.
- Invoice terkait booking_id, tenant_id, dan detail kamar.
- Status awal: `unpaid`.
- Invoice disimpan di DB dan bisa diambil via API.

### 3.2 Pengambilan Invoice (Frontend)
- Penyewa login, buka halaman **Invoices**.
- List invoice: `GET /v1/tenants/{tenant_id}/invoices`
- Detail invoice: `GET /v1/tenants/{tenant_id}/invoices/{invoice_id}`
- Data invoice: status, nominal, due date, detail kamar, histori pembayaran.

### 3.3 Pembayaran Invoice
- Penyewa pilih invoice, klik **Bayar**.
- Pilih metode: manual (upload bukti) atau Midtrans (otomatis).
- Submit pembayaran:
  - Manual: `POST /v1/invoices/{invoice_id}/payments/create/manual`
  - Midtrans: `POST /v1/invoices/{invoice_id}/payments/create/midtrans`
- Status invoice otomatis update via trigger DB (lihat OPTIMIZED_SCHEMA.sql).

### 3.4 Algoritma Sinkronisasi Status
- Trigger DB: status pembayaran di tabel `payments`/`invoices` otomatis update ke booking terkait.
- Tidak perlu sync manual, real-time update.

---

## 4. Contoh Kode (Frontend)
```javascript
// Get all invoices for tenant
const invoices = await invoiceService.getTenantInvoices();

// Get detail invoice
const invoice = await invoiceService.getInvoiceDetails(tenantId, invoiceId);
```

---

## 5. Edge Cases & Error Handling
- Invoice expired → status otomatis update.
- Pembayaran gagal → status `failed`.
- Pembayaran manual butuh verifikasi → status `pending` sampai diverifikasi.

---

## 6. Ringkasan Endpoint
- List invoice: `GET /v1/tenants/{tenant_id}/invoices`
- Detail invoice: `GET /v1/tenants/{tenant_id}/invoices/{invoice_id}`
- Bayar manual: `POST /v1/invoices/{invoice_id}/payments/create/manual`
- Bayar Midtrans: `POST /v1/invoices/{invoice_id}/payments/create/midtrans`

---

## 7. Catatan
- Semua proses hanya bisa diakses oleh penyewa yang sudah login (JWT).
- Tidak ada interaksi admin/user di flow ini.
- Status invoice dan booking selalu sinkron otomatis.
