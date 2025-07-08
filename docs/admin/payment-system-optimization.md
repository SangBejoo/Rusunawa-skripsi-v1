# Payment System Flow Optimization - Midtrans Integration

## Current Issues Identified

### 1. Database NULL Fields
- `transaction_id` sering NULL karena tidak di-set pada payment creation
- `payment_date` NULL untuk pending payments  
- `verified_by` NULL karena auto-verification tidak di-handle
- `payment_channel` NULL untuk beberapa payment methods
- `midtrans_token` dan `redirect_url` tidak di-save properly

### 2. Payment Flow Issues  
- Tidak ada transaction rollback pada failure
- Status mapping inconsistent antara Midtrans dan internal
- Missing validation pada callback processing
- Callback idempotency tidak di-handle

### 3. Database Integrity Issues
- Foreign key constraints tidak di-enforce properly
- No cascading deletes/updates
- Payment-Invoice relationship inconsistent

## Optimization Plan

### Phase 1: Database Schema Fixes
1. Add NOT NULL constraints untuk required fields
2. Add default values untuk status fields  
3. Fix foreign key relationships
4. Add database triggers untuk auto-population

### Phase 2: Payment Service Robustness
1. Implement database transactions
2. Add comprehensive validation
3. Improve error handling dan logging
4. Add callback signature validation

### Phase 3: Midtrans Integration Enhancement
1. Better status mapping
2. Webhook security improvements  
3. Payment retry mechanism
4. Fallback payment methods

### Phase 4: API Response Optimization
1. Standardize response formats
2. Add comprehensive error codes
3. Improve frontend-backend communication
4. Add payment tracking endpoints

## Implementation Details

### 1. Enhanced Payment Entity
```go
type Payment struct {
    ID             int           `json:"payment_id" db:"payment_id"`
    BookingID      int           `json:"booking_id" db:"booking_id"`
    TenantID       int           `json:"tenant_id" db:"tenant_id"`
    InvoiceID      int           `json:"invoice_id" db:"invoice_id"`
    Amount         float64       `json:"amount" db:"amount"`
    Status         PaymentStatus `json:"status" db:"status"`
    PaymentMethod  PaymentMethod `json:"payment_method" db:"payment_method"`
    PaymentChannel string        `json:"payment_channel" db:"payment_channel"`
    TransactionID  string        `json:"transaction_id" db:"transaction_id"`
    PaymentURL     string        `json:"payment_url" db:"payment_url"`
    PaymentDate    *time.Time    `json:"payment_date" db:"payment_date"`
    VerifiedAt     *time.Time    `json:"verified_at" db:"verified_at"`
    VerifiedBy     *int          `json:"verified_by" db:"verified_by"` // Pointer untuk handle NULL
    Notes          string        `json:"notes" db:"notes"`
    CreatedAt      time.Time     `json:"created_at" db:"created_at"`
    UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
    // Midtrans specific fields
    MidtransToken     *string `json:"midtrans_token,omitempty" db:"midtrans_token"`
    MidtransRedirectURL *string `json:"midtrans_redirect_url,omitempty" db:"midtrans_redirect_url"`
    // Relations
    Proof          *PaymentProof `json:"proof,omitempty"`
    Verifier       *User         `json:"verifier,omitempty"`
    Booking        *Booking      `json:"booking,omitempty"`
    Tenant         *Tenant       `json:"tenant,omitempty"`
    Invoice        *Invoice      `json:"invoice,omitempty"`
}
```

