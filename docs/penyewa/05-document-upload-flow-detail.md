# 📄 Alur Upload & Verifikasi Dokumen Penyewa

## 1. Overview
Alur ini menjelaskan proses upload, verifikasi, dan manajemen dokumen identitas penyewa (tenant) di Rusunawa. Semua proses hanya dari perspektif penyewa, tanpa admin/user.

---

## 2. Flow Diagram
```mermaid
graph TD
    A[Profile/Document Page] --> B[Klik Upload Document]
    B --> C[Pilih Tipe Dokumen & File]
    C --> D[Submit ke Backend]
    D --> E[Dokumen Masuk Status 'pending']
    E --> F[Menunggu Verifikasi]
    F --> G[Status Update: approved/rejected]
    G --> H[Notifikasi ke Penyewa]
```

---

## 3. Langkah Teknis

### 3.1 Upload Dokumen (Frontend)
- Penyewa klik tombol **Upload Document** di halaman profil atau dokumen.
- Form upload: pilih tipe dokumen (KTP, Surat Perjanjian, dsb), pilih file (JPG, PNG, PDF), dan deskripsi opsional.
- Validasi file (ukuran, format) di frontend.
- Kirim data ke endpoint:
  - `POST /v1/tenants/{tenant_id}/documents`
- Token JWT disertakan di header Authorization.

### 3.2 Backend (Go/gRPC)
- Endpoint menerima file, tipe, dan metadata.
- Simpan file ke storage (local/Cloud), metadata ke DB.
- Status awal dokumen: `pending`.
- Trigger notifikasi ke penyewa.

### 3.3 Algoritma Validasi & Status
- Validasi tipe file, ukuran, dan duplikasi dokumen.
- Status dokumen:
  - `pending`: menunggu verifikasi
  - `approved`: valid, bisa lanjut proses
  - `rejected`: tidak valid, harus upload ulang
- Penyewa bisa cek status di halaman dokumen/profil.

### 3.4 Pengambilan & Penghapusan Dokumen
- List dokumen: `GET /v1/tenants/{tenant_id}/documents`
- Download dokumen: `GET /v1/documents/{document_id}`
- Hapus dokumen: `DELETE /v1/documents/{document_id}`

---

## 4. Contoh Kode (Frontend)
```javascript
// Upload document
await documentService.uploadDocument({
  type: 'ktp',
  file: selectedFile,
  description: 'KTP asli',
});
```

---

## 5. Edge Cases & Error Handling
- File terlalu besar/format salah → error message.
- Upload gagal (network/server) → retry & feedback.
- Status `rejected` → penyewa wajib upload ulang.

---

## 6. Ringkasan Endpoint
- Upload: `POST /v1/tenants/{tenant_id}/documents`
- List: `GET /v1/tenants/{tenant_id}/documents`
- Download: `GET /v1/documents/{document_id}`
- Delete: `DELETE /v1/documents/{document_id}`

---

## 7. Catatan
- Semua proses hanya bisa diakses oleh penyewa yang sudah login (JWT).
- Tidak ada interaksi admin/user di flow ini.
