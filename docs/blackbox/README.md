# 🔍 Blackbox Testing Documentation - Tenant Features

## 📋 Overview

Dokumentasi blackbox testing ini fokus pada pengujian fungsionalitas penyewa (tenant) dalam sistem Rusunawa. Testing dilakukan dari perspektif end-user tanpa melihat implementasi internal kode.

## 🎯 Scope Testing

### 🔐 **Authentication & Authorization**
- [01-BLACKBOX-LOGIN-REGISTER.md](./01-BLACKBOX-LOGIN-REGISTER.md)
- [08-BLACKBOX-FORGOT-PASSWORD.md](./08-BLACKBOX-FORGOT-PASSWORD.md)

### 📄 **Document Management** 
- [02-BLACKBOX-DOCUMENT-UPLOAD.md](./02-BLACKBOX-DOCUMENT-UPLOAD.md)

### 🏠 **Room & Booking Management**
- [03-BLACKBOX-ROOM-BOOKING.md](./03-BLACKBOX-ROOM-BOOKING.md)

### 👤 **Profile Management**
- [04-BLACKBOX-PROFILE-UPDATE.md](./04-BLACKBOX-PROFILE-UPDATE.md)

### 💳 **Payment System**
- [05-BLACKBOX-PAYMENT-MIDTRANS.md](./05-BLACKBOX-PAYMENT-MIDTRANS.md)
- [06-BLACKBOX-PAYMENT-MANUAL.md](./06-BLACKBOX-PAYMENT-MANUAL.md)

### 🚨 **Issue Reporting**
- [07-BLACKBOX-ISSUE-REPORTING.md](./07-BLACKBOX-ISSUE-REPORTING.md)

## 📊 Testing Summary

| Feature Area | Total Test Cases | Priority | Status |
|--------------|------------------|----------|--------|
| Login & Register | 25 | High | ✅ |
| Forgot Password | 6 | Medium | ✅ |
| Document Upload | 18 | High | ✅ |
| Room & Booking | 32 | High | ✅ |
| Profile Update | 15 | Medium | ✅ |
| Payment Midtrans | 22 | High | ✅ |
| Payment Manual | 20 | High | ✅ |
| Issue Reporting | 12 | Medium | ✅ |
| **TOTAL** | **150** | - | ✅ |

## 🧪 Testing Environment

- **Base URL**: `http://localhost:8001/v1`
- **Frontend**: React.js tenant portal
- **Authentication**: JWT-based with email verification
- **Payment Gateway**: Midtrans Sandbox
- **File Upload**: Base64 encoding
- **Database**: PostgreSQL with PostGIS

## 📝 Testing Notes

- All tests assume clean database state unless specified
- JWT tokens expire after 24 hours in testing environment
- File uploads limited to 5MB per file
- Location picker uses real PostGIS coordinates
- Midtrans integration uses sandbox environment

---

**Generated on**: July 8, 2025  
**Testing Framework**: Manual Blackbox Testing  
**Focus**: Tenant User Experience & Business Logic
