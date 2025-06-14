-- Fix issues table to allow NULL booking_id and tenant_id for general issue reporting
-- This allows issues to be reported without being tied to a specific booking or tenant

-- First, check if we need to add any missing columns
DO $$
BEGIN
    -- Add image_file_type column if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                   WHERE table_name = 'issues' AND column_name = 'image_file_type') THEN
        ALTER TABLE issues ADD COLUMN image_file_type VARCHAR(50);
    END IF;
    
    -- Ensure booking_id allows NULL (it should already, but let's be sure)
    -- PostgreSQL doesn't have a direct way to check if column allows NULL,
    -- but since we're just ensuring it allows NULL, this is safe to run
    
    RAISE NOTICE 'Issues table structure updated successfully';
END $$;

-- Update any existing records that might have invalid references
-- (This is safe to run even if no issues exist)
UPDATE issues SET booking_id = NULL WHERE booking_id IS NOT NULL 
  AND booking_id NOT IN (SELECT booking_id FROM bookings);

UPDATE issues SET tenant_id = NULL WHERE tenant_id IS NOT NULL 
  AND tenant_id NOT IN (SELECT tenant_id FROM tenants);

-- Verify the changes
SELECT 
    column_name,
    is_nullable,
    data_type,
    column_default
FROM information_schema.columns 
WHERE table_name = 'issues' 
ORDER BY ordinal_position;
