-- SAFE PRODUCTION MIGRATION
-- This script applies schema optimizations WITHOUT dropping existing data
-- Execute this instead of the destructive migrate-up command

-- 1. Create backup of critical data
CREATE TABLE IF NOT EXISTS migration_backup_residents AS SELECT * FROM residents;
CREATE TABLE IF NOT EXISTS migration_backup_rent_bills AS SELECT * FROM rent_bills;
CREATE TABLE IF NOT EXISTS migration_backup_payments AS SELECT * FROM payments;

-- 2. Add new columns safely (if they don't exist)
DO $$ 
BEGIN
    -- Add standardized date columns
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'rent_bills' AND column_name = 'issued_date') THEN
        ALTER TABLE rent_bills ADD COLUMN issued_date DATE;
        UPDATE rent_bills SET issued_date = issued_at::DATE WHERE issued_at IS NOT NULL;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'payments' AND column_name = 'paid_date') THEN
        ALTER TABLE payments ADD COLUMN paid_date DATE;
        UPDATE payments SET paid_date = paid_at::DATE WHERE paid_at IS NOT NULL;
    END IF;
END $$;

-- 3. Create indexes for performance (CONCURRENTLY for production safety)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_residents_tower_floor_unit 
ON residents(tower_id, floor_number, unit_number);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_rent_bills_resident_status 
ON rent_bills(resident_id, status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_payments_bill_date 
ON payments(rent_bill_id, paid_date);

-- 4. Create backward compatibility views
CREATE OR REPLACE VIEW residents_legacy AS 
SELECT 
    id,
    full_name,
    tower_id,
    floor_number,
    unit_number,
    phone_number,
    emergency_contact,
    move_in_date,
    move_out_date,
    status,
    created_at,
    updated_at
FROM residents;

-- 5. Validation checks
DO $$
DECLARE
    resident_count INTEGER;
    bill_count INTEGER;
    payment_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO resident_count FROM residents;
    SELECT COUNT(*) INTO bill_count FROM rent_bills;
    SELECT COUNT(*) INTO payment_count FROM payments;
    
    RAISE NOTICE 'Migration validation: % residents, % bills, % payments', 
                 resident_count, bill_count, payment_count;
                 
    IF resident_count = 0 THEN
        RAISE EXCEPTION 'Migration failed: No residents found after migration';
    END IF;
END $$;

-- 6. Update migration status
INSERT INTO schema_migrations (version, applied_at) 
VALUES ('safe_production_migration_v1', NOW())
ON CONFLICT (version) DO UPDATE SET applied_at = NOW();

COMMIT;
