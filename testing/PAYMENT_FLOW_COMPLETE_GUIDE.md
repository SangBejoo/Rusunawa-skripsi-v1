# 🏢 Rusunawa Payment System - Complete Flow Guide

## 🤔 **Intellectual Challenge: Current System Analysis**

### **Critical Issues Identified:**
1. **Dual Payment Architectures** - The system has both simplified and complex payment flows that aren't properly unified
2. **API Endpoint Overlap** - Multiple endpoints serve similar purposes without clear separation of concerns
3. **Frontend-Backend Inconsistency** - Different assumptions about data structures and flow states
4. **Missing Transaction Integrity** - No clear rollback strategy for failed Midtrans payments

---

## 📋 **Complete Payment Flow Overview**

### **1. MANUAL PAYMENT FLOW (Traditional Bank Transfer)**

#### **For Tenants (Penyewa):**

```mermaid
graph TD
    A[Create Booking] --> B[Choose Payment Method]
    B --> C[Select Manual Payment]
    C --> D[Get Invoice Details]
    D --> E[Upload Payment Proof]
    E --> F[Wait for Admin Verification]
    F --> G[Payment Verified/Rejected]
```

#### **Tenant API Endpoints:**
```
POST /v1/bookings                           # Create booking
GET  /v1/bookings/{booking_id}/payment-method # Choose payment method
POST /v1/payments/manual                     # Submit manual payment with proof
GET  /v1/tenants/{tenant_id}/payments        # Check payment status
GET  /v1/tenants/{tenant_id}/invoices        # View invoices
```

#### **Manual Payment Request Structure:**
```json
{
  "booking_id": 123,
  "tenant_id": 456,
  "invoice_id": 789,
  "amount": 750000,
  "payment_channel": "bank_transfer",
  "bank_name": "BCA",
  "account_number": "1234567890",
  "account_holder_name": "John Doe",
  "transfer_date": "2025-06-13T00:00:00Z",
  "notes": "Payment for room booking",
  "file_name": "payment_proof.jpg",
  "file_type": "image/jpeg",
  "content": "base64_encoded_image_data"
}
```

#### **For Admins:**

```mermaid
graph TD
    A[Login to Admin Panel] --> B[View Pending Payments]
    B --> C[Review Payment Proof]
    C --> D[Verify/Reject Payment]
    D --> E[Update Booking Status]
    E --> F[Send Notification to Tenant]
```

#### **Admin API Endpoints:**
```
GET  /v1/admin/payments/pending              # Get pending verifications
POST /v1/admin/payments/{payment_id}/verify  # Verify individual payment
GET  /v1/admin/payments/{payment_id}/proof   # Get payment proof details
POST /v1/admin/payments/bulk-verify          # Bulk verification
GET  /v1/admin/payments/stats                # Payment statistics
```

---

### **2. MIDTRANS PAYMENT FLOW (Digital Payment Gateway)**

#### **For Tenants (Penyewa):**

```mermaid
graph TD
    A[Create Booking] --> B[Choose Payment Method]
    B --> C[Select Midtrans Payment]
    C --> D[Generate Payment Link]
    D --> E[Redirect to Midtrans]
    E --> F[Complete Payment]
    F --> G[Automatic Verification via Webhook]
    G --> H[Return to Application]
```

#### **Tenant API Endpoints:**
```
POST /v1/bookings                           # Create booking
POST /v1/invoices/generate                  # Generate invoice with Midtrans
POST /v1/midtrans/snap-token               # Generate Midtrans payment token
GET  /v1/tenants/{tenant_id}/payments       # Check payment status
```

#### **Midtrans Payment Request Structure:**
```json
{
  "booking_id": 123,
  "tenant_id": 456,
  "due_date": "2025-06-20T00:00:00Z",
  "notes": "Room rental payment",
  "enable_midtrans": true,
  "items": [
    {
      "description": "Room rental payment",
      "quantity": 1,
      "unit_price": 750000,
      "total": 750000
    }
  ]
}
```

