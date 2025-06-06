# Payment Service

This service handles payments for the Rusunawa application. It supports two payment methods:

1. **Midtrans Automatic Payment**: Integration with Midtrans payment gateway for various payment methods (bank transfer, e-wallet, credit card)
2. **Manual Payment with Receipt Upload**: Manual payment where users upload payment receipts for admin verification

## Setup

### Environment Variables

Make sure the following environment variables are set:

```
MIDTRANS_CLIENT_KEY='Mid-client-gPh2UPNhF5M5ZPNh'
MIDTRANS_SERVER_KEY='Mid-server-qEoiIqokK2OiNz-Zf7eQh1dh'
MERCHANT_ID='G793700637'
MIDTRANS_ENVIRONMENT='sandbox' # Use 'production' for production environment
```

### Database Migrations

The payment system requires the following tables:
- `payments`
- `invoices`
- `payment_methods`

These tables are included in the database migration scripts in `migration/db/script/`.

## Payment Flow

### Midtrans Payment Flow

1. User selects Midtrans payment method (bank_transfer, e_wallet, credit_card)
2. System creates a payment record and initiates a transaction with Midtrans
3. User completes payment through Midtrans interface
4. Midtrans sends a notification to the webhook endpoint
5. System updates the payment and invoice status based on the notification

### Manual Payment Flow

1. User selects manual payment method
2. System creates a payment record with status "pending"
3. User uploads payment receipt
4. Payment status changes to "waiting_approval"
5. Admin reviews the payment receipt
6. Admin approves or rejects the payment
7. If approved, payment and invoice status are updated to "paid"

## API Endpoints

### Midtrans Payment

- **Create Payment**: `POST /api/payments`
  - Creates a new payment for an invoice
  - Payment methods: bank_transfer, e_wallet, credit_card

- **Check Payment Status**: `GET /api/payments/{id}`
  - Retrieves payment details and status

- **Check Midtrans Status**: `GET /api/payments/{id}/check-status`
  - Checks the payment status directly with Midtrans

- **Webhook**: `POST /api/payments/webhook`
  - Endpoint for Midtrans to send payment notifications

### Manual Payment

- **Upload Receipt**: `POST /api/payments/{paymentId}/upload-receipt`
  - Allows users to upload payment receipts
  - Supports jpg, jpeg, png, and pdf formats (max 5MB)

- **Approve Payment**: `PUT /api/payments/{id}/approve`
  - Admin endpoint to approve manual payments

- **Reject Payment**: `PUT /api/payments/{id}/reject`
  - Admin endpoint to reject manual payments

## Security

The payment system includes the following security measures:

1. Authentication middleware for all endpoints
2. Role-based authorization (only tenants can upload receipts, only admins can approve/reject)
3. Validation for all inputs
4. Secure handling of payment information

## Error Handling

The service includes comprehensive error handling for:

1. Invalid payment methods
2. Failed Midtrans transactions
3. Invalid file uploads
4. Database errors
5. Invalid payment status transitions

## Testing

To test the payment flow in the sandbox environment:

1. Use the Midtrans testing cards and accounts (see Midtrans documentation)
2. For manual payments, upload a test receipt file

## Troubleshooting

Common issues and solutions:

1. **Midtrans API errors**: Check the Midtrans server key and environment settings
2. **Receipt upload failures**: Verify file size and format
3. **Webhook not receiving notifications**: Check firewall settings and ensure the endpoint is publicly accessible

## Customization

To add a new payment method:

1. Add the new method to the payment_methods table
2. Update the payment entity and repository
3. Implement the required usecase logic
4. Update the handler to expose the new functionality
