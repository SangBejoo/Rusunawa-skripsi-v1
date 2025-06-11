-- Payment System Database Optimization
-- Add constraints and improve data integrity

-- Step 1: Fix NULL issues by adding proper constraints and defaults
ALTER TABLE payments 
-- Add NOT NULL constraints for required fields
ALTER COLUMN status SET NOT NULL,
ALTER COLUMN payment_method SET NOT NULL,
-- Add default values to prevent NULL
ALTER COLUMN status SET DEFAULT 'pending',
ALTER COLUMN payment_method SET DEFAULT 'manual',
ALTER COLUMN payment_channel SET DEFAULT 'bank_transfer',
ALTER COLUMN notes SET DEFAULT '',
-- Ensure transaction_id is always generated
ALTER COLUMN transaction_id SET NOT NULL;

-- Step 2: Add proper indexes for performance
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);
CREATE INDEX IF NOT EXISTS idx_payments_status_method ON payments(status, payment_method);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_booking ON payments(tenant_id, booking_id);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payments(created_at DESC);

-- Step 3: Add triggers for automatic field population
CREATE OR REPLACE FUNCTION auto_populate_payment_fields()
RETURNS TRIGGER AS $$
BEGIN
    -- Auto-generate transaction ID if not provided
    IF NEW.transaction_id IS NULL OR NEW.transaction_id = '' THEN
        NEW.transaction_id = 'TXN-' || NEW.booking_id || '-' || EXTRACT(EPOCH FROM NOW())::bigint;
    END IF;
    
    -- Set default payment channel based on method
    IF NEW.payment_channel IS NULL OR NEW.payment_channel = '' THEN
        CASE NEW.payment_method
            WHEN 'midtrans' THEN NEW.payment_channel = 'midtrans_gateway';
            WHEN 'manual' THEN NEW.payment_channel = 'bank_transfer';
            ELSE NEW.payment_channel = 'unknown';
        END CASE;
    END IF;
    
    -- Auto-update timestamp
    NEW.updated_at = NOW();
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for INSERT and UPDATE
DROP TRIGGER IF EXISTS trigger_auto_populate_payment_fields ON payments;
CREATE TRIGGER trigger_auto_populate_payment_fields
    BEFORE INSERT OR UPDATE ON payments
    FOR EACH ROW
    EXECUTE FUNCTION auto_populate_payment_fields();

-- Step 4: Enhance midtrans_transactions table
ALTER TABLE midtrans_transactions 
-- Add NOT NULL constraints
ALTER COLUMN order_id SET NOT NULL,
ALTER COLUMN transaction_status SET NOT NULL,
-- Add defaults
ALTER COLUMN transaction_status SET DEFAULT 'pending',
ALTER COLUMN fraud_status SET DEFAULT 'accept',
-- Ensure proper types
ALTER COLUMN gross_amount TYPE NUMERIC(12,2) USING gross_amount::numeric;

-- Step 5: Add callback deduplication table
CREATE TABLE IF NOT EXISTS midtrans_callback_dedupe (
    id SERIAL PRIMARY KEY,
    transaction_id VARCHAR(100) UNIQUE NOT NULL,
    order_id VARCHAR(100) NOT NULL,
    callback_hash VARCHAR(64) NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'processed'
);

CREATE INDEX IF NOT EXISTS idx_callback_dedupe_transaction_id ON midtrans_callback_dedupe(transaction_id);
CREATE INDEX IF NOT EXISTS idx_callback_dedupe_order_id ON midtrans_callback_dedupe(order_id);

-- Step 6: Enhanced payment status update function
CREATE OR REPLACE FUNCTION update_payment_from_midtrans_enhanced()
RETURNS TRIGGER AS $$
DECLARE
    payment_record payments%ROWTYPE;
    new_payment_status payment_status;
