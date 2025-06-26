-- Fix the trigger function to match the log_approval_action signature
-- This needs to be run against the database to fix the immediate error

DROP TRIGGER IF EXISTS booking_approval_audit_trigger ON bookings;

CREATE OR REPLACE FUNCTION trigger_booking_approval_audit() RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status != OLD.status AND NEW.approved_by_user_id IS NOT NULL THEN
        PERFORM log_approval_action(
            'booking', 
            NEW.booking_id,
            CASE WHEN NEW.status = 'approved' THEN 'approve' ELSE 'reject' END,
            NEW.approved_by_user_id,
            NEW.approved_by_role::TEXT,
            OLD.status::TEXT,
            NEW.status::TEXT,
            NULL,
            NEW.approval_notes,
            NULL,
            NULL
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Recreate the trigger
CREATE TRIGGER booking_approval_audit_trigger
    AFTER UPDATE ON bookings
    FOR EACH ROW
    EXECUTE FUNCTION trigger_booking_approval_audit();
