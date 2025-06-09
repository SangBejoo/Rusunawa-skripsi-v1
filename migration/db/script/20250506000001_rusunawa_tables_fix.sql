-- Migration fix for Rusunawa tables
-- This script fixes the issues in the original migration script

-- Run this inside a transaction to ensure everything is executed or nothing
BEGIN;

-- 1. Fix the CHECK constraint on rooms table (replace subquery with a safer approach)
-- First, remove the problematic constraint if it exists
ALTER TABLE rooms DROP CONSTRAINT IF EXISTS set_capacity_defaults;

-- 2. Create a function to handle the capacity logic instead of using a subquery in a CHECK constraint
CREATE OR REPLACE FUNCTION validate_room_capacity()
RETURNS TRIGGER AS $$
DECLARE
    meeting_room_id INTEGER;
BEGIN
    -- Get the classification_id for meeting rooms once
    SELECT classification_id INTO meeting_room_id 
    FROM room_classifications 
    WHERE name = 'ruang_rapat' 
    LIMIT 1;

    -- Apply the validation logic
    IF NEW.classification_id = meeting_room_id THEN
        -- Meeting rooms should have NULL capacity
        NEW.capacity := NULL;
    ELSIF NEW.capacity IS NULL THEN
        -- Non-meeting rooms should have a default capacity of 4
        NEW.capacity := 4;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create the trigger on the rooms table
DROP TRIGGER IF EXISTS enforce_room_capacity ON rooms;
CREATE TRIGGER enforce_room_capacity
BEFORE INSERT OR UPDATE OF classification_id, capacity ON rooms
FOR EACH ROW EXECUTE FUNCTION validate_room_capacity();

-- 3. Fix the column rename issue in invoices table
DO $$
BEGIN
    -- Only rename if issued_at exists and issue_date doesn't exist
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'invoices' AND column_name = 'issued_at'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'invoices' AND column_name = 'issue_date'
    ) THEN
        ALTER TABLE invoices RENAME COLUMN issued_at TO issue_date;
    END IF;
END $$;

-- 4. Fix the duplicate column issue by using IF NOT EXISTS for all ALTER TABLE statements
-- Add image metadata columns to tenant_documents table only if they don't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'tenant_documents' AND column_name = 'image_format') THEN
        ALTER TABLE tenant_documents ADD COLUMN image_format VARCHAR(10);
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'tenant_documents' AND column_name = 'image_size_bytes') THEN
        ALTER TABLE tenant_documents ADD COLUMN image_size_bytes INTEGER;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'tenant_documents' AND column_name = 'compressed_content') THEN
        ALTER TABLE tenant_documents ADD COLUMN compressed_content BYTEA;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'tenant_documents' AND column_name = 'base64_thumbnail') THEN
        ALTER TABLE tenant_documents ADD COLUMN base64_thumbnail TEXT;
    END IF;
END $$;

-- Add image metadata columns to payment_proofs table only if they don't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'payment_proofs' AND column_name = 'image_format') THEN
        ALTER TABLE payment_proofs ADD COLUMN image_format VARCHAR(10);
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'payment_proofs' AND column_name = 'image_size_bytes') THEN
        ALTER TABLE payment_proofs ADD COLUMN image_size_bytes INTEGER;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'payment_proofs' AND column_name = 'compressed_content') THEN
        ALTER TABLE payment_proofs ADD COLUMN compressed_content BYTEA;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                  WHERE table_name = 'payment_proofs' AND column_name = 'base64_thumbnail') THEN
        ALTER TABLE payment_proofs ADD COLUMN base64_thumbnail TEXT;
    END IF;
END $$;

-- 5. Fix the issue with duplicate CREATE TABLE statements by using IF NOT EXISTS
-- This ensures tables are only created if they don't already exist
CREATE TABLE IF NOT EXISTS campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT false
);

CREATE TABLE IF NOT EXISTS image_config (
    config_id SERIAL PRIMARY KEY,
    config_key VARCHAR(50) NOT NULL UNIQUE,
    config_value VARCHAR(255) NOT NULL,
    description TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- 6. Ensure all INSERT statements use ON CONFLICT to prevent duplicates
-- For example, when inserting room classifications:
INSERT INTO room_classifications (name) VALUES
    ('perempuan'),
    ('laki_laki'),
    ('VIP'),
    ('ruang_rapat')
ON CONFLICT (name) DO NOTHING;

-- 7. Fix setting the capacity for existing rooms
UPDATE rooms
SET capacity = 
    CASE 
        WHEN classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat') 
        THEN NULL -- Meeting rooms have no capacity
        ELSE 4 -- All other rooms have capacity of 4
    END;

COMMIT;