BEGIN
    -- Skip if no payment_id associated
    IF NEW.payment_id IS NULL THEN
        RETURN NEW;
    END IF;
    
    -- Get current payment record
    SELECT * INTO payment_record FROM payments WHERE payment_id = NEW.payment_id;
    
    IF NOT FOUND THEN
        RAISE WARNING 'Payment ID % not found for Midtrans transaction %', NEW.payment_id, NEW.order_id;
        RETURN NEW;
    END IF;
    
    -- Map Midtrans status to payment status
    CASE NEW.transaction_status
        WHEN 'capture' THEN new_payment_status = 'verified'::payment_status;
        WHEN 'settlement' THEN new_payment_status = 'verified'::payment_status;
        WHEN 'pending' THEN new_payment_status = 'pending'::payment_status;
        WHEN 'deny' THEN new_payment_status = 'failed'::payment_status;
        WHEN 'cancel' THEN new_payment_status = 'failed'::payment_status;
        WHEN 'expire' THEN new_payment_status = 'expired'::payment_status;
        WHEN 'failure' THEN new_payment_status = 'failed'::payment_status;
        ELSE new_payment_status = payment_record.status; -- Keep current status for unknown
    END CASE;
    
    -- Update payment record
    UPDATE payments SET 
        status = new_payment_status,
        payment_channel = COALESCE(NEW.payment_type, payment_channel),
        transaction_id = COALESCE(NEW.transaction_id, transaction_id),
        payment_date = CASE 
            WHEN new_payment_status = 'verified'::payment_status AND payment_record.status != 'verified'::payment_status 
            THEN NEW.transaction_time 
            ELSE payment_date 
        END,
        verified_at = CASE 
            WHEN new_payment_status = 'verified'::payment_status AND payment_record.status != 'verified'::payment_status 
            THEN NEW.transaction_time 
            ELSE verified_at 
        END,
        verified_by = CASE 
            WHEN new_payment_status = 'verified'::payment_status AND payment_record.status != 'verified'::payment_status 
            THEN 1 -- System user ID for auto-verification
            ELSE verified_by 
        END,
        notes = CASE 
            WHEN payment_record.notes = '' OR payment_record.notes IS NULL 
            THEN 'Auto-updated from Midtrans: ' || NEW.transaction_status
            ELSE payment_record.notes || '; Midtrans: ' || NEW.transaction_status
        END,
        updated_at = NOW()
    WHERE payment_id = NEW.payment_id;
    
    -- Log the update
    INSERT INTO payment_audit_log (
        payment_id, 
        old_status, 
        new_status, 
        changed_by, 
        change_reason, 
        changed_at
    ) VALUES (
        NEW.payment_id,
        payment_record.status::text,
        new_payment_status::text,
        'system',
        'Midtrans callback: ' || NEW.transaction_status,
        NOW()
    ) ON CONFLICT DO NOTHING;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Replace existing trigger
DROP TRIGGER IF EXISTS update_payment_from_midtrans_trigger ON midtrans_transactions;
CREATE TRIGGER update_payment_from_midtrans_enhanced_trigger
    AFTER INSERT OR UPDATE ON midtrans_transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_payment_from_midtrans_enhanced();

-- Step 7: Create payment audit log table
CREATE TABLE IF NOT EXISTS payment_audit_log (
    log_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id),
    old_status VARCHAR(20),
    new_status VARCHAR(20),
    changed_by VARCHAR(50) DEFAULT 'system',
    change_reason TEXT,
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(payment_id, changed_at) -- Prevent duplicate logs at same timestamp
);

CREATE INDEX IF NOT EXISTS idx_payment_audit_payment_id ON payment_audit_log(payment_id);
CREATE INDEX IF NOT EXISTS idx_payment_audit_changed_at ON payment_audit_log(changed_at DESC);

-- Step 8: Add invoice status sync function
CREATE OR REPLACE FUNCTION sync_invoice_status_from_payments()
RETURNS TRIGGER AS $$
DECLARE
    total_invoice_amount NUMERIC(12,2);
    paid_amount NUMERIC(12,2);
    new_invoice_status invoice_status;
BEGIN
    -- Skip if no invoice_id
    IF NEW.invoice_id IS NULL OR NEW.invoice_id = 0 THEN
        RETURN NEW;
    END IF;
    
    -- Get total invoice amount
    SELECT total_amount INTO total_invoice_amount 
    FROM invoices 
    WHERE invoice_id = NEW.invoice_id;
    
    -- Calculate total paid amount for this invoice
    SELECT COALESCE(SUM(amount), 0) INTO paid_amount
    FROM payments 
    WHERE invoice_id = NEW.invoice_id AND status = 'verified';
    
    -- Determine new invoice status
    IF paid_amount >= total_invoice_amount THEN
        new_invoice_status = 'paid'::invoice_status;
    ELSIF paid_amount > 0 THEN
        new_invoice_status = 'partially_paid'::invoice_status;
    ELSE
        new_invoice_status = 'unpaid'::invoice_status;
    END IF;
    
    -- Update invoice
    UPDATE invoices SET 
        status = new_invoice_status,
        paid_date = CASE 
            WHEN new_invoice_status = 'paid'::invoice_status 
            THEN COALESCE(paid_date, NOW()) 
            ELSE NULL 
        END,
        updated_at = NOW()
    WHERE invoice_id = NEW.invoice_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for invoice status sync
DROP TRIGGER IF EXISTS sync_invoice_status_trigger ON payments;
CREATE TRIGGER sync_invoice_status_trigger
    AFTER INSERT OR UPDATE OF status, amount ON payments
    FOR EACH ROW
    WHEN (NEW.invoice_id IS NOT NULL AND NEW.invoice_id > 0)
    EXECUTE FUNCTION sync_invoice_status_from_payments();

-- Step 9: Add data validation constraints
ALTER TABLE payments ADD CONSTRAINT check_payment_amount_positive 
    CHECK (amount > 0);

ALTER TABLE payments ADD CONSTRAINT check_payment_dates_logical
    CHECK (payment_date IS NULL OR payment_date >= created_at);