#### **Midtrans Response Structure:**
```json
{
  "invoice_id": 789,
  "midtrans_payment_id": "ORDER-123-abc",
  "midtrans_token": "66e4fa55-fdac-4ef9-91b5-733b97d1b862",
  "midtrans_redirect_url": "https://app.sandbox.midtrans.com/snap/v2/vtweb/...",
  "payment_method": "midtrans",
  "status": "pending"
}
```

#### **For Admins:**

```mermaid
graph TD
    A[Monitor Dashboard] --> B[View Midtrans Transactions]
    B --> C[Check Webhook Logs]
    C --> D[Handle Failed Transactions]
    D --> E[Generate Reports]
```

#### **Admin API Endpoints:**
```
GET  /v1/payments                           # View all payments with filters
GET  /v1/analytics/revenue                  # Revenue analytics
GET  /v1/analytics/dashboard-summary        # Dashboard overview
```

---

## 🔄 **Webhook Integration (Midtrans Auto-Verification)**

### **Webhook Flow:**
```mermaid
graph TD
    A[Midtrans Payment Completed] --> B[Midtrans Sends Webhook]
    B --> C[Validate Webhook Signature]
    C --> D[Update Payment Status]
    D --> E[Update Invoice Status]
    E --> F[Update Booking Status]
    F --> G[Send Notification to Tenant]
```

### **Webhook Endpoint:**
```
POST /v1/payments/midtrans/callback          # Handle Midtrans notifications
```

### **Webhook Payload Structure:**
```json
{
  "transaction_status": "settlement",
  "order_id": "ORDER-123-abc",
  "gross_amount": "750000.00",
  "payment_type": "bank_transfer",
  "transaction_id": "9aed5972-5b6a-464b-8c06-bc8f0123459d",
  "transaction_time": "2023-07-16 10:35:00",
  "fraud_status": "accept"
}
```

---

## 🏗️ **Complete API Reference**

### **Core Tenant APIs (Penyewa)**

| Endpoint | Method | Purpose | Authentication |
|----------|--------|---------|----------------|
| `/v1/tenant/auth/login` | POST | Tenant login | None |
| `/v1/tenant/auth/register` | POST | Tenant registration | None |
| `/v1/bookings` | POST | Create room booking | Bearer Token |
| `/v1/tenants/{id}/bookings` | GET | Get tenant bookings | Bearer Token |
| `/v1/invoices/generate` | POST | Generate invoice with/without Midtrans | Bearer Token |
| `/v1/payments/manual` | POST | Submit manual payment proof | Bearer Token |
| `/v1/midtrans/snap-token` | POST | Generate Midtrans payment token | Bearer Token |
| `/v1/tenants/{id}/payments` | GET | Get payment history | Bearer Token |
| `/v1/tenants/{id}/invoices` | GET | Get invoice history | Bearer Token |
| `/v1/payment-methods` | GET | Get available payment methods | Bearer Token |

### **Core Admin APIs (User/Administrator)**

| Endpoint | Method | Purpose | Authentication |
|----------|--------|---------|----------------|
| `/v1/auth/login` | POST | Admin login | None |
| `/v1/admin/payments/pending` | GET | Get pending payment verifications | Bearer Token |
| `/v1/admin/payments/{id}/verify` | POST | Verify manual payment | Bearer Token |
| `/v1/admin/payments/{id}/proof` | GET | Get payment proof details | Bearer Token |
| `/v1/admin/payments/bulk-verify` | POST | Bulk verify payments | Bearer Token |
| `/v1/admin/payments/stats` | GET | Payment statistics | Bearer Token |
| `/v1/payments` | GET | Get all payments (with filters) | Bearer Token |
| `/v1/analytics/revenue` | GET | Revenue analytics | Bearer Token |
| `/v1/analytics/dashboard-summary` | GET | Dashboard summary | Bearer Token |

---

## 💳 **Payment Method Determination Logic**

