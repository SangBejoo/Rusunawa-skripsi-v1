-- Fix Foreign Key Constraint Issue for Payment Verification
-- This script addresses the payments_verified_by_fkey constraint violation

-- First, check if the system user exists
DO $$
DECLARE
    system_user_count INTEGER;
BEGIN
    -- Check if user with ID 1 exists
    SELECT COUNT(*) INTO system_user_count FROM users WHERE user_id = 1;
    
    IF system_user_count = 0 THEN
        RAISE NOTICE 'System user (ID: 1) does not exist. Creating system user...';
        
        -- Create a system user if it doesn't exist
        INSERT INTO users (user_id, role_id, full_name, email, password_hash, created_at, updated_at)
        VALUES (
            1,
            (SELECT role_id FROM roles WHERE name = 'admin' LIMIT 1),
            'System User',
            'system@rusunawa.internal',
            '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i', -- Default admin password hash
            NOW(),
            NOW()
        ) ON CONFLICT (user_id) DO NOTHING;
        
        -- Set the sequence to continue from 2 to avoid conflicts
        SELECT setval('users_user_id_seq', GREATEST(2, (SELECT MAX(user_id) + 1 FROM users)));
        
        RAISE NOTICE 'System user created successfully.';
    ELSE
        RAISE NOTICE 'System user already exists (ID: 1).';
    END IF;
END;
$$;

-- Update the payment system optimization trigger to handle NULL verified_by more gracefully
CREATE OR REPLACE FUNCTION update_payment_from_midtrans_enhanced()
RETURNS TRIGGER AS $$
DECLARE
    payment_record payments%ROWTYPE;
    new_payment_status payment_status;
    system_user_id INTEGER := 1;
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
    
    -- Check if system user exists before using it
    IF NOT EXISTS (SELECT 1 FROM users WHERE user_id = system_user_id) THEN
        -- If system user doesn't exist, create it or use NULL
        INSERT INTO users (user_id, role_id, full_name, email, password_hash, created_at, updated_at)
        VALUES (
            system_user_id,
            (SELECT role_id FROM roles WHERE name = 'admin' LIMIT 1),
            'System User',
            'system@rusunawa.internal',
            '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i',
            NOW(),
            NOW()
        ) ON CONFLICT (user_id) DO NOTHING;
    END IF;
    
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
            THEN system_user_id -- Use system user ID for auto-verification
            ELSE verified_by 
        END,
        notes = CASE 
            WHEN payment_record.notes = '' OR payment_record.notes IS NULL 
            THEN 'Auto-updated from Midtrans: ' || NEW.transaction_status
            ELSE payment_record.notes || '; Midtrans: ' || NEW.transaction_status
        END,
        updated_at = NOW()
    WHERE payment_id = NEW.payment_id;
    
    -- Log the update (only if audit table exists)
    BEGIN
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
    EXCEPTION
        WHEN undefined_table THEN
            -- Ignore if audit table doesn't exist
            NULL;
    END;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Replace existing trigger if it exists
DROP TRIGGER IF EXISTS update_payment_from_midtrans_enhanced_trigger ON midtrans_transactions;
DROP TRIGGER IF EXISTS update_payment_from_midtrans_trigger ON midtrans_transactions;

-- Create new trigger
CREATE TRIGGER update_payment_from_midtrans_enhanced_trigger
    AFTER INSERT OR UPDATE ON midtrans_transactions
    FOR EACH ROW
    EXECUTE FUNCTION update_payment_from_midtrans_enhanced();

-- Also fix any existing payments that have NULL verified_by but are verified status
UPDATE payments 
SET verified_by = 1 
WHERE status = 'verified' 
  AND verified_by IS NULL 
  AND EXISTS (SELECT 1 FROM users WHERE user_id = 1);

-- Display status
DO $$
DECLARE
    fixed_payments INTEGER;
    system_user_exists BOOLEAN;
BEGIN
    -- Check system user
    SELECT EXISTS(SELECT 1 FROM users WHERE user_id = 1) INTO system_user_exists;
    
    -- Count fixed payments
    SELECT COUNT(*) INTO fixed_payments 
    FROM payments 
    WHERE status = 'verified' AND verified_by = 1;
    
    RAISE NOTICE '=== Payment Foreign Key Fix Summary ===';
    RAISE NOTICE 'System user exists: %', system_user_exists;
    RAISE NOTICE 'Payments with system verifier: %', fixed_payments;
    RAISE NOTICE 'Fix applied successfully!';
END;
$$;
