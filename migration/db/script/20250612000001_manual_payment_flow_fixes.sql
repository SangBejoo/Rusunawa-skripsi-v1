-- Manual Payment Flow Fixes
-- Menambahkan constraints dan indexes yang diperlukan untuk manual payment flow

-- Pastikan payment_proofs table memiliki struktur yang benar
ALTER TABLE payment_proofs 
ADD COLUMN IF NOT EXISTS verification_status VARCHAR(20) DEFAULT 'pending' CHECK (verification_status IN ('pending', 'verified', 'rejected')),
ADD COLUMN IF NOT EXISTS verification_date TIMESTAMPTZ NULL,
ADD COLUMN IF NOT EXISTS verification_notes TEXT NULL,
ADD COLUMN IF NOT EXISTS verified_by_user_id INT NULL REFERENCES users(user_id);

-- Index untuk performa query admin verification
CREATE INDEX IF NOT EXISTS idx_payment_proofs_verification_status ON payment_proofs(verification_status);
CREATE INDEX IF NOT EXISTS idx_payments_status_verification ON payments(status, verified_at);
CREATE INDEX IF NOT EXISTS idx_payments_pending_manual ON payments(status, payment_method) WHERE status = 'pending' AND payment_method = 'manual';

-- Trigger untuk update payment status ketika proof diverifikasi
CREATE OR REPLACE FUNCTION update_payment_on_proof_verification()
RETURNS TRIGGER AS $$
BEGIN
    -- Jika proof diverifikasi sebagai valid, update payment ke verified
    IF NEW.verification_status = 'verified' AND OLD.verification_status = 'pending' THEN
        UPDATE payments 
        SET 
            status = 'verified',
            verified_at = NEW.verification_date,
            verified_by = NEW.verified_by_user_id,
            payment_date = NEW.verification_date,
            updated_at = NOW()
        WHERE payment_id = NEW.payment_id;
        
        -- Update invoice status jika perlu
        UPDATE invoices 
        SET 
            status = CASE 
                WHEN (SELECT SUM(amount) FROM payments WHERE invoice_id = (SELECT invoice_id FROM payments WHERE payment_id = NEW.payment_id) AND status = 'verified') >= total_amount 
                THEN 'paid'::invoice_status
                ELSE 'partially_paid'::invoice_status
            END,
            paid_date = CASE 
                WHEN (SELECT SUM(amount) FROM payments WHERE invoice_id = (SELECT invoice_id FROM payments WHERE payment_id = NEW.payment_id) AND status = 'verified') >= total_amount 
                THEN NEW.verification_date
                ELSE NULL
            END,
            updated_at = NOW()
        WHERE invoice_id = (SELECT invoice_id FROM payments WHERE payment_id = NEW.payment_id);
        
    -- Jika proof ditolak, update payment ke failed
    ELSIF NEW.verification_status = 'rejected' AND OLD.verification_status = 'pending' THEN
        UPDATE payments 
        SET 
            status = 'failed',
            verified_at = NEW.verification_date,
            verified_by = NEW.verified_by_user_id,
            notes = COALESCE(notes || ' | ', '') || 'Payment proof rejected: ' || COALESCE(NEW.verification_notes, 'No reason provided'),
            updated_at = NOW()
        WHERE payment_id = NEW.payment_id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger
DROP TRIGGER IF EXISTS trigger_update_payment_on_proof_verification ON payment_proofs;
CREATE TRIGGER trigger_update_payment_on_proof_verification
    AFTER UPDATE OF verification_status ON payment_proofs
    FOR EACH ROW
    EXECUTE FUNCTION update_payment_on_proof_verification();

-- View untuk memudahkan admin melihat payment yang perlu diverifikasi
CREATE OR REPLACE VIEW pending_manual_payments AS
SELECT 
    p.payment_id,
    p.booking_id,
    p.tenant_id,
    p.invoice_id,
    p.amount,
    p.payment_channel,
    p.notes as payment_notes,
    p.created_at as payment_created_at,
    pp.proof_id,
    pp.file_name,
    pp.file_type,
    pp.file_url,
    pp.bank_name,
    pp.account_number,
    pp.account_holder_name,
    pp.transfer_date,
    pp.notes as proof_notes,
    pp.uploaded_at,
    t.full_name as tenant_name,
    u.email as tenant_email,
    i.invoice_number,
    i.total_amount as invoice_total,
    b.booking_id as booking_reference,
    r.name as room_name
FROM payments p
LEFT JOIN payment_proofs pp ON p.payment_id = pp.payment_id
LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
LEFT JOIN users u ON t.user_id = u.user_id
LEFT JOIN invoices i ON p.invoice_id = i.invoice_id
LEFT JOIN bookings b ON p.booking_id = b.booking_id
LEFT JOIN rooms r ON b.room_id = r.room_id
WHERE p.status = 'pending' 
  AND p.payment_method = 'manual'
  AND pp.proof_id IS NOT NULL
  AND (pp.verification_status IS NULL OR pp.verification_status = 'pending')
ORDER BY pp.uploaded_at ASC;

-- Function untuk admin verifikasi payment
CREATE OR REPLACE FUNCTION verify_manual_payment(
    p_payment_id INT,
    p_admin_user_id INT,
    p_approved BOOLEAN,
    p_verification_notes TEXT DEFAULT NULL
)
RETURNS JSON AS $$
DECLARE
    v_proof_id INT;
    v_payment_record payments%ROWTYPE;
    v_invoice_record invoices%ROWTYPE;
    v_result JSON;
BEGIN
    -- Get payment proof
    SELECT proof_id INTO v_proof_id
    FROM payment_proofs 
    WHERE payment_id = p_payment_id;
    
    IF v_proof_id IS NULL THEN
        RETURN json_build_object(
            'success', false,
            'message', 'Payment proof not found'
        );
    END IF;
    
    -- Update payment proof verification status
    UPDATE payment_proofs 
    SET 
        verification_status = CASE WHEN p_approved THEN 'verified' ELSE 'rejected' END,
        verification_date = NOW(),
        verification_notes = p_verification_notes,
        verified_by_user_id = p_admin_user_id
    WHERE proof_id = v_proof_id;
    
    -- Get updated payment and invoice info
    SELECT * INTO v_payment_record FROM payments WHERE payment_id = p_payment_id;
    SELECT * INTO v_invoice_record FROM invoices WHERE invoice_id = v_payment_record.invoice_id;
    
    -- Return result
    SELECT json_build_object(
        'success', true,
        'message', CASE WHEN p_approved THEN 'Payment verified successfully' ELSE 'Payment rejected' END,
        'payment', row_to_json(v_payment_record),
        'invoice', row_to_json(v_invoice_record)
    ) INTO v_result;
    
    RETURN v_result;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT SELECT, UPDATE ON payment_proofs TO rusunawa_app;
GRANT SELECT ON pending_manual_payments TO rusunawa_app;
GRANT EXECUTE ON FUNCTION verify_manual_payment(INT, INT, BOOLEAN, TEXT) TO rusunawa_app;

COMMENT ON VIEW pending_manual_payments IS 'View untuk admin melihat manual payments yang perlu diverifikasi';
COMMENT ON FUNCTION verify_manual_payment(INT, INT, BOOLEAN, TEXT) IS 'Function untuk admin verifikasi manual payment';
