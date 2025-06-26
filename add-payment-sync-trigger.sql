-- ============================================================================
-- AUTOMATIC BOOKING PAYMENT STATUS SYNCHRONIZATION TRIGGER
-- ============================================================================
-- This trigger ensures that when a payment is verified or an invoice is paid,
-- the corresponding booking's payment_status is automatically updated.
-- This eliminates the need for manual sync scripts and ensures real-time consistency.

-- Function to sync booking payment status when payments or invoices are updated
CREATE OR REPLACE FUNCTION sync_booking_payment_status()
RETURNS TRIGGER AS $$
DECLARE
    target_booking_id INTEGER;
    invoice_status invoice_status;
    payment_status payment_status;
    new_booking_status payment_status := 'pending';
BEGIN
    -- Handle payments table updates
    IF TG_TABLE_NAME = 'payments' THEN
        target_booking_id := NEW.booking_id;
        
        -- If payment is verified, update booking to verified
        IF NEW.status = 'verified' THEN
            new_booking_status := 'verified';
        ELSIF NEW.status = 'pending' THEN
            new_booking_status := 'pending';
        ELSIF NEW.status = 'failed' THEN
            new_booking_status := 'failed';
        END IF;
        
        -- Update the booking payment status
        UPDATE bookings 
        SET payment_status = new_booking_status,
            updated_at = NOW()
        WHERE booking_id = target_booking_id;
        
        RAISE NOTICE 'Booking % payment status updated to % due to payment status change', target_booking_id, new_booking_status;
    END IF;
    
    -- Handle invoices table updates
    IF TG_TABLE_NAME = 'invoices' THEN
        target_booking_id := NEW.booking_id;
        
        -- If invoice is paid, update booking payment status to verified
        -- (assuming paid invoice means payment is verified)
        IF NEW.status = 'paid' THEN
            new_booking_status := 'verified';
        ELSIF NEW.status = 'unpaid' THEN
            new_booking_status := 'pending';
        ELSIF NEW.status = 'cancelled' THEN
            new_booking_status := 'failed';
        END IF;
        
        -- Update the booking payment status
        UPDATE bookings 
        SET payment_status = new_booking_status,
            updated_at = NOW()
        WHERE booking_id = target_booking_id;
        
        RAISE NOTICE 'Booking % payment status updated to % due to invoice status change', target_booking_id, new_booking_status;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for automatic synchronization
CREATE TRIGGER sync_booking_payment_status_from_payments
    AFTER UPDATE OF status ON payments
    FOR EACH ROW 
    WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION sync_booking_payment_status();

CREATE TRIGGER sync_booking_payment_status_from_invoices
    AFTER UPDATE OF status ON invoices
    FOR EACH ROW 
    WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION sync_booking_payment_status();

-- Also create an INSERT trigger for new payments/invoices
CREATE TRIGGER sync_booking_payment_status_from_new_payments
    AFTER INSERT ON payments
    FOR EACH ROW 
    EXECUTE FUNCTION sync_booking_payment_status();

CREATE TRIGGER sync_booking_payment_status_from_new_invoices
    AFTER INSERT ON invoices
    FOR EACH ROW 
    EXECUTE FUNCTION sync_booking_payment_status();

-- Display success message
SELECT 'Payment status synchronization triggers installed successfully!' as status;