### 2. Enhanced Midtrans Payment Flow
```go
func (uc *PaymentUseCase) CreateMidtransPayment(ctx context.Context, req PaymentRequest) (*Payment, error) {
    // Start database transaction
    tx, err := uc.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to start transaction: %w", err)
    }
    defer tx.Rollback()

    // 1. Validate request
    if err := uc.validatePaymentRequest(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }

    // 2. Generate transaction ID
    transactionID := uc.generateTransactionID(req.BookingID, req.InvoiceID)

    // 3. Create payment record with proper defaults
    payment := &Payment{
        BookingID:      req.BookingID,
        TenantID:       req.TenantID,
        InvoiceID:      req.InvoiceID,
        Amount:         req.Amount,
        Status:         PaymentPending,
        PaymentMethod:  PaymentMethodMidtrans,
        PaymentChannel: "midtrans", // Default channel
        TransactionID:  transactionID,
        Notes:          fmt.Sprintf("Midtrans payment for booking %d", req.BookingID),
        CreatedAt:      time.Now(),
        UpdatedAt:      time.Now(),
    }

    // 4. Save payment to database first
    if err := uc.paymentRepo.CreateWithTx(ctx, tx, payment); err != nil {
        return nil, fmt.Errorf("failed to create payment: %w", err)
    }

    // 5. Create Midtrans transaction
    midtransResp, err := uc.midtransService.CreateTransaction(ctx, payment, req.CustomerDetails)
    if err != nil {
        // Log error but don't fail completely
        log.Printf("Midtrans creation failed for payment %d: %v", payment.ID, err)
        
        // Update payment with error status
        payment.Status = PaymentFailed
        payment.Notes = fmt.Sprintf("Midtrans creation failed: %s", err.Error())
        payment.UpdatedAt = time.Now()
        
        if updateErr := uc.paymentRepo.UpdateWithTx(ctx, tx, payment); updateErr != nil {
            return nil, fmt.Errorf("failed to update payment after midtrans error: %w", updateErr)
        }
        
        // Commit the transaction even on Midtrans failure for audit trail
        if commitErr := tx.Commit(); commitErr != nil {
            return nil, fmt.Errorf("failed to commit transaction: %w", commitErr)
        }
        
        return payment, fmt.Errorf("midtrans transaction creation failed: %w", err)
    }

    // 6. Update payment with Midtrans response
    payment.PaymentURL = midtransResp.RedirectURL
    payment.MidtransToken = &midtransResp.Token
    payment.MidtransRedirectURL = &midtransResp.RedirectURL
    payment.UpdatedAt = time.Now()

    if err := uc.paymentRepo.UpdateWithTx(ctx, tx, payment); err != nil {
        return nil, fmt.Errorf("failed to update payment with midtrans data: %w", err)
    }

    // 7. Save Midtrans transaction log
    midtransTransaction := &MidtransTransaction{
        OrderID:           transactionID,
        PaymentID:         payment.ID,
        Token:             midtransResp.Token,
        RedirectURL:       midtransResp.RedirectURL,
        TransactionStatus: MidtransStatusPending,
        CreatedAt:         time.Now(),
        UpdatedAt:         time.Now(),
    }

    if err := uc.midtransRepo.SaveTransactionWithTx(ctx, tx, midtransTransaction); err != nil {
        return nil, fmt.Errorf("failed to save midtrans transaction: %w", err)
    }

    // 8. Commit transaction
    if err := tx.Commit(); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }

    return payment, nil
}
```

### 3. Enhanced Callback Processing
```go
func (uc *PaymentUseCase) HandleMidtransCallback(ctx context.Context, callback MidtransCallback) (*Payment, *Invoice, error) {
    // Start database transaction
    tx, err := uc.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to start transaction: %w", err)
    }
    defer tx.Rollback()

    // 1. Validate callback signature
    if !uc.midtransService.ValidateSignature(callback) {
        return nil, nil, fmt.Errorf("invalid callback signature")
    }

    // 2. Check for duplicate callback (idempotency)
    existingCallback, err := uc.midtransRepo.GetCallbackByTransactionID(ctx, callback.TransactionID)
    if err == nil && existingCallback != nil {
        log.Printf("Duplicate callback for transaction %s", callback.TransactionID)
        // Return existing payment without processing again
        payment, _ := uc.paymentRepo.GetByTransactionID(ctx, callback.OrderID)
        return payment, nil, nil
    }

    // 3. Log callback for audit
    callbackLog := &MidtransCallbackLog{
        TransactionID:   callback.TransactionID,
        OrderID:         callback.OrderID,
        Status:          callback.TransactionStatus,
        RawData:         callback.RawNotification,
        ProcessedAt:     time.Now(),
    }
    
    if err := uc.midtransRepo.LogCallbackWithTx(ctx, tx, callbackLog); err != nil {
        log.Printf("Failed to log callback: %v", err)
    }

    // 4. Find existing payment
    payment, err := uc.paymentRepo.GetByTransactionIDWithTx(ctx, tx, callback.OrderID)
    if err != nil {
        // Create payment from callback if not exists
        payment, err = uc.createPaymentFromCallback(ctx, tx, callback)
        if err != nil {
            return nil, nil, fmt.Errorf("failed to create payment from callback: %w", err)
        }
    }

    // 5. Update payment status based on callback
    oldStatus := payment.Status
    payment.Status = uc.mapMidtransStatus(callback.TransactionStatus)
    payment.PaymentChannel = callback.PaymentType
    payment.UpdatedAt = time.Now()

    // Set payment date for successful payments
    if payment.Status == PaymentVerified && oldStatus != PaymentVerified {
        now := time.Now()
        payment.PaymentDate = &now
        payment.VerifiedAt = &now
        // Set system as verifier for auto-verification
        systemUserID := 1
        payment.VerifiedBy = &systemUserID
    }

    // 6. Update payment
    if err := uc.paymentRepo.UpdateWithTx(ctx, tx, payment); err != nil {
        return nil, nil, fmt.Errorf("failed to update payment: %w", err)
    }

    // 7. Update invoice status if payment is verified
    var invoice *Invoice
    if payment.Status == PaymentVerified && payment.InvoiceID > 0 {
        invoice, err = uc.updateInvoiceStatus(ctx, tx, payment.InvoiceID)
        if err != nil {
            return nil, nil, fmt.Errorf("failed to update invoice: %w", err)
        }
    }

    // 8. Update Midtrans transaction log
    if err := uc.updateMidtransTransaction(ctx, tx, callback); err != nil {
        log.Printf("Failed to update midtrans transaction: %v", err)
    }

    // 9. Commit transaction
    if err := tx.Commit(); err != nil {
        return nil, nil, fmt.Errorf("failed to commit transaction: %w", err)
    }

    // 10. Send notification (async)
    go uc.sendPaymentNotification(payment, invoice)

    return payment, invoice, nil
}
```

