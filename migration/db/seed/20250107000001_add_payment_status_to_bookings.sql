-- Migration: Add payment_status column to bookings table
-- This resolves the database error when selecting manual transfer payment method
-- Date: 2025-01-07

-- Add payment_status column to bookings table if it doesn't exist
DO $$
BEGIN
    -- Check if the column already exists
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name = 'bookings' 
        AND column_name = 'payment_status'
    ) THEN
        -- Add the payment_status column
        ALTER TABLE bookings 
        ADD COLUMN payment_status payment_status DEFAULT 'pending';
        
        -- Update existing records to set appropriate payment_status based on booking status
        UPDATE bookings 
        SET payment_status = CASE 
            WHEN status = 'completed' THEN 'verified'::payment_status
            WHEN status = 'rejected' OR status = 'cancelled' THEN 'failed'::payment_status
            ELSE 'pending'::payment_status
        END;
        
        RAISE NOTICE 'payment_status column added to bookings table successfully';
    ELSE
        RAISE NOTICE 'payment_status column already exists in bookings table';
    END IF;
END
$$;

-- Create index for better query performance on payment_status
CREATE INDEX IF NOT EXISTS idx_bookings_payment_status ON bookings(payment_status);

-- Update the updated_at timestamp trigger if it exists
-- This ensures that payment_status changes update the updated_at field
DO $$
BEGIN
    -- Check if the trigger function exists and recreate it to include payment_status
    IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'update_updated_at_column') THEN
        -- The trigger should already handle all column updates
        RAISE NOTICE 'Updated_at trigger already exists and will handle payment_status updates';
    END IF;
END
$$;
