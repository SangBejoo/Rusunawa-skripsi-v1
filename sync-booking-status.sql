-- Sync all booking approval and payment status fields
-- This fixes bookings where approval info wasn't properly synced

-- Step 1: Update approval fields from booking_approvals table
UPDATE bookings 
SET approved_by_user_id = ba.approved_by_user_id,
    approved_by_role = ba.approved_by_role::user_role,
    approved_at = ba.approved_at,
    approval_notes = ba.approval_notes
FROM booking_approvals ba
WHERE bookings.booking_id = ba.booking_id
  AND bookings.status = 'approved'
  AND bookings.approved_by_user_id IS NULL;

-- Step 2: Update payment status based on verified payments
UPDATE bookings 
SET payment_status = CASE 
    WHEN EXISTS (
        SELECT 1 FROM payments p 
        WHERE p.booking_id = bookings.booking_id 
        AND p.status = 'verified'
    ) THEN 'verified'::payment_status
    WHEN EXISTS (
        SELECT 1 FROM payments p 
        WHERE p.booking_id = bookings.booking_id 
        AND p.status = 'failed'
    ) THEN 'failed'::payment_status
    ELSE 'pending'::payment_status
END
WHERE payment_status = 'pending';

-- Step 3: Verify the updates
SELECT 
    b.booking_id, 
    b.status, 
    b.payment_status, 
    b.approved_by_user_id, 
    b.approved_by_role,
    COUNT(p.payment_id) as payment_count,
    COUNT(p.payment_id) FILTER (WHERE p.status = 'verified') as verified_payments
FROM bookings b
LEFT JOIN payments p ON b.booking_id = p.booking_id
WHERE b.status = 'approved'
GROUP BY b.booking_id, b.status, b.payment_status, b.approved_by_user_id, b.approved_by_role
ORDER BY b.booking_id;