ALTER TABLE payments ADD CONSTRAINT check_verified_consistency
    CHECK (
        (status = 'verified' AND verified_at IS NOT NULL) OR
        (status != 'verified' AND (verified_at IS NULL OR verified_at IS NOT NULL))
    );

-- Step 10: Create materialized view for payment statistics
CREATE MATERIALIZED VIEW IF NOT EXISTS payment_statistics AS
SELECT 
    payment_method,
    status,
    DATE_TRUNC('day', created_at) as payment_date,
    COUNT(*) as payment_count,
    SUM(amount) as total_amount,
    AVG(amount) as avg_amount,
    MIN(amount) as min_amount,
    MAX(amount) as max_amount
FROM payments
GROUP BY payment_method, status, DATE_TRUNC('day', created_at)
ORDER BY payment_date DESC;

CREATE UNIQUE INDEX IF NOT EXISTS idx_payment_stats_unique 
    ON payment_statistics (payment_method, status, payment_date);

-- Create function to refresh statistics
CREATE OR REPLACE FUNCTION refresh_payment_statistics()
RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY payment_statistics;
END;
$$ LANGUAGE plpgsql;

-- Step 11: Create comprehensive view for payment details
CREATE OR REPLACE VIEW payment_details_comprehensive AS
SELECT 
    p.payment_id,
    p.booking_id,
    p.tenant_id,
    p.invoice_id,
    p.amount,
    p.status,
    p.payment_method,
    p.payment_channel,
    p.transaction_id,
    p.payment_url,
    p.payment_date,
    p.verified_at,
    p.verified_by,
    p.notes,
    p.created_at,
    p.updated_at,
    -- Tenant details
    t.user_id as tenant_user_id,
    u.full_name as tenant_name,
    u.email as tenant_email,
    -- Booking details
    b.room_id,
    r.name as room_name,
    b.check_in_date,
    b.check_out_date,
    b.total_amount as booking_amount,
    -- Invoice details
    i.invoice_number,
    i.due_date,
    i.total_amount as invoice_amount,
    i.status as invoice_status,
    -- Verifier details
    v.full_name as verified_by_name,
    -- Payment proof
    pp.proof_id,
    pp.file_url as proof_file_url,
    pp.bank_name as proof_bank_name,
    -- Midtrans details
    mt.transaction_status as midtrans_status,
    mt.fraud_status,
    mt.transaction_time as midtrans_transaction_time
FROM payments p
LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
LEFT JOIN users u ON t.user_id = u.user_id
LEFT JOIN bookings b ON p.booking_id = b.booking_id
LEFT JOIN rooms r ON b.room_id = r.room_id
LEFT JOIN invoices i ON p.invoice_id = i.invoice_id
LEFT JOIN users v ON p.verified_by = v.user_id
LEFT JOIN payment_proofs pp ON p.payment_id = pp.payment_id
LEFT JOIN midtrans_transactions mt ON p.transaction_id = mt.order_id;

-- Step 12: Add cleanup function for old data
CREATE OR REPLACE FUNCTION cleanup_old_payment_data()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER := 0;
BEGIN
    -- Delete old callback logs (older than 6 months)
    DELETE FROM midtrans_callback_logs 
    WHERE request_time < NOW() - INTERVAL '6 months';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    -- Delete old audit logs (older than 2 years)
    DELETE FROM payment_audit_log 
    WHERE changed_at < NOW() - INTERVAL '2 years';
    
    GET DIAGNOSTICS deleted_count = deleted_count + ROW_COUNT;
    
    -- Delete old deduplication records (older than 1 month)
    DELETE FROM midtrans_callback_dedupe 
    WHERE processed_at < NOW() - INTERVAL '1 month';
    
    GET DIAGNOSTICS deleted_count = deleted_count + ROW_COUNT;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Step 13: Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_payments_compound_search 
    ON payments (tenant_id, status, payment_method, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_payments_amount_range 
    ON payments (amount) WHERE amount > 0;

CREATE INDEX IF NOT EXISTS idx_midtrans_transactions_compound 
    ON midtrans_transactions (order_id, transaction_status, created_at DESC);

-- Step 14: Add helpful comments
COMMENT ON TABLE payments IS 'Payment transactions with enhanced data integrity and audit capabilities';
COMMENT ON TABLE payment_audit_log IS 'Audit trail for all payment status changes';
COMMENT ON TABLE midtrans_callback_dedupe IS 'Deduplication table to prevent duplicate callback processing';
COMMENT ON MATERIALIZED VIEW payment_statistics IS 'Aggregated payment statistics for reporting and analytics';

-- Step 15: Grant necessary permissions (adjust as needed)
-- GRANT SELECT ON payment_details_comprehensive TO reporting_role;
-- GRANT SELECT ON payment_statistics TO analytics_role;

-- Final step: Refresh statistics
SELECT refresh_payment_statistics();