### **Fallback System for Midtrans:**
```javascript
// Payment method selection logic
const determinePaymentMethod = (tenantType, gender, rentalType) => {
  const paymentLinks = {
    'mahasiswa_female_harian': 'https://app.midtrans.com/payment-links/INV-HRS-2',
    'mahasiswa_female_bulanan': 'https://app.midtrans.com/payment-links/INV-BLS-2',
    'mahasiswa_male_harian': 'https://app.midtrans.com/payment-links/INV-HRS-1',
    'mahasiswa_male_bulanan': 'https://app.midtrans.com/payment-links/INV-BLS-1',
    'non_mahasiswa_bulanan': 'https://app.midtrans.com/payment-links/INV-BLU-1',
    'non_mahasiswa_harian': 'https://app.midtrans.com/payment-links/INV-HRU-1'
  };
  
  const key = `${tenantType}_${gender}_${rentalType}`;
  return paymentLinks[key] || paymentLinks['non_mahasiswa_bulanan'];
};
```

---

## 🚨 **Error Handling & Edge Cases**

### **Manual Payment Errors:**
- **Invalid file format**: Only images (JPG, PNG, PDF) allowed
- **File too large**: Maximum 5MB file size
- **Missing payment proof**: Payment proof is required
- **Invalid amount**: Amount must match invoice

### **Midtrans Payment Errors:**
- **API timeout**: Fall back to static payment links
- **Invalid credentials**: Use fallback payment system
- **Webhook failure**: Manual admin intervention required

### **System Integration Errors:**
- **Database transaction failure**: Rollback all changes
- **Notification service failure**: Continue payment processing
- **Invoice generation failure**: Return error to user

---

## 🔐 **Security Considerations**

### **Authentication Flow:**
1. **Tenant Auth**: JWT token with tenant_id claims
2. **Admin Auth**: JWT token with admin role claims
3. **Webhook Security**: Midtrans signature validation

### **Data Protection:**
- Payment proof images stored as base64 in database
- Sensitive payment data encrypted at rest
- PCI compliance for credit card processing via Midtrans

---

## 📊 **Data Flow States**

### **Payment States:**
```
pending -> processing -> verified/failed
pending -> expired (for unpaid invoices)
```

### **Invoice States:**
```
unpaid -> partially_paid -> paid
unpaid -> expired
```

### **Booking States:**
```
pending -> approved -> completed
pending -> rejected -> cancelled
```

---

## 🧪 **Testing Strategy**

### **Manual Payment Testing:**
1. Create booking with valid tenant
2. Upload payment proof with various file formats
3. Test admin verification workflow
4. Verify status updates across all entities

### **Midtrans Payment Testing:**
1. Test with Midtrans sandbox credentials
2. Simulate successful and failed payments
3. Test webhook handling with various statuses
4. Verify fallback payment link generation

### **Integration Testing:**
1. End-to-end booking to payment flow
2. Cross-browser payment method selection
3. Mobile responsiveness for payment forms
4. Error scenario handling

---

## 🎯 **Key Recommendations**

### **Immediate Fixes Needed:**
1. **Unify Payment APIs** - Consolidate overlapping endpoints
2. **Improve Error Messages** - Provide clearer user feedback
3. **Add Transaction Logging** - Better audit trail for payments
4. **Implement Retry Logic** - For failed Midtrans API calls

### **Future Enhancements:**
1. **Payment Installments** - Allow partial payments for large amounts
2. **Multiple Payment Methods** - Support for e-wallets, crypto, etc.
3. **Automated Reminders** - Send payment deadline notifications
4. **Advanced Analytics** - Detailed payment trend analysis

---

## 🤖 **Intellectual Sparring Questions:**

1. **Why have two separate payment flows instead of a unified system?**
2. **How do you handle race conditions when multiple admins verify the same payment?**
3. **What's your disaster recovery plan if Midtrans is down for extended periods?**
4. **How do you ensure data consistency across payments, invoices, and bookings?**
5. **What's the business justification for manual payment verification vs. automated systems?**

---

*This documentation challenges the current implementation while providing a comprehensive guide for both manual and automated payment processing in the Rusunawa system.*