### 4. Database Schema Improvements
```sql
-- Add constraints untuk prevent NULL values
ALTER TABLE payments 
ALTER COLUMN transaction_id SET NOT NULL,
ALTER COLUMN payment_method SET NOT NULL,
ALTER COLUMN payment_channel SET NOT NULL,
ALTER COLUMN status SET NOT NULL;

-- Add default values
ALTER TABLE payments 
ALTER COLUMN status SET DEFAULT 'pending',
ALTER COLUMN payment_method SET DEFAULT 'manual',
ALTER COLUMN payment_channel SET DEFAULT 'bank_transfer';

-- Add indexes untuk performance
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id_status ON payments(tenant_id, status);

-- Add triggers untuk auto-update
CREATE OR REPLACE FUNCTION update_payment_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_payment_updated_at
    BEFORE UPDATE ON payments
    FOR EACH ROW
    EXECUTE FUNCTION update_payment_updated_at();
```

### 5. Enhanced Error Handling
```go
type PaymentError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e PaymentError) Error() string {
    return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// Error codes
const (
    ErrCodeValidation     = "VALIDATION_ERROR"
    ErrCodeMidtransAPI    = "MIDTRANS_API_ERROR"
    ErrCodeDatabase       = "DATABASE_ERROR"
    ErrCodeDuplicatePayment = "DUPLICATE_PAYMENT"
    ErrCodeInsufficientFunds = "INSUFFICIENT_FUNDS"
)

func (uc *PaymentUseCase) validatePaymentRequest(req PaymentRequest) error {
    if req.Amount <= 0 {
        return PaymentError{
            Code:    ErrCodeValidation,
            Message: "Invalid amount",
            Details: "Amount must be greater than 0",
        }
    }

    if req.BookingID <= 0 {
        return PaymentError{
            Code:    ErrCodeValidation,
            Message: "Invalid booking ID",
            Details: "Booking ID must be provided",
        }
    }

    // Check if booking exists and is valid for payment
    booking, err := uc.bookingRepo.GetByID(ctx, req.BookingID)
    if err != nil {
        return PaymentError{
            Code:    ErrCodeValidation,
            Message: "Booking not found",
            Details: fmt.Sprintf("Booking %d does not exist", req.BookingID),
        }
    }

    if booking.Status != "confirmed" {
        return PaymentError{
            Code:    ErrCodeValidation,
            Message: "Invalid booking status",
            Details: "Booking must be confirmed before payment",
        }
    }

    return nil
}
```

## Benefits

1. **Database Integrity**: Mengurangi NULL values dengan proper defaults dan validation
2. **Transaction Safety**: ACID compliance dengan database transactions
3. **Error Traceability**: Comprehensive error codes dan logging
4. **Callback Security**: Signature validation dan idempotency
5. **Performance**: Proper indexing dan optimized queries
6. **Maintainability**: Clear separation of concerns dan error handling

## Migration Strategy

1. **Phase 1** (Week 1): Database schema fixes
2. **Phase 2** (Week 2): Enhanced payment service implementation  
3. **Phase 3** (Week 3): Midtrans integration improvements
4. **Phase 4** (Week 4): Testing dan deployment
