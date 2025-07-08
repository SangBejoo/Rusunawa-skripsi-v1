# Rusunawa Payment System

## Overview

The Rusunawa payment system handles all payment-related functionalities for the student housing application, including:

1. Payment processing for room bookings
2. Invoice generation and management
3. Support for multiple payment methods (Midtrans and manual)
4. Payment verification workflows
5. Integration with Midtrans payment gateway

## Architecture

The payment system follows a clean architecture approach with the following layers:

1. **Entity Layer**: Defines the core data structures
   - Payment, Invoice, PaymentProof, MidtransPaymentLink

2. **Repository Layer**: Handles database operations
   - PaymentRepository, InvoiceRepository, MidtransPaymentLinkRepository

3. **Usecase Layer**: Implements business logic
   - PaymentUsecase

4. **Handler Layer**: Exposes API endpoints
   - PaymentHandler, WebhookHandler

## Payment Flow

### Creating a Booking and Payment

1. User creates a booking
2. System generates an invoice
3. User selects payment method:
   - **Midtrans**: Redirected to Midtrans payment page
   - **Manual**: User uploads payment proof

4. Payment is verified:
   - **Midtrans**: Automatically via webhook callback
   - **Manual**: Admin manually verifies the payment

5. Booking status is updated based on payment status

### Payment Statuses

- **Pending**: Payment has been initiated but not completed
- **Verified**: Payment has been confirmed and verified
- **Failed**: Payment was unsuccessful
- **Refunded**: Payment was refunded to the user
- **Expired**: Payment window has expired

### Invoice Statuses

- **Unpaid**: Invoice has not been paid
- **Partially Paid**: Invoice has been partially paid
- **Paid**: Invoice has been fully paid

## Midtrans Integration

The system integrates with Midtrans payment gateway using pre-defined payment links. 
Different payment links are configured based on:

1. **Tenant Type**:
   - mahasiswa_putra (male students)
   - mahasiswa_putri (female students)
   - non_mahasiswa (non-students)
   - ruang_rapat (meeting rooms)

2. **Rental Type**:
   - harian (daily)
   - bulanan (monthly)

### Midtrans Webhook

The system includes a webhook handler to process payment notifications from Midtrans.
The webhook URL must be configured in the Midtrans dashboard to point to:

```
https://your-domain.com/api/payments/webhook/midtrans
```

## API Endpoints

### Tenant Endpoints

- `POST /api/payments`: Create a new payment
- `GET /api/payments/{id}`: Get payment details
- `GET /api/payments/booking/{bookingId}`: Get payments for a booking
- `GET /api/payments/tenant/{tenantId}`: Get payments for a tenant
- `POST /api/payments/{id}/proof`: Submit payment proof for manual payments
- `GET /api/invoices/{id}`: Get invoice details
- `GET /api/invoices/booking/{bookingId}`: Get invoices for a booking
- `GET /api/invoices/tenant/{tenantId}`: Get invoices for a tenant

### Admin Endpoints

- `POST /api/payments/{id}/verify`: Verify a payment
- `PUT /api/payments/{id}/status`: Update payment status
- `GET /api/payments/pending`: Get all pending payments
- `GET /api/midtrans/payment-links`: List all Midtrans payment links
- `POST /api/midtrans/payment-links`: Create a new Midtrans payment link
- `PUT /api/midtrans/payment-links/{id}`: Update a Midtrans payment link
- `DELETE /api/midtrans/payment-links/{id}`: Delete a Midtrans payment link

### Webhook Endpoints

- `POST /api/payments/webhook/midtrans`: Webhook endpoint for Midtrans payment notifications

## Database Schema

### payments table
```
payment_id       INT PK
booking_id       INT FK
tenant_id        INT FK
invoice_id       INT FK NULL
amount           DECIMAL(10,2)
status           VARCHAR(20)
payment_method   VARCHAR(20)
payment_channel  VARCHAR(50)
transaction_id   VARCHAR(100)
payment_url      TEXT
payment_date     TIMESTAMP NULL
verified_at      TIMESTAMP NULL
verified_by      INT FK NULL
notes            TEXT
created_at       TIMESTAMP
updated_at       TIMESTAMP
```

### payment_proofs table
```
proof_id            INT PK
payment_id          INT FK
file_url            TEXT
file_name           VARCHAR(255)
file_type           VARCHAR(50)
image_content       BYTEA NULL
thumbnail_url       TEXT NULL
bank_name           VARCHAR(100) NULL
account_number      VARCHAR(50) NULL
account_holder_name VARCHAR(100) NULL
transfer_date       TIMESTAMP NULL
notes               TEXT NULL
uploaded_at         TIMESTAMP
```

### invoices table
```
invoice_id          INT PK
booking_id          INT FK
tenant_id           INT FK
invoice_number      VARCHAR(50)
invoice_no          VARCHAR(50)
total_amount        DECIMAL(10,2)
amount              DECIMAL(10,2)
status              VARCHAR(20)
issue_date          TIMESTAMP
issued_at           TIMESTAMP
due_date            TIMESTAMP
paid_date           TIMESTAMP NULL
paid_at             TIMESTAMP NULL
notes               TEXT NULL
created_at          TIMESTAMP
updated_at          TIMESTAMP
payment_method      VARCHAR(20) NULL
midtrans_payment_id VARCHAR(100) NULL
receipt_url         TEXT NULL
```

### midtrans_payment_links table
```
link_id       INT PK
tenant_type   VARCHAR(50)
rental_type   VARCHAR(50)
payment_link  TEXT
link_code     VARCHAR(50)
created_at    TIMESTAMP
updated_at    TIMESTAMP
```

## Environment Configuration

The payment system requires the following environment variables:

```
MIDTRANS_SERVER_KEY=your_server_key
MIDTRANS_CLIENT_KEY=your_client_key
MIDTRANS_ENVIRONMENT=sandbox or production
MIDTRANS_MERCHANT_ID=your_merchant_id
MIDTRANS_WEBHOOK_URL=your_webhook_url
```

## Best Practices

1. Always verify payment amounts before confirming transactions
2. Implement idempotent webhook handlers to prevent duplicate processing
3. Use transactions for database operations that modify multiple tables
4. Implement proper logging for payment-related activities
5. Regularly reconcile payment records with Midtrans dashboard
6. Secure sensitive payment information and never log payment details
7. Always validate user input before processing payments