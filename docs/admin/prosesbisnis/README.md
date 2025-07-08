# Dokumentasi Proses Bisnis Admin - Sistem Manajemen Rusunawa

## Overview
Dokumentasi ini berisi proses bisnis lengkap dari sisi admin untuk Sistem Manajemen Rusunawa. Setiap proses bisnis direpresentasikan menggunakan diagram Mermaid untuk visualisasi yang jelas.

## Daftar Proses Bisnis

### 1. Proses Manajemen Pengguna
- [Registrasi & Login Admin](01-user-management.md)
- [Manajemen Role & Permission](01-user-management.md#role-permission)

### 2. Proses Manajemen Penyewa (Tenant)
- [Pendaftaran Penyewa Baru](02-tenant-management.md)
- [Verifikasi Dokumen Penyewa](02-tenant-management.md#document-verification)
- [Waiting List Management](02-tenant-management.md#waiting-list)

### 3. Proses Manajemen Kamar
- [Pengelolaan Data Kamar](03-room-management.md)
- [Sistem Pricing Dinamis](03-room-management.md#dynamic-pricing)
- [Manajemen Fasilitas Kamar](03-room-management.md#amenities)

### 4. Proses Manajemen Booking
- [Pemrosesan Booking Baru](04-booking-management.md)
- [Approval Workflow](04-booking-management.md#approval-workflow)
- [Manajemen Status Booking](04-booking-management.md#status-management)

### 5. Proses Manajemen Pembayaran
- [Verifikasi Pembayaran Manual](05-payment-management.md)
- [Integrasi Midtrans](05-payment-management.md#midtrans-integration)
- [Invoice Management](05-payment-management.md#invoice-management)

### 6. Proses Manajemen Dokumen
- [Upload & Review Dokumen](06-document-management.md)
- [Batch Approval Process](06-document-management.md#batch-approval)
- [Document Status Tracking](06-document-management.md#status-tracking)

### 7. Proses Analytics & Reporting
- [Dashboard Analytics](07-analytics-reporting.md)
- [Payment Forecasting](07-analytics-reporting.md#forecasting)
- [Real-time Monitoring](07-analytics-reporting.md#monitoring)

## Roles & Permissions

### Super Admin
- Full access ke semua fitur
- Dapat melakukan approval untuk semua proses
- Manajemen user dan role

### Wakil Direktorat
- Approval untuk booking, payment, dan dokumen
- Access ke analytics dan reporting
- Tidak dapat manage user lain

### Admin
- Dapat melihat dan manage data
- Tidak dapat melakukan approval
- Access terbatas ke sensitive operations

## Security & Audit Trail
- Semua approval actions ter-record dengan audit trail
- JWT-based authentication
- Role-based access control (RBAC)
- Real-time status synchronization

## Teknologi
- Backend: Go + gRPC + PostgreSQL
- Frontend: React + REST Gateway
- Authentication: JWT
- Payment: Midtrans Integration
- Analytics: Real-time dashboard
