-- Fix the trigger function to include all required parameters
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
